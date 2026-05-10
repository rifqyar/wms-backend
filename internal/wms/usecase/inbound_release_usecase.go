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

// ---- Release Inbound ---------------------------------------------------

type ReleaseInboundInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	InboundID   uuid.UUID
	ReleasedBy  *uuid.UUID
}

type ReleaseInboundOutput struct {
	InboundID uuid.UUID
	Status    string
}

type ReleaseInboundUseCase struct {
	uow  transaction.UnitOfWork
	repo repository.InboundRepository
	log  *zap.Logger
}

func NewReleaseInboundUseCase(
	uow transaction.UnitOfWork,
	repo repository.InboundRepository,
	log *zap.Logger,
) *ReleaseInboundUseCase {
	return &ReleaseInboundUseCase{uow: uow, repo: repo, log: log}
}

func (uc *ReleaseInboundUseCase) Execute(ctx context.Context, input ReleaseInboundInput) (*ReleaseInboundOutput, error) {
	// 1. Fetch inbound with tenant+warehouse isolation
	inbound, err := uc.repo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return nil, err
	}

	// 2. Validate at least one detail line exists
	if len(inbound.Details) == 0 {
		return nil, apperr.ErrBadRequest("cannot release inbound without detail lines")
	}

	// 3. Validate all detail lines have positive expected quantities
	for _, detail := range inbound.Details {
		if detail.ExpectedQty <= 0 {
			return nil, apperr.ErrValidation("all detail lines must have positive expected quantities")
		}
	}

	// 4. Apply domain state machine transition (DRAFT → OPEN)
	if err := inbound.Release(); err != nil {
		return nil, apperr.New(409, apperr.CodeWorkflowViolation, err.Error())
	}

	// 5. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		// 5a. Persist the status change
		if err := uc.repo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundID, domain.InboundStatusOpen); err != nil {
			return err
		}

		// 5b. Publish InboundReleasedEvent
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   inbound.ID,
			"inbound_no":   inbound.InboundNo,
			"released_by":  input.ReleasedBy,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inbound.ID,
			EventType:     "InboundReleasedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event for inbound release", zap.Error(err))
		}

		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to release inbound").WithCause(err)
	}

	return &ReleaseInboundOutput{
		InboundID: inbound.ID,
		Status:    domain.InboundStatusOpen.String(),
	}, nil
}
