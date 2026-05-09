// Package usecase contains WMS business logic.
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
}

type CreateInboundInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	SupplierID      *uuid.UUID
	PurchaseOrderID *uuid.UUID
	ExpectedDate    *time.Time
	DockDoorID      *uuid.UUID
	Lines           []CreateInboundLineInput
	CreatedBy       *uuid.UUID
}

type CreateInboundOutput struct {
	InboundID uuid.UUID
}

type CreateInboundUseCase struct {
	uow  transaction.UnitOfWork
	repo repository.InboundRepository
	log  *zap.Logger
}

func NewCreateInboundUseCase(
	uow transaction.UnitOfWork,
	repo repository.InboundRepository,
	log *zap.Logger,
) *CreateInboundUseCase {
	return &CreateInboundUseCase{
		uow:  uow,
		repo: repo,
		log:  log,
	}
}

func (uc *CreateInboundUseCase) Execute(ctx context.Context, input CreateInboundInput) (*CreateInboundOutput, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrBadRequest("inbound must have at least one line")
	}

	inbound := &domain.InboundHeader{
		ID:              uuid.New(),
		TenantID:        input.TenantID,
		WarehouseID:     input.WarehouseID,
		InboundNo:       fmt.Sprintf("ASN-%d", time.Now().UnixMilli()),
		InboundStatus:   domain.InboundStatusScheduled,
		SupplierID:      input.SupplierID,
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
		})
	}

	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.repo.Save(txCtx, inbound); err != nil {
			return err
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   inbound.ID,
			"asn_number":   inbound.InboundNo,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InboundHeader",
			AggregateID:   inbound.ID,
			EventType:     "InboundScheduledEvent",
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
	return &CreateInboundOutput{InboundID: inbound.ID}, nil
}
