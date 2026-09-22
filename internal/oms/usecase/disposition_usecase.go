package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	invDomain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	invRepo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Receive RMA (Batch 2 prerequisite) --------------------------------

type ReceiveRMALineInput struct {
	ReturnOrderDetailID uuid.UUID
	ReceivedQty         float64
}

type ReceiveRMAInput struct {
	TenantID uuid.UUID
	ReturnID uuid.UUID
	Lines    []ReceiveRMALineInput
}

type ReceiveRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewReceiveRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *ReceiveRMAUseCase {
	return &ReceiveRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *ReceiveRMAUseCase) Execute(ctx context.Context, input ReceiveRMAInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if order.ReturnStatus != domain.RMAApproved && order.ReturnStatus != domain.RMAInTransit {
			return apperr.ErrBadRequest("RMA must be in APPROVED or IN_TRANSIT status to receive")
		}

		receivedQtyMap := make(map[uuid.UUID]float64)
		for _, l := range input.Lines {
			if l.ReceivedQty < 0 {
				return apperr.ErrBadRequest("received_qty must be non-negative")
			}
			receivedQtyMap[l.ReturnOrderDetailID] = l.ReceivedQty
		}

		for i := range order.Details {
			detail := &order.Details[i]
			if qty, ok := receivedQtyMap[detail.ID]; ok {
				detail.ReceivedQty = qty
			}
		}

		now := time.Now().UTC()
		order.ReturnStatus = domain.RMAReceived
		order.ReceivedAt = &now

		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":   input.TenantID,
			"return_id":   order.ID,
			"return_no":   order.ReturnNo,
			"received_at": now,
		})
		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "ReturnOrder",
			AggregateID:   order.ID,
			EventType:     "RMAReceivedEvent",
			EventPayload:  eventPayload,
		}
		if tx := transaction.GetTx(txCtx, nil); tx != nil {
			if err := tx.Create(outboxEvent).Error; err != nil {
				uc.log.Error("failed to create RMA received outbox event", zap.Error(err))
			}
		}

		refreshed, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

// ---- Inspect RMA (Batch 2 prerequisite) --------------------------------

type InspectRMALineInput struct {
	ReturnOrderDetailID uuid.UUID
	AcceptedQty         float64
	RejectedQty         float64
}

type InspectRMAInput struct {
	TenantID uuid.UUID
	ReturnID uuid.UUID
	Lines    []InspectRMALineInput
}

type InspectRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewInspectRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *InspectRMAUseCase {
	return &InspectRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *InspectRMAUseCase) Execute(ctx context.Context, input InspectRMAInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if order.ReturnStatus != domain.RMAReceived {
			return apperr.ErrBadRequest("RMA must be in RECEIVED status to inspect")
		}

		acceptedQtyMap := make(map[uuid.UUID]InspectRMALineInput)
		for _, l := range input.Lines {
			if l.AcceptedQty < 0 || l.RejectedQty < 0 {
				return apperr.ErrBadRequest("accepted_qty and rejected_qty must be non-negative")
			}
			acceptedQtyMap[l.ReturnOrderDetailID] = l
		}

		allAccepted := true
		anyRejected := false
		for i := range order.Details {
			detail := &order.Details[i]
			if line, ok := acceptedQtyMap[detail.ID]; ok {
				detail.AcceptedQty = line.AcceptedQty
				detail.RejectedQty = line.RejectedQty
				if detail.ReceivedQty > 0 && (line.AcceptedQty+line.RejectedQty > detail.ReceivedQty) {
					return apperr.ErrBadRequest(fmt.Sprintf("accepted_qty + rejected_qty cannot exceed received_qty for detail %s", detail.ID))
				}
				if line.RejectedQty > 0 {
					anyRejected = true
				}
				if line.AcceptedQty < detail.ReceivedQty {
					allAccepted = false
				}
			}
		}

		if anyRejected || !allAccepted {
			order.ReturnStatus = domain.RMAPartiallyAccepted
		} else {
			order.ReturnStatus = domain.RMAAccepted
		}

		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id": input.TenantID,
			"return_id": order.ID,
			"return_no": order.ReturnNo,
		})
		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "ReturnOrder",
			AggregateID:   order.ID,
			EventType:     "RMAInspectedEvent",
			EventPayload:  eventPayload,
		}
		if tx := transaction.GetTx(txCtx, nil); tx != nil {
			if err := tx.Create(outboxEvent).Error; err != nil {
				uc.log.Error("failed to create RMA inspected outbox event", zap.Error(err))
			}
		}

		refreshed, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		updated = refreshed
		return nil
	})
	return updated, err
}

// ---- Apply Disposition (Batch 3) -----------------------------------------

type DispositionLineInput struct {
	ReturnOrderDetailID uuid.UUID
	DispositionCode     domain.DispositionCode
}

type ApplyDispositionInput struct {
	TenantID    uuid.UUID
	ReturnID    uuid.UUID
	WarehouseID uuid.UUID
	Lines       []DispositionLineInput
	PerformedBy *uuid.UUID
}

type ApplyDispositionOutput struct {
	ReturnOrderID uuid.UUID
	ReturnNo      string
	ReturnStatus  domain.RMALifecycle
	Dispositions  []DispositionLineResult
}

type DispositionLineResult struct {
	DetailID        uuid.UUID
	ProductID       uuid.UUID
	DispositionCode domain.DispositionCode
	AcceptedQty     float64
	MovementPosted  bool
}

type ApplyDispositionUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	stockRepo invRepo.StockRepository
	moveRepo  invRepo.MovementRepository
	log       *zap.Logger
}

func NewApplyDispositionUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	stockRepo invRepo.StockRepository,
	moveRepo invRepo.MovementRepository,
	log *zap.Logger,
) *ApplyDispositionUseCase {
	return &ApplyDispositionUseCase{
		uow:       uow,
		orderRepo: orderRepo,
		stockRepo: stockRepo,
		moveRepo:  moveRepo,
		log:       log,
	}
}

func (uc *ApplyDispositionUseCase) Execute(ctx context.Context, input ApplyDispositionInput) (*ApplyDispositionOutput, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("disposition must have at least one line")
	}

	var output *ApplyDispositionOutput
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if order.ReturnStatus != domain.RMAInspection && order.ReturnStatus != domain.RMAPartiallyAccepted && order.ReturnStatus != domain.RMAAccepted {
			return apperr.ErrBadRequest("RMA must be in INSPECTION or ACCEPTED status to apply disposition")
		}

		dispositionMap := make(map[uuid.UUID]domain.DispositionCode)
		for _, l := range input.Lines {
			dispositionMap[l.ReturnOrderDetailID] = l.DispositionCode
		}

		now := time.Now().UTC()
		var results []DispositionLineResult
		allCompleted := true

		for i := range order.Details {
			detail := &order.Details[i]
			dc, ok := dispositionMap[detail.ID]
			if !ok {
				continue
			}
			detail.DispositionCode = &dc
			detail.ReasonCode = &order.ReasonCode

			movementPosted := false
			if detail.AcceptedQty > 0 {
				invStatus, movType := dispositionToInventory(dc)
				movement := invDomain.NewInventoryMovement(
					input.TenantID,
					input.WarehouseID,
					detail.ProductID,
					order.ID,
					fmt.Sprintf("RMA-RET-%s-%06d", now.Format("20060102"), now.Nanosecond()/1000),
					movType,
					invDomain.ReferenceTypeReturnOrder,
					nil,
					defaultBinLocation(input.WarehouseID),
					invStatus,
					"",
					"",
					detail.AcceptedQty,
					"EA",
					now,
					input.PerformedBy,
				)
				if err := uc.moveRepo.Append(txCtx, movement); err != nil {
					uc.log.Error("failed to append inventory movement for disposition",
						zap.String("disposition", fmt.Sprintf("%d", dc)),
						zap.Error(err))
				} else {
					movementPosted = true
					if err := uc.emitMovement(txCtx, movement); err != nil {
						uc.log.Error("failed to emit movement event", zap.Error(err))
					}
				}
			}
			results = append(results, DispositionLineResult{
				DetailID:        detail.ID,
				ProductID:       detail.ProductID,
				DispositionCode: dc,
				AcceptedQty:     detail.AcceptedQty,
				MovementPosted:  movementPosted,
			})
		}

		order.ReturnStatus = domain.RMACompleted
		order.CompletedAt = &now
		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"return_id":    order.ID,
			"return_no":    order.ReturnNo,
			"warehouse_id": input.WarehouseID,
			"dispositions": results,
			"completed_at": now,
		})
		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "ReturnOrder",
			AggregateID:   order.ID,
			EventType:     "RMADispositionAppliedEvent",
			EventPayload:  eventPayload,
		}
		if tx := transaction.GetTx(txCtx, nil); tx != nil {
			if err := tx.Create(outboxEvent).Error; err != nil {
				uc.log.Error("failed to create RMA disposition outbox event", zap.Error(err))
			}
		}

		_ = allCompleted
		output = &ApplyDispositionOutput{
			ReturnOrderID: order.ID,
			ReturnNo:      order.ReturnNo,
			ReturnStatus:  order.ReturnStatus,
			Dispositions:  results,
		}
		return nil
	})
	return output, err
}

func (uc *ApplyDispositionUseCase) emitMovement(ctx context.Context, movement *invDomain.InventoryMovement) error {
	data, _ := json.Marshal(movement)
	tx := transaction.GetTx(ctx, nil)
	if tx == nil {
		return nil
	}
	return tx.Create(&int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      movement.TenantID,
		AggregateType: "InventoryMovement",
		AggregateID:   movement.ID,
		EventType:     "InventoryMovementCreated",
		EventPayload:  data,
	}).Error
}

func dispositionToInventory(dc domain.DispositionCode) (invDomain.InventoryStatus, invDomain.MovementType) {
	switch dc {
	case domain.DispositionRestock:
		return invDomain.InventoryStatusAvailable, invDomain.MovementTypeInbound
	case domain.DispositionQuarantine:
		return invDomain.InventoryStatusQuarantine, invDomain.MovementTypeInbound
	case domain.DispositionRepair:
		return invDomain.InventoryStatusQCHold, invDomain.MovementTypeInbound
	case domain.DispositionRepackage:
		return invDomain.InventoryStatusQCPending, invDomain.MovementTypeInbound
	case domain.DispositionReplacement:
		return invDomain.InventoryStatusAvailable, invDomain.MovementTypeInbound
	case domain.DispositionScrap, domain.DispositionReturnToVendor:
		return invDomain.InventoryStatusAvailable, invDomain.MovementTypeGoodsIssue
	default:
		return invDomain.InventoryStatusQuarantine, invDomain.MovementTypeInbound
	}
}

func defaultBinLocation(warehouseID uuid.UUID) uuid.UUID {
	return warehouseID
}
