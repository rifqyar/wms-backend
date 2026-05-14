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

// ---- Create Dock Appointment -------------------------------------------

type CreateDockAppointmentInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	DockID          uuid.UUID
	InboundHeaderID *uuid.UUID
	AppointmentType int
	ScheduledStart  time.Time
	ScheduledEnd    time.Time
	CarrierName     string
	VehicleNo       string
	DriverName      string
	DriverPhone     string
	Notes           string
	CreatedBy       *uuid.UUID
}

type CreateDockAppointmentOutput struct {
	AppointmentID uuid.UUID
	AppointmentNo string
}

type CreateDockAppointmentUseCase struct {
	uow     transaction.UnitOfWork
	aptRepo repository.DockAppointmentRepository
	log     *zap.Logger
}

func NewCreateDockAppointmentUseCase(
	uow transaction.UnitOfWork,
	aptRepo repository.DockAppointmentRepository,
	log *zap.Logger,
) *CreateDockAppointmentUseCase {
	return &CreateDockAppointmentUseCase{uow: uow, aptRepo: aptRepo, log: log}
}

func (uc *CreateDockAppointmentUseCase) Execute(ctx context.Context, input CreateDockAppointmentInput) (*CreateDockAppointmentOutput, error) {
	// 1. Validate schedule window
	if !input.ScheduledEnd.After(input.ScheduledStart) {
		return nil, apperr.ErrBadRequest("scheduled_end must be after scheduled_start")
	}

	if input.ScheduledStart.Before(time.Now().UTC()) {
		return nil, apperr.ErrBadRequest("cannot schedule appointments in the past")
	}

	// 2. Check for overlapping appointments on the same dock
	overlapping, err := uc.aptRepo.FindOverlapping(
		ctx, input.TenantID, input.WarehouseID, input.DockID,
		input.ScheduledStart, input.ScheduledEnd, nil,
	)
	if err != nil {
		return nil, apperr.ErrInternal("failed to check dock availability").WithCause(err)
	}
	if len(overlapping) > 0 {
		return nil, apperr.ErrConflict("dock schedule conflict: overlapping appointment exists for " +
			overlapping[0].AppointmentNo + " (" +
			overlapping[0].ScheduledStart.Format(time.RFC3339) + " - " +
			overlapping[0].ScheduledEnd.Format(time.RFC3339) + ")")
	}

	// 3. Generate appointment number
	now := time.Now().UTC()
	count, err := uc.aptRepo.CountByTenantAndDate(ctx, input.TenantID, now)
	if err != nil {
		return nil, apperr.ErrInternal("failed to generate appointment number").WithCause(err)
	}
	aptNo := domain.NewAppointmentNo(count + 1)

	// 4. Build appointment
	apt := &domain.DockAppointment{
		ID:                uuid.New(),
		TenantID:          input.TenantID,
		WarehouseID:       input.WarehouseID,
		DockID:            input.DockID,
		InboundHeaderID:   input.InboundHeaderID,
		AppointmentNo:     aptNo,
		AppointmentStatus: domain.AppointmentStatusScheduled,
		AppointmentType:   domain.AppointmentType(input.AppointmentType),
		ScheduledStart:    input.ScheduledStart,
		ScheduledEnd:      input.ScheduledEnd,
		CarrierName:       input.CarrierName,
		VehicleNo:         input.VehicleNo,
		DriverName:        input.DriverName,
		DriverPhone:       input.DriverPhone,
		Notes:             input.Notes,
		CreatedBy:         input.CreatedBy,
	}

	// 5. Execute in transaction
	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.aptRepo.Save(txCtx, apt); err != nil {
			return err
		}

		// Publish DockAssigned event
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":       input.TenantID,
			"warehouse_id":    input.WarehouseID,
			"appointment_id":  apt.ID,
			"appointment_no":  aptNo,
			"dock_id":         input.DockID,
			"inbound_id":      input.InboundHeaderID,
			"scheduled_start": input.ScheduledStart,
			"scheduled_end":   input.ScheduledEnd,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "DockAppointment",
			AggregateID:   apt.ID,
			EventType:     "DockAssignedEvent",
			EventPayload:  eventPayload,
		}

		if err := transaction.GetTx(txCtx, nil).Create(outboxEvent).Error; err != nil {
			uc.log.Error("failed to create outbox event for dock assignment", zap.Error(err))
		}

		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create dock appointment").WithCause(err)
	}

	return &CreateDockAppointmentOutput{
		AppointmentID: apt.ID,
		AppointmentNo: aptNo,
	}, nil
}

// ---- List Dock Appointments --------------------------------------------

type ListDockAppointmentsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.AppointmentStatus
}

type ListDockAppointmentsOutput struct {
	Appointments []*domain.DockAppointment
	Total        int64
}

type ListDockAppointmentsUseCase struct {
	aptRepo repository.DockAppointmentRepository
}

func NewListDockAppointmentsUseCase(aptRepo repository.DockAppointmentRepository) *ListDockAppointmentsUseCase {
	return &ListDockAppointmentsUseCase{aptRepo: aptRepo}
}

func (uc *ListDockAppointmentsUseCase) Execute(ctx context.Context, input ListDockAppointmentsInput) (*ListDockAppointmentsOutput, error) {
	appointments, total, err := uc.aptRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListDockAppointmentsOutput{Appointments: appointments, Total: total}, nil
}

type ListDocksUseCase struct {
	aptRepo repository.DockAppointmentRepository
}

func NewListDocksUseCase(aptRepo repository.DockAppointmentRepository) *ListDocksUseCase {
	return &ListDocksUseCase{aptRepo: aptRepo}
}

func (uc *ListDocksUseCase) Execute(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.Dock, error) {
	return uc.aptRepo.ListDocks(ctx, tenantID, warehouseID)
}
