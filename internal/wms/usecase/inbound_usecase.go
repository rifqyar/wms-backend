// Package usecase contains WMS business logic.
package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	oms_domain "github.com/rifqyar/wms-backend/internal/oms/domain"
	oms_repo "github.com/rifqyar/wms-backend/internal/oms/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Get Inbound --------------------------------------------------------

type GetInboundInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.InboundStatus
}

type GetInboundOutput struct {
	Inbounds []*domain.InboundHeader
	Total    int64
}

type GetInboundUseCase struct {
	repo repository.InboundRepository
}

func NewGetInboundUseCase(repo repository.InboundRepository) *GetInboundUseCase {
	return &GetInboundUseCase{repo: repo}
}

func (uc *GetInboundUseCase) Execute(ctx context.Context, input GetInboundInput) (*GetInboundOutput, error) {
	inbounds, total, err := uc.repo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &GetInboundOutput{Inbounds: inbounds, Total: total}, nil
}

// ---- Create Inbound ----------------------------------------------------

type CreateInboundLineInput struct {
	ProductID   uuid.UUID
	ExpectedQty float64
	BatchNo     string
	SerialNo    string
}

type CreateInboundInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundType     int
	SupplierID      *uuid.UUID
	PurchaseOrderID *uuid.UUID
	ReturnOrderID   *uuid.UUID
	ExpectedDate    *time.Time
	DockDoorID      *uuid.UUID
	Lines           []CreateInboundLineInput
	CreatedBy       *uuid.UUID
}

type CreateInboundOutput struct {
	InboundID uuid.UUID
	InboundNo string
}

type CreateInboundUseCase struct {
	uow       transaction.UnitOfWork
	repo      repository.InboundRepository
	orderRepo oms_repo.OrderRepository
	log       *zap.Logger
}

func NewCreateInboundUseCase(
	uow transaction.UnitOfWork,
	repo repository.InboundRepository,
	orderRepo oms_repo.OrderRepository,
	log *zap.Logger,
) *CreateInboundUseCase {
	return &CreateInboundUseCase{
		uow:       uow,
		repo:      repo,
		orderRepo: orderRepo,
		log:       log,
	}
}

func (uc *CreateInboundUseCase) Execute(ctx context.Context, input CreateInboundInput) (*CreateInboundOutput, error) {
	// 1. Validate mandatory fields
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("inbound must have at least one line")
	}

	// 2. Validate inbound type
	inboundType := domain.InboundType(input.InboundType)
	if !domain.ValidateInboundType(inboundType) {
		return nil, apperr.ErrBadRequest("invalid inbound type: must be 1 (PO), 2 (Return), or 3 (Transfer)")
	}
	if inboundType == domain.InboundTypePurchaseOrder && input.PurchaseOrderID == nil {
		return nil, apperr.ErrBadRequest("purchase_order_id is required for PO inbound")
	}

	// 3. Validate line quantities
	for i, l := range input.Lines {
		if l.ExpectedQty <= 0 {
			return nil, apperr.ErrValidation("line " + string(rune(i+1+'0')) + ": expected_qty must be positive")
		}
		if l.ProductID == uuid.Nil {
			return nil, apperr.ErrValidation("line " + string(rune(i+1+'0')) + ": product_id is required")
		}
	}

	if inboundType == domain.InboundTypePurchaseOrder {
		if err := uc.validatePurchaseOrderInbound(ctx, input); err != nil {
			return nil, err
		}
	}

	// 4. Generate sequential inbound number
	now := time.Now().UTC()
	count, err := uc.repo.CountByTenantAndDate(ctx, input.TenantID, now)
	if err != nil {
		return nil, apperr.ErrInternal("failed to generate inbound number").WithCause(err)
	}
	inboundNo := domain.NewInboundNo(count + 1)

	// 5. Build domain aggregate
	inbound := &domain.InboundHeader{
		ID:              uuid.New(),
		TenantID:        input.TenantID,
		WarehouseID:     input.WarehouseID,
		InboundNo:       inboundNo,
		InboundType:     inboundType,
		InboundStatus:   domain.InboundStatusDraft,
		SupplierID:      input.SupplierID,
		PurchaseOrderID: input.PurchaseOrderID,
		ReturnOrderID:   input.ReturnOrderID,
		ArrivalDate:     input.ExpectedDate,
		CreatedBy:       input.CreatedBy,
	}

	for i, l := range input.Lines {
		inbound.Details = append(inbound.Details, domain.InboundDetail{
			ID:              uuid.New(),
			InboundHeaderID: inbound.ID,
			TenantID:        input.TenantID,
			LineNo:          i + 1,
			ProductID:       l.ProductID,
			ExpectedQty:     l.ExpectedQty,
			BatchNo:         l.BatchNo,
			SerialNo:        l.SerialNo,
		})
	}

	// 6. Execute in transaction (persist + outbox event)
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.repo.Save(txCtx, inbound); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   inbound.ID,
			"inbound_no":   inbound.InboundNo,
			"inbound_type": input.InboundType,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inbound.ID,
			EventType:     "InboundCreatedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event", zap.Error(err))
		}
		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create inbound").WithCause(err)
	}
	return &CreateInboundOutput{InboundID: inbound.ID, InboundNo: inboundNo}, nil
}

func (uc *CreateInboundUseCase) validatePurchaseOrderInbound(ctx context.Context, input CreateInboundInput) error {
	if uc.orderRepo == nil {
		return apperr.ErrInternal("purchase order validation is not configured")
	}

	po, err := uc.orderRepo.FindPurchaseOrderByID(ctx, input.TenantID, *input.PurchaseOrderID)
	if err != nil {
		return err
	}
	if po.POStatus != oms_domain.POStatusConfirmed && po.POStatus != oms_domain.POStatusPartial {
		return apperr.ErrBadRequest("purchase order must be confirmed before inbound can be created")
	}
	if input.SupplierID != nil && po.SupplierID != *input.SupplierID {
		return apperr.ErrBadRequest("inbound supplier does not match purchase order supplier")
	}

	remainingByProduct := make(map[uuid.UUID]float64, len(po.Details))
	for _, line := range po.Details {
		remaining := line.OrderedQty - line.ReceivedQty
		if remaining > 0 {
			remainingByProduct[line.ProductID] += remaining
		}
	}

	requestedByProduct := make(map[uuid.UUID]float64, len(input.Lines))
	for _, line := range input.Lines {
		requestedByProduct[line.ProductID] += line.ExpectedQty
	}

	for productID, requested := range requestedByProduct {
		remaining := remainingByProduct[productID]
		if remaining <= 0 {
			return apperr.ErrBadRequest("inbound contains product that is not open on the purchase order")
		}
		if requested > remaining {
			return apperr.ErrBadRequest("inbound expected quantity exceeds remaining purchase order quantity")
		}
	}

	return nil
}
