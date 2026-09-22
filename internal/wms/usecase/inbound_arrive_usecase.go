package usecase

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type MarkInboundArrivedInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	InboundID   uuid.UUID
	ArrivedBy   *uuid.UUID
}

type MarkInboundArrivedUseCase struct {
	uow  transaction.UnitOfWork
	repo repository.InboundRepository
	log  *zap.Logger
}

func NewMarkInboundArrivedUseCase(
	uow transaction.UnitOfWork,
	repo repository.InboundRepository,
	log *zap.Logger,
) *MarkInboundArrivedUseCase {
	return &MarkInboundArrivedUseCase{uow: uow, repo: repo, log: log}
}

func (uc *MarkInboundArrivedUseCase) Execute(ctx context.Context, input MarkInboundArrivedInput) error {
	inbound, err := uc.repo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return err
	}
	if err := inbound.TransitionTo(domain.InboundStatusArrived); err != nil {
		return apperr.New(409, apperr.CodeWorkflowViolation, err.Error())
	}

	return uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.repo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundID, domain.InboundStatusArrived); err != nil {
			return err
		}

		if err := emitWMSOutboxEvent(txCtx, input.TenantID, inbound.ID, "InboundHeader", "InboundArrivedEvent", map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   inbound.ID,
			"inbound_no":   inbound.InboundNo,
			"arrived_by":   input.ArrivedBy,
		}); err != nil {
			uc.log.Error("failed to create outbox event for inbound arrival", zap.Error(err))
			return err
		}

		return nil
	})
}
