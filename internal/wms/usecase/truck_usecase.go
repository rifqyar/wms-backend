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

// ---- Truck Check-In ----------------------------------------------------

type TruckCheckinInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	AppointmentID   *uuid.UUID
	InboundHeaderID *uuid.UUID
	VehicleNo       string
	DriverName      string
	DriverLicense   string
	SealNo          string
	Notes           string
	CheckedInBy     *uuid.UUID
}

type TruckCheckinOutput struct {
	CheckinID uuid.UUID
	CheckinNo string
}

type TruckCheckinUseCase struct {
	uow         transaction.UnitOfWork
	checkinRepo repository.TruckCheckinRepository
	aptRepo     repository.DockAppointmentRepository
	log         *zap.Logger
}

func NewTruckCheckinUseCase(
	uow transaction.UnitOfWork,
	checkinRepo repository.TruckCheckinRepository,
	aptRepo repository.DockAppointmentRepository,
	log *zap.Logger,
) *TruckCheckinUseCase {
	return &TruckCheckinUseCase{
		uow:         uow,
		checkinRepo: checkinRepo,
		aptRepo:     aptRepo,
		log:         log,
	}
}

func (uc *TruckCheckinUseCase) Execute(ctx context.Context, input TruckCheckinInput) (*TruckCheckinOutput, error) {
	// 1. Validate vehicle number
	if input.VehicleNo == "" {
		return nil, apperr.ErrBadRequest("vehicle_no is required for truck check-in")
	}

	// 2. If appointment is linked, validate it
	if input.AppointmentID != nil {
		apt, err := uc.aptRepo.FindByID(ctx, input.TenantID, *input.AppointmentID)
		if err != nil {
			return nil, err
		}
		if apt.AppointmentStatus == domain.AppointmentStatusCancelled {
			return nil, apperr.ErrConflict("cannot check in against a cancelled appointment")
		}

		// Use appointment's inbound if not explicitly provided
		if input.InboundHeaderID == nil && apt.InboundHeaderID != nil {
			input.InboundHeaderID = apt.InboundHeaderID
		}
	}

	// 3. Generate checkin number
	now := time.Now().UTC()
	count, err := uc.checkinRepo.CountByTenantAndDate(ctx, input.TenantID, now)
	if err != nil {
		return nil, apperr.ErrInternal("failed to generate checkin number").WithCause(err)
	}
	checkinNo := domain.NewCheckinNo(count + 1)

	// 4. Build checkin record
	checkin := &domain.TruckCheckin{
		ID:              uuid.New(),
		TenantID:        input.TenantID,
		WarehouseID:     input.WarehouseID,
		AppointmentID:   input.AppointmentID,
		InboundHeaderID: input.InboundHeaderID,
		CheckinNo:       checkinNo,
		CheckinStatus:   domain.CheckinStatusCheckedIn,
		VehicleNo:       input.VehicleNo,
		DriverName:      input.DriverName,
		DriverLicense:   input.DriverLicense,
		SealNo:          input.SealNo,
		CheckinTime:     &now,
		Notes:           input.Notes,
		CheckedInBy:     input.CheckedInBy,
	}

	// 5. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.checkinRepo.Save(txCtx, checkin); err != nil {
			return err
		}

		// Update appointment status to ARRIVED if linked
		if input.AppointmentID != nil {
			if err := uc.aptRepo.UpdateStatus(txCtx, input.TenantID, *input.AppointmentID, domain.AppointmentStatusArrived); err != nil {
				uc.log.Warn("failed to update appointment status on checkin", zap.Error(err))
			}
		}

		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create truck check-in").WithCause(err)
	}

	return &TruckCheckinOutput{
		CheckinID: checkin.ID,
		CheckinNo: checkinNo,
	}, nil
}

// ---- Truck Arrival (transition inbound to ARRIVED) ----------------------

type TruckArrivalInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	CheckinID       *uuid.UUID
	DockID          *uuid.UUID
	ArrivedBy       *uuid.UUID
}

type TruckArrivalOutput struct {
	InboundID uuid.UUID
	Status    string
}

type TruckArrivalUseCase struct {
	uow         transaction.UnitOfWork
	inboundRepo repository.InboundRepository
	checkinRepo repository.TruckCheckinRepository
	log         *zap.Logger
}

func NewTruckArrivalUseCase(
	uow transaction.UnitOfWork,
	inboundRepo repository.InboundRepository,
	checkinRepo repository.TruckCheckinRepository,
	log *zap.Logger,
) *TruckArrivalUseCase {
	return &TruckArrivalUseCase{
		uow:         uow,
		inboundRepo: inboundRepo,
		checkinRepo: checkinRepo,
		log:         log,
	}
}

func (uc *TruckArrivalUseCase) Execute(ctx context.Context, input TruckArrivalInput) (*TruckArrivalOutput, error) {
	// 1. Fetch inbound with tenant+warehouse isolation
	inbound, err := uc.inboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
	if err != nil {
		return nil, err
	}

	// 2. Validate state machine transition (SCHEDULED → ARRIVED)
	if err := inbound.TransitionTo(domain.InboundStatusArrived); err != nil {
		return nil, apperr.New(409, apperr.CodeWorkflowViolation, err.Error())
	}

	// 3. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		// 3a. Update inbound status to ARRIVED
		if err := uc.inboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundHeaderID, domain.InboundStatusArrived); err != nil {
			return err
		}

		// 3b. If a checkin is linked, assign the dock
		if input.CheckinID != nil && input.DockID != nil {
			if err := uc.checkinRepo.UpdateDockAssignment(txCtx, input.TenantID, *input.CheckinID, *input.DockID); err != nil {
				uc.log.Warn("failed to assign dock to checkin", zap.Error(err))
			}
			if err := uc.checkinRepo.UpdateStatus(txCtx, input.TenantID, *input.CheckinID, domain.CheckinStatusAtDock); err != nil {
				uc.log.Warn("failed to update checkin status to AT_DOCK", zap.Error(err))
			}
		}

		// 3c. Set arrival date on the inbound
		now := time.Now().UTC()
		inbound.ArrivalDate = &now
		if err := uc.inboundRepo.Update(txCtx, inbound); err != nil {
			return err
		}

		// 3d. Publish TruckArrived event
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":    input.TenantID,
			"warehouse_id": input.WarehouseID,
			"inbound_id":   input.InboundHeaderID,
			"inbound_no":   inbound.InboundNo,
			"checkin_id":   input.CheckinID,
			"dock_id":      input.DockID,
			"arrived_at":   now,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InboundHeader",
			AggregateID:   input.InboundHeaderID,
			EventType:     "TruckArrivedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event for truck arrival", zap.Error(err))
		}

		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to process truck arrival").WithCause(err)
	}

	return &TruckArrivalOutput{
		InboundID: input.InboundHeaderID,
		Status:    domain.InboundStatusArrived.String(),
	}, nil
}
