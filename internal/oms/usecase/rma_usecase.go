package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Create RMA Request ------------------------------------------------

type CreateRMALineInput struct {
	SalesOrderDetailID *uuid.UUID
	ProductID          uuid.UUID
	ReturnedQty        float64
	ReasonCode         *domain.ReasonCode
}

type CreateRMAInput struct {
	TenantID    uuid.UUID
	ReturnType  domain.ReturnType
	CustomerID  uuid.UUID
	SalesOrderID *uuid.UUID
	ShipmentID  *uuid.UUID
	ReasonCode  domain.ReasonCode
	Reason      string
	Lines       []CreateRMALineInput
	CreatedBy   *uuid.UUID
}

type CreateRMAOutput struct {
	ReturnOrderID uuid.UUID
	ReturnNo      string
}

type CreateRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewCreateRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *CreateRMAUseCase {
	return &CreateRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *CreateRMAUseCase) Execute(ctx context.Context, input CreateRMAInput) (*CreateRMAOutput, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("RMA must have at least one line")
	}
	for _, l := range input.Lines {
		if l.ReturnedQty <= 0 {
			return nil, apperr.ErrBadRequest("returned_qty must be greater than zero for every line")
		}
	}

	var salesOrderLines []domain.SalesOrderDetail

	if input.SalesOrderID != nil {
		so, err := uc.orderRepo.FindByID(ctx, input.TenantID, *input.SalesOrderID)
		if err != nil {
			return nil, apperr.ErrBadRequest("sales order not found")
		}
		if err := validateRMALines(input.Lines, so); err != nil {
			return nil, err
		}
		salesOrderLines = so.Details
	}

	now := time.Now().UTC()
	order := &domain.ReturnOrder{
		ID:           uuid.New(),
		TenantID:     input.TenantID,
		ReturnNo:     generateRMANo(now),
		ReturnType:   input.ReturnType,
		CustomerID:   input.CustomerID,
		SalesOrderID: input.SalesOrderID,
		ShipmentID:   input.ShipmentID,
		ReasonCode:   input.ReasonCode,
		ReturnStatus: domain.RMARequested,
		RequestedAt:  &now,
		ReturnReason: input.Reason,
		CreatedBy:    input.CreatedBy,
		CreatedAt:    now,
	}

	for _, l := range input.Lines {
		detail := domain.ReturnOrderDetail{
			ID:                 uuid.New(),
			TenantID:           input.TenantID,
			ReturnOrderID:     order.ID,
			SalesOrderDetailID: l.SalesOrderDetailID,
			ProductID:          l.ProductID,
			ReturnedQty:        l.ReturnedQty,
			ReasonCode:         l.ReasonCode,
			LineStatus:         domain.LineStatusOpen,
		}
		if l.SalesOrderDetailID != nil {
			for _, soLine := range salesOrderLines {
				if soLine.ID == *l.SalesOrderDetailID {
					detail.OrderedQty = soLine.OrderedQty
					detail.ShippedQty = soLine.ShippedQty
					break
				}
			}
		}
		order.Details = append(order.Details, detail)
	}

	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.orderRepo.SaveReturnOrder(txCtx, order); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"return_id":   order.ID,
			"return_no":    order.ReturnNo,
			"customer_id":  input.CustomerID,
			"return_type":   input.ReturnType,
			"reason_code":   input.ReasonCode,
		})
		if err := transaction.GetTx(txCtx, nil).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
			uuid.New(), input.TenantID, "ReturnOrder", order.ID, "RMACreatedEvent", string(eventPayload),
		).Error; err != nil {
			uc.log.Error("failed to create RMA created outbox event", zap.Error(err))
			return fmt.Errorf("failed to persist RMA created outbox event: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, apperr.ErrInternal("failed to create RMA request").WithCause(err)
	}

	return &CreateRMAOutput{ReturnOrderID: order.ID, ReturnNo: order.ReturnNo}, nil
}

func validateRMALines(lines []CreateRMALineInput, so *domain.SalesOrder) error {
	lineMap := make(map[uuid.UUID]domain.SalesOrderDetail)
	for _, d := range so.Details {
		lineMap[d.ID] = d
	}
	for _, l := range lines {
		if l.SalesOrderDetailID == nil {
			continue
		}
		soLine, ok := lineMap[*l.SalesOrderDetailID]
		if !ok {
			return apperr.ErrBadRequest("sales_order_line_id not found in the specified sales order")
		}
		if l.ReturnedQty > soLine.ShippedQty {
			return apperr.ErrBadRequest(fmt.Sprintf("returned_qty (%.4f) cannot exceed shipped_qty (%.4f) for line %s", l.ReturnedQty, soLine.ShippedQty, l.ProductID))
		}
	}
	return nil
}

