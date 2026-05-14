package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Create ASN for Inbound --------------------------------------------

type CreateASNInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundID       uuid.UUID
	SupplierID      *uuid.UUID
	ExpectedArrival *string
	CreatedBy       *uuid.UUID
}

type CreateASNOutput struct {
	ASNID uuid.UUID
	ASNNo string
}

type CreateASNUseCase struct {
	uow         transaction.UnitOfWork
	asnRepo     repository.ASNRepository
	inboundRepo repository.InboundRepository
	log         *zap.Logger
}

type ListASNInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.ASNStatus
}

type ListASNOutput struct {
	ASNs  []*domain.ASN
	Total int64
}

type ListASNUseCase struct {
	asnRepo repository.ASNRepository
}

func NewListASNUseCase(asnRepo repository.ASNRepository) *ListASNUseCase {
	return &ListASNUseCase{asnRepo: asnRepo}
}

func (uc *ListASNUseCase) Execute(ctx context.Context, input ListASNInput) (*ListASNOutput, error) {
	rows, total, err := uc.asnRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListASNOutput{ASNs: rows, Total: total}, nil
}

func NewCreateASNUseCase(
	uow transaction.UnitOfWork,
	asnRepo repository.ASNRepository,
	inboundRepo repository.InboundRepository,
	log *zap.Logger,
) *CreateASNUseCase {
	return &CreateASNUseCase{
		uow:         uow,
		asnRepo:     asnRepo,
		inboundRepo: inboundRepo,
		log:         log,
	}
}

func (uc *CreateASNUseCase) Execute(ctx context.Context, input CreateASNInput) (*CreateASNOutput, error) {
	// 1. Validate inbound exists and is in a valid state for ASN
	inbound, err := uc.inboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return nil, err
	}

	// ASN can only be created for inbounds in OPEN or SCHEDULED status
	if inbound.InboundStatus != domain.InboundStatusOpen && inbound.InboundStatus != domain.InboundStatusScheduled {
		return nil, apperr.ErrConflict("ASN can only be created for inbounds in OPEN or SCHEDULED status, current: " + inbound.InboundStatus.String())
	}

	// 2. Generate ASN number
	count, err := uc.asnRepo.CountByTenantAndDate(ctx, input.TenantID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to generate ASN number").WithCause(err)
	}
	asnNo := domain.NewASNNo(count + 1)

	// 3. Build ASN
	var expectedArrival *time.Time
	if input.ExpectedArrival != nil && *input.ExpectedArrival != "" {
		parsed, err := time.Parse(time.RFC3339, *input.ExpectedArrival)
		if err != nil {
			return nil, apperr.ErrBadRequest("expected_arrival must be RFC3339")
		}
		expectedArrival = &parsed
	}

	asn := &domain.ASN{
		ID:              uuid.New(),
		TenantID:        input.TenantID,
		WarehouseID:     input.WarehouseID,
		ASNNo:           asnNo,
		SupplierID:      input.SupplierID,
		ExpectedArrival: expectedArrival,
		ASNStatus:       domain.ASNStatusConfirmed,
	}

	// Use supplier from inbound if not provided
	if asn.SupplierID == nil && inbound.SupplierID != nil {
		asn.SupplierID = inbound.SupplierID
	}

	// 4. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		// 4a. Save ASN
		if err := uc.asnRepo.Save(txCtx, asn); err != nil {
			return err
		}

		// 4b. Transition inbound to SCHEDULED if currently OPEN
		if inbound.InboundStatus == domain.InboundStatusOpen {
			if err := uc.inboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundID, domain.InboundStatusScheduled); err != nil {
				return err
			}
		}

		// 4c. Publish ASNCreated event
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"asn_id":       asn.ID,
			"asn_no":       asnNo,
			"inbound_id":   input.InboundID,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "ASN",
			AggregateID:   asn.ID,
			EventType:     "ASNCreatedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event for ASN creation", zap.Error(err))
		}

		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create ASN").WithCause(err)
	}

	return &CreateASNOutput{
		ASNID: asn.ID,
		ASNNo: asnNo,
	}, nil
}
