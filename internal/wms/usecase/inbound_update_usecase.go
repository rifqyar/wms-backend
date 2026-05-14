package usecase

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Update Inbound ----------------------------------------------------

type UpdateInboundLineInput struct {
	ProductID   uuid.UUID  `json:"product_id"`
	ExpectedQty float64    `json:"expected_qty"`
	BatchNo     string     `json:"batch_no"`
	SerialNo    string     `json:"serial_no"`
	ExpiryDate  *string    `json:"expiry_date"`
}

type UpdateInboundInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundID       uuid.UUID
	InboundType     *int                       `json:"inbound_type"`
	SupplierID      *string                    `json:"supplier_id"`
	PurchaseOrderID *string                    `json:"purchase_order_id"`
	ReturnOrderID   *string                    `json:"return_order_id"`
	ArrivalDate     *string                    `json:"arrival_date"`
	Lines           []UpdateInboundLineInput   `json:"lines"`
	UpdatedBy       *uuid.UUID
}

type UpdateInboundOutput struct {
	Inbound *domain.InboundHeader
}

type UpdateInboundUseCase struct {
	uow  transaction.UnitOfWork
	repo repository.InboundRepository
	log  *zap.Logger
}

func NewUpdateInboundUseCase(
	uow transaction.UnitOfWork,
	repo repository.InboundRepository,
	log *zap.Logger,
) *UpdateInboundUseCase {
	return &UpdateInboundUseCase{uow: uow, repo: repo, log: log}
}

func (uc *UpdateInboundUseCase) Execute(ctx context.Context, input UpdateInboundInput) (*UpdateInboundOutput, error) {
	// 1. Fetch existing inbound
	inbound, err := uc.repo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return nil, err
	}

	// 2. Validate editable status
	if !inbound.CanEdit() {
		return nil, apperr.ErrConflict("inbound cannot be modified in status: " + inbound.InboundStatus.String())
	}

	// 3. Apply updates to header
	if input.InboundType != nil {
		it := domain.InboundType(*input.InboundType)
		if !domain.ValidateInboundType(it) {
			return nil, apperr.ErrBadRequest("invalid inbound type")
		}
		inbound.InboundType = it
	}

	if input.SupplierID != nil {
		if *input.SupplierID == "" {
			inbound.SupplierID = nil
		} else {
			sid, err := uuid.Parse(*input.SupplierID)
			if err != nil {
				return nil, apperr.ErrBadRequest("invalid supplier_id format")
			}
			inbound.SupplierID = &sid
		}
	}

	if input.PurchaseOrderID != nil {
		if *input.PurchaseOrderID == "" {
			inbound.PurchaseOrderID = nil
		} else {
			poid, err := uuid.Parse(*input.PurchaseOrderID)
			if err != nil {
				return nil, apperr.ErrBadRequest("invalid purchase_order_id format")
			}
			inbound.PurchaseOrderID = &poid
		}
	}

	if input.ReturnOrderID != nil {
		if *input.ReturnOrderID == "" {
			inbound.ReturnOrderID = nil
		} else {
			roid, err := uuid.Parse(*input.ReturnOrderID)
			if err != nil {
				return nil, apperr.ErrBadRequest("invalid return_order_id format")
			}
			inbound.ReturnOrderID = &roid
		}
	}

	// 4. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		// 4a. If lines are provided, replace all detail lines
		if len(input.Lines) > 0 {
			// Delete existing details
			if err := uc.repo.DeleteDetails(txCtx, inbound.ID); err != nil {
				return err
			}

			// Create new details
			newDetails := make([]domain.InboundDetail, len(input.Lines))
			for i, l := range input.Lines {
				newDetails[i] = domain.InboundDetail{
					ID:              uuid.New(),
					TenantID:        input.TenantID,
					InboundHeaderID: inbound.ID,
					LineNo:          i + 1,
					ProductID:       l.ProductID,
					ExpectedQty:     l.ExpectedQty,
					BatchNo:         l.BatchNo,
					SerialNo:        l.SerialNo,
				}
			}
			inbound.Details = newDetails
		}

		// 4b. Save header (with new details)
		if err := uc.repo.Update(txCtx, inbound); err != nil {
			return err
		}

		// 4c. Publish outbox event
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   inbound.ID,
			"inbound_no":   inbound.InboundNo,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inbound.ID,
			EventType:     "InboundUpdatedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event", zap.Error(err))
		}
		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to update inbound").WithCause(err)
	}

	// Reload the updated inbound with details
	updated, err := uc.repo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return nil, err
	}
	return &UpdateInboundOutput{Inbound: updated}, nil
}
