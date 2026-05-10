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

// ---- Cancel Inbound ----------------------------------------------------

type CancelInboundInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	InboundID   uuid.UUID
	Reason      string
	CancelledBy *uuid.UUID
}

type CancelInboundOutput struct {
	InboundID uuid.UUID
	Status    string
}

type CancelInboundUseCase struct {
	uow  transaction.UnitOfWork
	repo repository.InboundRepository
	log  *zap.Logger
}

func NewCancelInboundUseCase(
	uow transaction.UnitOfWork,
	repo repository.InboundRepository,
	log *zap.Logger,
) *CancelInboundUseCase {
	return &CancelInboundUseCase{uow: uow, repo: repo, log: log}
}

func (uc *CancelInboundUseCase) Execute(ctx context.Context, input CancelInboundInput) (*CancelInboundOutput, error) {
	// 1. Fetch inbound with tenant+warehouse isolation
	inbound, err := uc.repo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return nil, err
	}

	// 2. Validate no goods have been received (prevent cancellation if receiving started with actual qty)
	for _, detail := range inbound.Details {
		if detail.ReceivedQty > 0 {
			return nil, apperr.ErrConflict("cannot cancel inbound: goods have already been received on line " + detail.ProductID.String())
		}
	}

	// 3. Apply domain state machine transition
	if err := inbound.Cancel(); err != nil {
		return nil, apperr.New(409, apperr.CodeWorkflowViolation, err.Error())
	}

	// 4. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		// 4a. Persist the status change
		if err := uc.repo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundID, domain.InboundStatusCancelled); err != nil {
			return err
		}

		// 4b. Publish InboundCancelledEvent
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   inbound.ID,
			"inbound_no":   inbound.InboundNo,
			"reason":       input.Reason,
			"cancelled_by": input.CancelledBy,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inbound.ID,
			EventType:     "InboundCancelledEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event for inbound cancellation", zap.Error(err))
		}

		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to cancel inbound").WithCause(err)
	}

	return &CancelInboundOutput{
		InboundID: inbound.ID,
		Status:    domain.InboundStatusCancelled.String(),
	}, nil
}