func generateRMANo(now time.Time) string {
	return fmt.Sprintf("RMA-%s-%06d", now.Format("20060102-150405"), now.Nanosecond()/1000)
}

// ---- Approve RMA -------------------------------------------------------

type ApproveRMAInput struct {
	TenantID  uuid.UUID
	ReturnID  uuid.UUID
	ApprovedBy *uuid.UUID
	Reason     string
}

type ApproveRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewApproveRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *ApproveRMAUseCase {
	return &ApproveRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *ApproveRMAUseCase) Execute(ctx context.Context, input ApproveRMAInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if !order.CanApprove() {
			return apperr.ErrBadRequest("RMA cannot be approved from current status")
		}
		now := time.Now().UTC()
		order.ReturnStatus = domain.RMAApproved
		order.ApprovedAt = &now
		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"return_id":    order.ID,
			"return_no":    order.ReturnNo,
			"approved_by":  input.ApprovedBy,
			"reason":        input.Reason,
		})
		if err := transaction.GetTx(txCtx, nil).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
			uuid.New(), input.TenantID, "ReturnOrder", order.ID, "RMAApprovedEvent", string(eventPayload),
		).Error; err != nil {
			uc.log.Error("failed to create RMA approved outbox event", zap.Error(err))
			return fmt.Errorf("failed to persist RMA approved outbox event: %w", err)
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

// ---- Reject RMA ---------------------------------------------------------

type RejectRMAInput struct {
	TenantID  uuid.UUID
	ReturnID  uuid.UUID
	RejectedBy *uuid.UUID
	Reason     string
}

type RejectRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewRejectRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *RejectRMAUseCase {
	return &RejectRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *RejectRMAUseCase) Execute(ctx context.Context, input RejectRMAInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if !order.CanReject() {
			return apperr.ErrBadRequest("RMA cannot be rejected from current status")
		}
		order.ReturnStatus = domain.RMARejected
		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"return_id":    order.ID,
			"return_no":    order.ReturnNo,
			"rejected_by":  input.RejectedBy,
			"reason":        input.Reason,
		})
		if err := transaction.GetTx(txCtx, nil).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
			uuid.New(), input.TenantID, "ReturnOrder", order.ID, "RMARejectedEvent", string(eventPayload),
		).Error; err != nil {
			uc.log.Error("failed to create RMA rejected outbox event", zap.Error(err))
			return fmt.Errorf("failed to persist RMA rejected outbox event: %w", err)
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

// ---- Cancel RMA ---------------------------------------------------------

type CancelRMAInput struct {
	TenantID  uuid.UUID
	ReturnID  uuid.UUID
	CancelledBy *uuid.UUID
	Reason     string
}

type CancelRMAUseCase struct {
	uow       transaction.UnitOfWork
	orderRepo repository.OrderRepository
	log       *zap.Logger
}

func NewCancelRMAUseCase(
	uow transaction.UnitOfWork,
	orderRepo repository.OrderRepository,
	log *zap.Logger,
) *CancelRMAUseCase {
	return &CancelRMAUseCase{uow: uow, orderRepo: orderRepo, log: log}
}

func (uc *CancelRMAUseCase) Execute(ctx context.Context, input CancelRMAInput) (*domain.ReturnOrder, error) {
	var updated *domain.ReturnOrder
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.FindReturnOrderByID(txCtx, input.TenantID, input.ReturnID)
		if err != nil {
			return err
		}
		if order.ReturnStatus != domain.RMARequested && order.ReturnStatus != domain.RMAPendingApproval {
			return apperr.ErrBadRequest("RMA can only be cancelled from REQUESTED or PENDING_APPROVAL status")
		}
		now := time.Now().UTC()
		order.ReturnStatus = domain.RMACancelled
		order.CompletedAt = &now
		if err := uc.orderRepo.UpdateReturnOrder(txCtx, order); err != nil {
			return err
		}
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":     input.TenantID,
			"return_id":     order.ID,
			"return_no":     order.ReturnNo,
			"cancelled_by":  input.CancelledBy,
			"reason":         input.Reason,
		})
		if err := transaction.GetTx(txCtx, nil).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
			uuid.New(), input.TenantID, "ReturnOrder", order.ID, "RMACancelledEvent", string(eventPayload),
		).Error; err != nil {
			uc.log.Error("failed to create RMA cancelled outbox event", zap.Error(err))
			return fmt.Errorf("failed to persist RMA cancelled outbox event: %w", err)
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