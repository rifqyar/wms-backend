package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/tms/domain"
	"github.com/rifqyar/wms-backend/internal/tms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type Service struct {
	uow  transaction.UnitOfWork
	repo repository.Repository
	log  *zap.Logger
}

func NewService(uow transaction.UnitOfWork, repo repository.Repository, log *zap.Logger) *Service {
	return &Service{uow: uow, repo: repo, log: log}
}

type CreateCarrierInput struct {
	TenantID    uuid.UUID
	CarrierCode string
	CarrierName string
	ContactName string
	Phone       string
	Email       string
}

type CreateVehicleInput struct {
	TenantID       uuid.UUID
	CarrierID      uuid.UUID
	PlateNo        string
	VehicleType    string
	CapacityWeight float64
	CapacityVolume float64
	Status         string
}

type CreateDriverInput struct {
	TenantID   uuid.UUID
	CarrierID  uuid.UUID
	DriverName string
	Phone      string
	LicenseNo  string
	Status     string
}

type CreateAppointmentInput struct {
	TenantID           uuid.UUID
	WarehouseID        uuid.UUID
	AppointmentType    string
	CarrierID          uuid.UUID
	VehicleID          *uuid.UUID
	DriverID           *uuid.UUID
	TrailerNumber      string
	IsDropAndHook      bool
	InboundSealNumber  string
	OutboundSealNumber string
	ScheduledTime      time.Time
	CreatedBy          *uuid.UUID
}

type CreateYardSlotInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	SlotCode    string
	SlotType    string
	Status      string
}

type CreateDockDoorInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	DockCode    string
	DockType    string
	Status      string
}

type GateCheckInInput struct {
	TenantID          uuid.UUID
	WarehouseID       uuid.UUID
	AppointmentID     uuid.UUID
	YardSlotID        *uuid.UUID
	InboundSealNumber string
	CheckedInAt       time.Time
}

type GateCheckOutInput struct {
	TenantID       uuid.UUID
	WarehouseID    uuid.UUID
	MovementID     uuid.UUID
	ReleaseTrailer bool
	CheckedOutAt   time.Time
}

type AssignDockInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	MovementID  uuid.UUID
	DockID      *uuid.UUID
	AssignedAt  time.Time
}

type StartDockExecutionInput struct {
	TenantID                  uuid.UUID
	WarehouseID               uuid.UUID
	MovementID                uuid.UUID
	VerifiedInboundSealNumber string
	StartedAt                 time.Time
}

type CompleteDockExecutionInput struct {
	TenantID                  uuid.UUID
	WarehouseID               uuid.UUID
	MovementID                uuid.UUID
	VerifiedInboundSealNumber string
	OutboundSealNumber        string
	CompletedAt               time.Time
}

func (s *Service) CreateCarrier(ctx context.Context, input CreateCarrierInput) (*domain.Carrier, error) {
	if strings.TrimSpace(input.CarrierCode) == "" || strings.TrimSpace(input.CarrierName) == "" {
		return nil, apperr.ErrBadRequest("carrier_code and carrier_name are required")
	}
	carrier := &domain.Carrier{
		ID:          uuid.New(),
		TenantID:    input.TenantID,
		CarrierCode: strings.ToUpper(strings.TrimSpace(input.CarrierCode)),
		CarrierName: strings.TrimSpace(input.CarrierName),
		ContactName: strings.TrimSpace(input.ContactName),
		Phone:       strings.TrimSpace(input.Phone),
		Email:       strings.TrimSpace(input.Email),
		IsActive:    true,
	}
	if err := s.repo.CreateCarrier(ctx, carrier); err != nil {
		return nil, apperr.ErrConflict("carrier code already exists or carrier could not be created").WithCause(err)
	}
	return carrier, nil
}

func (s *Service) ListCarriers(ctx context.Context, tenantID uuid.UUID, search string, limit, offset int) ([]domain.Carrier, int64, error) {
	return s.repo.ListCarriers(ctx, tenantID, search, limit, offset)
}

func (s *Service) CreateVehicle(ctx context.Context, input CreateVehicleInput) (*domain.Vehicle, error) {
	if strings.TrimSpace(input.PlateNo) == "" {
		return nil, apperr.ErrBadRequest("plate_no is required")
	}
	if _, err := s.repo.FindCarrier(ctx, input.TenantID, input.CarrierID); err != nil {
		return nil, err
	}
	status := normalizeStatus(input.Status, "ACTIVE")
	vehicle := &domain.Vehicle{
		ID:             uuid.New(),
		CarrierID:      input.CarrierID,
		PlateNo:        strings.ToUpper(strings.TrimSpace(input.PlateNo)),
		VehicleType:    strings.TrimSpace(input.VehicleType),
		CapacityWeight: input.CapacityWeight,
		CapacityVolume: input.CapacityVolume,
		Status:         status,
	}
	if err := s.repo.CreateVehicle(ctx, vehicle); err != nil {
		return nil, apperr.ErrConflict("vehicle plate already exists or vehicle could not be created").WithCause(err)
	}
	return vehicle, nil
}

func (s *Service) ListVehicles(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Vehicle, error) {
	if _, err := s.repo.FindCarrier(ctx, tenantID, carrierID); err != nil {
		return nil, err
	}
	return s.repo.ListVehicles(ctx, tenantID, carrierID)
}

func (s *Service) CreateDriver(ctx context.Context, input CreateDriverInput) (*domain.Driver, error) {
	if strings.TrimSpace(input.DriverName) == "" {
		return nil, apperr.ErrBadRequest("driver_name is required")
	}
	if _, err := s.repo.FindCarrier(ctx, input.TenantID, input.CarrierID); err != nil {
		return nil, err
	}
	driver := &domain.Driver{
		ID:         uuid.New(),
		CarrierID:  input.CarrierID,
		DriverName: strings.TrimSpace(input.DriverName),
		Phone:      strings.TrimSpace(input.Phone),
		LicenseNo:  strings.ToUpper(strings.TrimSpace(input.LicenseNo)),
		Status:     normalizeStatus(input.Status, "ACTIVE"),
	}
	if err := s.repo.CreateDriver(ctx, driver); err != nil {
		return nil, apperr.ErrConflict("driver license already exists or driver could not be created").WithCause(err)
	}
	return driver, nil
}

func (s *Service) ListDrivers(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Driver, error) {
	if _, err := s.repo.FindCarrier(ctx, tenantID, carrierID); err != nil {
		return nil, err
	}
	return s.repo.ListDrivers(ctx, tenantID, carrierID)
}

func (s *Service) CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*domain.Appointment, error) {
	appointmentType := strings.ToUpper(strings.TrimSpace(input.AppointmentType))
	if appointmentType != domain.AppointmentTypeInbound && appointmentType != domain.AppointmentTypeOutbound && appointmentType != domain.AppointmentTypeTransfer {
		return nil, apperr.ErrBadRequest("appointment_type must be INBOUND, OUTBOUND, or TRANSFER")
	}
	if input.ScheduledTime.IsZero() {
		return nil, apperr.ErrBadRequest("scheduled_time is required")
	}
	if _, err := s.repo.FindCarrier(ctx, input.TenantID, input.CarrierID); err != nil {
		return nil, err
	}

	var appointment *domain.Appointment
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		count, err := s.repo.CountAppointmentsByDate(txCtx, input.TenantID, time.Now().UTC())
		if err != nil {
			return err
		}
		appointment = &domain.Appointment{
			ID:                 uuid.New(),
			TenantID:           input.TenantID,
			WarehouseID:        input.WarehouseID,
			AppointmentNo:      domain.NewAppointmentNo(count + 1),
			AppointmentType:    appointmentType,
			CarrierID:          input.CarrierID,
			VehicleID:          input.VehicleID,
			DriverID:           input.DriverID,
			TrailerNumber:      strings.ToUpper(strings.TrimSpace(input.TrailerNumber)),
			IsDropAndHook:      input.IsDropAndHook,
			InboundSealNumber:  strings.TrimSpace(input.InboundSealNumber),
			OutboundSealNumber: strings.TrimSpace(input.OutboundSealNumber),
			ScheduledTime:      input.ScheduledTime.UTC(),
			Status:             domain.AppointmentStatusPlanned,
			CreatedBy:          input.CreatedBy,
		}
		if err := s.repo.CreateAppointment(txCtx, appointment); err != nil {
			return err
		}
		return publishAppointmentPlanned(txCtx, appointment)
	})
	if err != nil {
		s.log.Warn("create tms appointment failed", zap.Error(err))
		return nil, apperr.ErrInternal("failed to create appointment").WithCause(err)
	}
	return appointment, nil
}

func (s *Service) ListAppointments(ctx context.Context, tenantID, warehouseID uuid.UUID, status, appointmentType string, limit, offset int) ([]domain.Appointment, int64, error) {
	return s.repo.ListAppointments(ctx, tenantID, warehouseID, strings.ToUpper(status), strings.ToUpper(appointmentType), limit, offset)
}

func (s *Service) CreateYardSlot(ctx context.Context, input CreateYardSlotInput) (*domain.YardSlot, error) {
	if strings.TrimSpace(input.SlotCode) == "" {
		return nil, apperr.ErrBadRequest("slot_code is required")
	}
	slotType, err := normalizeYardSlotType(input.SlotType)
	if err != nil {
		return nil, err
	}
	status, err := normalizeResourceStatus(input.Status)
	if err != nil {
		return nil, err
	}
	slot := &domain.YardSlot{
		ID:          uuid.New(),
		TenantID:    input.TenantID,
		WarehouseID: input.WarehouseID,
		SlotCode:    strings.ToUpper(strings.TrimSpace(input.SlotCode)),
		SlotType:    slotType,
		Status:      status,
	}
	if err := s.repo.CreateYardSlot(ctx, slot); err != nil {
		return nil, apperr.ErrConflict("yard slot already exists or could not be created").WithCause(err)
	}
	return slot, nil
}

func (s *Service) ListYardSlots(ctx context.Context, tenantID, warehouseID uuid.UUID, status, slotType string, limit, offset int) ([]domain.YardSlot, int64, error) {
	normalizedStatus := ""
	if strings.TrimSpace(status) != "" {
		v, err := normalizeResourceStatus(status)
		if err != nil {
			return nil, 0, err
		}
		normalizedStatus = v
	}
	normalizedType := ""
	if strings.TrimSpace(slotType) != "" {
		v, err := normalizeYardSlotType(slotType)
		if err != nil {
			return nil, 0, err
		}
		normalizedType = v
	}
	return s.repo.ListYardSlots(ctx, tenantID, warehouseID, normalizedStatus, normalizedType, limit, offset)
}

func (s *Service) CreateDockDoor(ctx context.Context, input CreateDockDoorInput) (*domain.DockDoor, error) {
	if strings.TrimSpace(input.DockCode) == "" {
		return nil, apperr.ErrBadRequest("dock_code is required")
	}
	dockType, err := normalizeDockDoorType(input.DockType)
	if err != nil {
		return nil, err
	}
	status, err := normalizeResourceStatus(input.Status)
	if err != nil {
		return nil, err
	}
	dock := &domain.DockDoor{
		ID:          uuid.New(),
		TenantID:    input.TenantID,
		WarehouseID: input.WarehouseID,
		DockCode:    strings.ToUpper(strings.TrimSpace(input.DockCode)),
		DockType:    dockType,
		Status:      status,
	}
	if err := s.repo.CreateDockDoor(ctx, dock); err != nil {
		return nil, apperr.ErrConflict("dock door already exists or could not be created").WithCause(err)
	}
	return dock, nil
}

func (s *Service) ListDockDoors(ctx context.Context, tenantID, warehouseID uuid.UUID, status, dockType string, limit, offset int) ([]domain.DockDoor, int64, error) {
	normalizedStatus := ""
	if strings.TrimSpace(status) != "" {
		v, err := normalizeResourceStatus(status)
		if err != nil {
			return nil, 0, err
		}
		normalizedStatus = v
	}
	normalizedType := ""
	if strings.TrimSpace(dockType) != "" {
		v, err := normalizeDockDoorType(dockType)
		if err != nil {
			return nil, 0, err
		}
		normalizedType = v
	}
	return s.repo.ListDockDoors(ctx, tenantID, warehouseID, normalizedStatus, normalizedType, limit, offset)
}

func (s *Service) GateCheckIn(ctx context.Context, input GateCheckInInput) (*domain.YardMovement, error) {
	checkedInAt := input.CheckedInAt.UTC()
	if checkedInAt.IsZero() {
		checkedInAt = time.Now().UTC()
	}

	var movement *domain.YardMovement
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		appointment, err := s.repo.FindAppointment(txCtx, input.TenantID, input.WarehouseID, input.AppointmentID)
		if err != nil {
			return err
		}
		if appointment.Status == domain.AppointmentStatusCheckedOut {
			return apperr.ErrConflict("appointment is already checked out")
		}
		if _, err := s.repo.FindActiveMovementByAppointment(txCtx, input.TenantID, input.WarehouseID, input.AppointmentID); err == nil {
			return apperr.ErrConflict("appointment already has an active yard movement")
		} else if !isNotFound(err) {
			return err
		}
		inboundSeal := strings.TrimSpace(input.InboundSealNumber)
		if appointment.AppointmentType == domain.AppointmentTypeInbound && inboundSeal == "" {
			return apperr.ErrBadRequest("inbound_seal_number is required for inbound check-in")
		}

		slot, err := s.resolveYardSlot(txCtx, input.TenantID, input.WarehouseID, appointment.AppointmentType, input.YardSlotID)
		if err != nil {
			return err
		}
		if slot.Status != domain.ResourceStatusAvailable {
			return apperr.ErrConflict("yard slot is not available")
		}
		if err := s.repo.UpdateYardSlotStatus(txCtx, input.TenantID, input.WarehouseID, slot.ID, domain.ResourceStatusOccupied); err != nil {
			return err
		}
		if err := s.repo.UpdateAppointmentForCheckIn(txCtx, input.TenantID, input.WarehouseID, appointment.ID, domain.AppointmentStatusInYard, inboundSeal); err != nil {
			return err
		}

		movement = &domain.YardMovement{
			ID:                 uuid.New(),
			TenantID:           input.TenantID,
			WarehouseID:        input.WarehouseID,
			AppointmentID:      appointment.ID,
			YardSlotID:         &slot.ID,
			TrailerNumber:      strings.ToUpper(strings.TrimSpace(appointment.TrailerNumber)),
			IsDropAndHook:      appointment.IsDropAndHook,
			InboundSealNumber:  inboundSeal,
			OutboundSealNumber: appointment.OutboundSealNumber,
			CheckinTime:        &checkedInAt,
			Status:             domain.YardMovementStatusInYard,
		}
		if err := s.repo.CreateYardMovement(txCtx, movement); err != nil {
			return err
		}
		if err := publishTMSEvent(txCtx, appointment.TenantID, "TMSYardMovement", movement.ID, "TruckCheckedIn", map[string]any{
			"tenant_id":           appointment.TenantID,
			"warehouse_id":        appointment.WarehouseID,
			"appointment_id":      appointment.ID,
			"movement_id":         movement.ID,
			"yard_slot_id":        slot.ID,
			"trailer_number":      movement.TrailerNumber,
			"is_drop_and_hook":    movement.IsDropAndHook,
			"inbound_seal_number": inboundSeal,
			"checkin_time":        checkedInAt,
		}); err != nil {
			return err
		}
		return publishTMSEvent(txCtx, appointment.TenantID, "TMSYardMovement", movement.ID, "TruckAssignedToYard", map[string]any{
			"tenant_id":      appointment.TenantID,
			"warehouse_id":   appointment.WarehouseID,
			"appointment_id": appointment.ID,
			"movement_id":    movement.ID,
			"yard_slot_id":   slot.ID,
			"slot_code":      slot.SlotCode,
		})
	})
	if err != nil {
		s.log.Warn("gate check-in failed", zap.Error(err))
		return nil, err
	}
	return movement, nil
}

func (s *Service) GateCheckOut(ctx context.Context, input GateCheckOutInput) (*domain.YardMovement, error) {
	checkedOutAt := input.CheckedOutAt.UTC()
	if checkedOutAt.IsZero() {
		checkedOutAt = time.Now().UTC()
	}
	var movement *domain.YardMovement
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		current, err := s.repo.FindYardMovement(txCtx, input.TenantID, input.WarehouseID, input.MovementID)
		if err != nil {
			return err
		}
		if current.Status == domain.YardMovementStatusCheckedOut {
			return apperr.ErrConflict("yard movement is already checked out")
		}
		status := domain.YardMovementStatusCheckedOut
		releaseSlot := true
		if current.IsDropAndHook && !input.ReleaseTrailer {
			status = domain.YardMovementStatusTrailerDropped
			releaseSlot = false
		}
		if err := s.repo.UpdateYardMovementForCheckout(txCtx, input.TenantID, input.WarehouseID, current.ID, checkedOutAt, status); err != nil {
			return err
		}
		if err := s.repo.UpdateAppointmentStatus(txCtx, input.TenantID, input.WarehouseID, current.AppointmentID, domain.AppointmentStatusCheckedOut); err != nil {
			return err
		}
		if releaseSlot && current.YardSlotID != nil {
			if err := s.repo.UpdateYardSlotStatus(txCtx, input.TenantID, input.WarehouseID, *current.YardSlotID, domain.ResourceStatusAvailable); err != nil {
				return err
			}
		}
		movement, err = s.repo.FindYardMovement(txCtx, input.TenantID, input.WarehouseID, current.ID)
		if err != nil {
			return err
		}
		return publishTMSEvent(txCtx, current.TenantID, "TMSYardMovement", current.ID, "TruckCheckedOut", map[string]any{
			"tenant_id":        current.TenantID,
			"warehouse_id":     current.WarehouseID,
			"appointment_id":   current.AppointmentID,
			"movement_id":      current.ID,
			"yard_slot_id":     current.YardSlotID,
			"checkout_time":    checkedOutAt,
			"status":           status,
			"release_trailer":  input.ReleaseTrailer,
			"is_drop_and_hook": current.IsDropAndHook,
		})
	})
	if err != nil {
		s.log.Warn("gate check-out failed", zap.Error(err))
		return nil, err
	}
	return movement, nil
}

func (s *Service) ListYardMovements(ctx context.Context, tenantID, warehouseID uuid.UUID, status string, limit, offset int) ([]domain.YardMovement, int64, error) {
	return s.repo.ListYardMovements(ctx, tenantID, warehouseID, strings.ToUpper(strings.TrimSpace(status)), limit, offset)
}

func (s *Service) RefreshYardAnalytics(ctx context.Context, tenantID, warehouseID uuid.UUID) error {
	if err := s.repo.RefreshYardAnalytics(ctx, tenantID, warehouseID); err != nil {
		s.log.Warn("refresh yard analytics failed", zap.Error(err))
		return apperr.ErrInternal("failed to refresh yard analytics").WithCause(err)
	}
	return nil
}

func (s *Service) GetYardControlTower(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.YardControlTower, error) {
	if err := s.RefreshYardAnalytics(ctx, tenantID, warehouseID); err != nil {
		return nil, err
	}
	return s.repo.GetYardControlTower(ctx, tenantID, warehouseID)
}

func (s *Service) GetDockControlTower(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.DockControlTower, error) {
	if err := s.RefreshYardAnalytics(ctx, tenantID, warehouseID); err != nil {
		return nil, err
	}
	return s.repo.GetDockControlTower(ctx, tenantID, warehouseID)
}

func (s *Service) AssignDock(ctx context.Context, input AssignDockInput) (*domain.YardMovement, error) {
	assignedAt := input.AssignedAt.UTC()
	if assignedAt.IsZero() {
		assignedAt = time.Now().UTC()
	}
	var movement *domain.YardMovement
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		current, err := s.repo.FindYardMovement(txCtx, input.TenantID, input.WarehouseID, input.MovementID)
		if err != nil {
			return err
		}
		if current.Status == domain.YardMovementStatusCheckedOut {
			return apperr.ErrConflict("checked-out movement cannot be assigned to dock")
		}
		if current.DockID != nil {
			return apperr.ErrConflict("movement already has a dock assignment")
		}
		if current.Appointment == nil {
			current.Appointment, err = s.repo.FindAppointment(txCtx, input.TenantID, input.WarehouseID, current.AppointmentID)
			if err != nil {
				return err
			}
		}
		dockTypes := compatibleDockTypes(current.Appointment.AppointmentType)
		dock, err := s.resolveDockDoor(txCtx, input.TenantID, input.WarehouseID, dockTypes, input.DockID)
		if err != nil {
			return err
		}
		if dock.Status != domain.ResourceStatusAvailable {
			return apperr.ErrConflict("dock door is not available")
		}
		if !dockTypeCompatible(dock.DockType, dockTypes) {
			return apperr.ErrConflict("dock door type is not compatible with appointment type")
		}
		if _, err := s.repo.FindActiveMovementByDock(txCtx, input.TenantID, input.WarehouseID, dock.ID); err == nil {
			return apperr.ErrConflict("dock door already has an active assignment")
		} else if !isNotFound(err) {
			return err
		}
		if err := s.repo.UpdateYardMovementForDockAssignment(txCtx, input.TenantID, input.WarehouseID, current.ID, dock.ID, assignedAt, domain.YardMovementStatusAtDock); err != nil {
			return err
		}
		if err := s.repo.UpdateDockDoorStatus(txCtx, input.TenantID, input.WarehouseID, dock.ID, domain.ResourceStatusOccupied); err != nil {
			return err
		}
		if current.YardSlotID != nil {
			if err := s.repo.UpdateYardSlotStatus(txCtx, input.TenantID, input.WarehouseID, *current.YardSlotID, domain.ResourceStatusAvailable); err != nil {
				return err
			}
		}
		if err := s.repo.UpdateAppointmentStatus(txCtx, input.TenantID, input.WarehouseID, current.AppointmentID, domain.AppointmentStatusAtDock); err != nil {
			return err
		}
		movement, err = s.repo.FindYardMovement(txCtx, input.TenantID, input.WarehouseID, current.ID)
		if err != nil {
			return err
		}
		return publishTMSEvent(txCtx, current.TenantID, "TMSYardMovement", current.ID, "DockAssigned", map[string]any{
			"tenant_id":        current.TenantID,
			"warehouse_id":     current.WarehouseID,
			"appointment_id":   current.AppointmentID,
			"movement_id":      current.ID,
			"dock_id":          dock.ID,
			"dock_code":        dock.DockCode,
			"dock_type":        dock.DockType,
			"yard_slot_id":     current.YardSlotID,
			"assigned_at":      assignedAt,
			"appointment_type": current.Appointment.AppointmentType,
		})
	})
	if err != nil {
		s.log.Warn("dock assignment failed", zap.Error(err))
		return nil, err
	}
	return movement, nil
}

func (s *Service) StartLoading(ctx context.Context, input StartDockExecutionInput) (*domain.YardMovement, error) {
	return s.startDockExecution(ctx, input, domain.YardMovementStatusLoading, domain.AppointmentStatusLoading, "LoadingStarted")
}

func (s *Service) CompleteLoading(ctx context.Context, input CompleteDockExecutionInput) (*domain.YardMovement, error) {
	outboundSeal := strings.TrimSpace(input.OutboundSealNumber)
	if outboundSeal == "" {
		return nil, apperr.ErrBadRequest("outbound_seal_number is required before loading can be completed")
	}
	return s.completeDockExecution(ctx, input, domain.YardMovementStatusLoading, "LoadingCompleted", outboundSeal)
}

func (s *Service) StartUnloading(ctx context.Context, input StartDockExecutionInput) (*domain.YardMovement, error) {
	return s.startDockExecution(ctx, input, domain.YardMovementStatusUnloading, domain.AppointmentStatusUnloading, "UnloadingStarted")
}

func (s *Service) CompleteUnloading(ctx context.Context, input CompleteDockExecutionInput) (*domain.YardMovement, error) {
	return s.completeDockExecution(ctx, input, domain.YardMovementStatusUnloading, "UnloadingCompleted", "")
}

func (s *Service) startDockExecution(ctx context.Context, input StartDockExecutionInput, movementStatus, appointmentStatus, eventType string) (*domain.YardMovement, error) {
	startedAt := input.StartedAt.UTC()
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	var movement *domain.YardMovement
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		current, appointment, err := s.loadExecutableMovement(txCtx, input.TenantID, input.WarehouseID, input.MovementID)
		if err != nil {
			return err
		}
		if current.Status != domain.YardMovementStatusAtDock {
			return apperr.ErrConflict("yard movement must be AT_DOCK before execution can start")
		}
		if movementStatus == domain.YardMovementStatusLoading && appointment.AppointmentType == domain.AppointmentTypeInbound {
			return apperr.ErrConflict("inbound appointments cannot start loading")
		}
		if movementStatus == domain.YardMovementStatusUnloading {
			if appointment.AppointmentType == domain.AppointmentTypeOutbound {
				return apperr.ErrConflict("outbound appointments cannot start unloading")
			}
			if !sealMatches(input.VerifiedInboundSealNumber, current.InboundSealNumber, appointment.InboundSealNumber) {
				return apperr.ErrBadRequest("verified_inbound_seal_number does not match the captured inbound seal")
			}
		}
		if err := s.repo.UpdateYardMovementForExecutionStart(txCtx, input.TenantID, input.WarehouseID, current.ID, startedAt, movementStatus); err != nil {
			return err
		}
		if err := s.repo.UpdateAppointmentStatus(txCtx, input.TenantID, input.WarehouseID, current.AppointmentID, appointmentStatus); err != nil {
			return err
		}
		movement, err = s.repo.FindYardMovement(txCtx, input.TenantID, input.WarehouseID, current.ID)
		if err != nil {
			return err
		}
		return publishTMSEvent(txCtx, current.TenantID, "TMSYardMovement", current.ID, eventType, map[string]any{
			"tenant_id":                    current.TenantID,
			"warehouse_id":                 current.WarehouseID,
			"appointment_id":               current.AppointmentID,
			"movement_id":                  current.ID,
			"dock_id":                      current.DockID,
			"appointment_type":             appointment.AppointmentType,
			"trailer_number":               current.TrailerNumber,
			"verified_inbound_seal_number": strings.TrimSpace(input.VerifiedInboundSealNumber),
			"started_at":                   startedAt,
		})
	})
	if err != nil {
		s.log.Warn("dock execution start failed", zap.String("event", eventType), zap.Error(err))
		return nil, err
	}
	return movement, nil
}

func (s *Service) completeDockExecution(ctx context.Context, input CompleteDockExecutionInput, expectedStatus, eventType, outboundSeal string) (*domain.YardMovement, error) {
	completedAt := input.CompletedAt.UTC()
	if completedAt.IsZero() {
		completedAt = time.Now().UTC()
	}
	var movement *domain.YardMovement
	err := s.uow.Do(ctx, func(txCtx context.Context) error {
		current, appointment, err := s.loadExecutableMovement(txCtx, input.TenantID, input.WarehouseID, input.MovementID)
		if err != nil {
			return err
		}
		if current.Status != expectedStatus {
			return apperr.ErrConflict("yard movement is not in the expected execution status")
		}
		if expectedStatus == domain.YardMovementStatusLoading && appointment.AppointmentType == domain.AppointmentTypeInbound {
			return apperr.ErrConflict("inbound appointments cannot complete loading")
		}
		if expectedStatus == domain.YardMovementStatusUnloading {
			if appointment.AppointmentType == domain.AppointmentTypeOutbound {
				return apperr.ErrConflict("outbound appointments cannot complete unloading")
			}
			if !sealMatches(input.VerifiedInboundSealNumber, current.InboundSealNumber, appointment.InboundSealNumber) {
				return apperr.ErrBadRequest("verified_inbound_seal_number does not match the captured inbound seal")
			}
		}
		if err := s.repo.UpdateYardMovementForExecutionComplete(txCtx, input.TenantID, input.WarehouseID, current.ID, completedAt, domain.YardMovementStatusCompleted, outboundSeal); err != nil {
			return err
		}
		if err := s.repo.UpdateAppointmentForExecution(txCtx, input.TenantID, input.WarehouseID, current.AppointmentID, domain.AppointmentStatusCompleted, outboundSeal); err != nil {
			return err
		}
		if current.DockID != nil {
			if err := s.repo.UpdateDockDoorStatus(txCtx, input.TenantID, input.WarehouseID, *current.DockID, domain.ResourceStatusAvailable); err != nil {
				return err
			}
		}
		movement, err = s.repo.FindYardMovement(txCtx, input.TenantID, input.WarehouseID, current.ID)
		if err != nil {
			return err
		}
		return publishTMSEvent(txCtx, current.TenantID, "TMSYardMovement", current.ID, eventType, map[string]any{
			"tenant_id":                    current.TenantID,
			"warehouse_id":                 current.WarehouseID,
			"appointment_id":               current.AppointmentID,
			"movement_id":                  current.ID,
			"dock_id":                      current.DockID,
			"appointment_type":             appointment.AppointmentType,
			"trailer_number":               current.TrailerNumber,
			"verified_inbound_seal_number": strings.TrimSpace(input.VerifiedInboundSealNumber),
			"outbound_seal_number":         outboundSeal,
			"completed_at":                 completedAt,
		})
	})
	if err != nil {
		s.log.Warn("dock execution complete failed", zap.String("event", eventType), zap.Error(err))
		return nil, err
	}
	return movement, nil
}

func (s *Service) loadExecutableMovement(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID) (*domain.YardMovement, *domain.Appointment, error) {
	current, err := s.repo.FindYardMovement(ctx, tenantID, warehouseID, movementID)
	if err != nil {
		return nil, nil, err
	}
	if current.Status == domain.YardMovementStatusCheckedOut || current.Status == domain.YardMovementStatusTrailerDropped {
		return nil, nil, apperr.ErrConflict("yard movement is not available for dock execution")
	}
	if current.Status == domain.YardMovementStatusCompleted {
		return nil, nil, apperr.ErrConflict("yard movement execution is already completed")
	}
	if current.DockID == nil {
		return nil, nil, apperr.ErrConflict("yard movement must have a dock assignment")
	}
	appointment := current.Appointment
	if appointment == nil {
		appointment, err = s.repo.FindAppointment(ctx, tenantID, warehouseID, current.AppointmentID)
		if err != nil {
			return nil, nil, err
		}
	}
	return current, appointment, nil
}

func sealMatches(candidate, movementSeal, appointmentSeal string) bool {
	candidate = strings.TrimSpace(candidate)
	expected := strings.TrimSpace(movementSeal)
	if expected == "" {
		expected = strings.TrimSpace(appointmentSeal)
	}
	return candidate != "" && strings.EqualFold(candidate, expected)
}

func publishAppointmentPlanned(ctx context.Context, appointment *domain.Appointment) error {
	return publishTMSEvent(ctx, appointment.TenantID, "TMSAppointment", appointment.ID, "AppointmentPlanned", map[string]any{
		"tenant_id":        appointment.TenantID,
		"warehouse_id":     appointment.WarehouseID,
		"appointment_id":   appointment.ID,
		"appointment_no":   appointment.AppointmentNo,
		"appointment_type": appointment.AppointmentType,
		"carrier_id":       appointment.CarrierID,
		"scheduled_time":   appointment.ScheduledTime,
		"is_drop_and_hook": appointment.IsDropAndHook,
		"trailer_number":   appointment.TrailerNumber,
	})
}

func publishTMSEvent(ctx context.Context, tenantID uuid.UUID, aggregateType string, aggregateID uuid.UUID, eventType string, payloadMap map[string]any) error {
	payload, err := json.Marshal(payloadMap)
	if err != nil {
		return err
	}
	tx := transaction.GetTx(ctx, nil)
	if tx == nil {
		return nil
	}
	return tx.Exec(`
		INSERT INTO integration.integration_outbox
			(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
		uuid.New(), tenantID, aggregateType, aggregateID, eventType, string(payload),
	).Error
}

func normalizeStatus(status, fallback string) string {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status == "" {
		return fallback
	}
	return status
}

func normalizeYardSlotType(slotType string) (string, error) {
	slotType = normalizeStatus(slotType, domain.YardSlotTypeGeneral)
	switch slotType {
	case domain.YardSlotTypeInbound, domain.YardSlotTypeOutbound, domain.YardSlotTypeGeneral, domain.YardSlotTypeTrailer:
		return slotType, nil
	default:
		return "", apperr.ErrBadRequest("slot_type must be INBOUND, OUTBOUND, GENERAL, or TRAILER")
	}
}

func normalizeDockDoorType(dockType string) (string, error) {
	dockType = normalizeStatus(dockType, domain.DockDoorTypeDual)
	switch dockType {
	case domain.DockDoorTypeInbound, domain.DockDoorTypeOutbound, domain.DockDoorTypeCrossDock, domain.DockDoorTypeDual:
		return dockType, nil
	default:
		return "", apperr.ErrBadRequest("dock_type must be INBOUND, OUTBOUND, CROSS_DOCK, or DUAL")
	}
}

func normalizeResourceStatus(status string) (string, error) {
	status = normalizeStatus(status, domain.ResourceStatusAvailable)
	switch status {
	case domain.ResourceStatusAvailable, domain.ResourceStatusReserved, domain.ResourceStatusOccupied, domain.ResourceStatusUnavailable:
		return status, nil
	default:
		return "", apperr.ErrBadRequest("status must be AVAILABLE, RESERVED, OCCUPIED, or UNAVAILABLE")
	}
}

func (s *Service) resolveYardSlot(ctx context.Context, tenantID, warehouseID uuid.UUID, appointmentType string, yardSlotID *uuid.UUID) (*domain.YardSlot, error) {
	if yardSlotID != nil {
		return s.repo.FindYardSlot(ctx, tenantID, warehouseID, *yardSlotID)
	}
	slotType := domain.YardSlotTypeGeneral
	switch appointmentType {
	case domain.AppointmentTypeInbound:
		slotType = domain.YardSlotTypeInbound
	case domain.AppointmentTypeOutbound:
		slotType = domain.YardSlotTypeOutbound
	}
	return s.repo.FindFirstAvailableYardSlot(ctx, tenantID, warehouseID, slotType)
}

func isNotFound(err error) bool {
	var appErr *apperr.AppError
	return errors.As(err, &appErr) && appErr.Code == apperr.CodeNotFound
}

func compatibleDockTypes(appointmentType string) []string {
	switch appointmentType {
	case domain.AppointmentTypeInbound:
		return []string{domain.DockDoorTypeInbound, domain.DockDoorTypeDual}
	case domain.AppointmentTypeOutbound:
		return []string{domain.DockDoorTypeOutbound, domain.DockDoorTypeDual}
	case domain.AppointmentTypeTransfer:
		return []string{domain.DockDoorTypeCrossDock, domain.DockDoorTypeDual}
	default:
		return []string{domain.DockDoorTypeDual}
	}
}

func dockTypeCompatible(dockType string, allowed []string) bool {
	for _, candidate := range allowed {
		if dockType == candidate {
			return true
		}
	}
	return false
}

func (s *Service) resolveDockDoor(ctx context.Context, tenantID, warehouseID uuid.UUID, dockTypes []string, dockID *uuid.UUID) (*domain.DockDoor, error) {
	if dockID != nil {
		return s.repo.FindDockDoor(ctx, tenantID, warehouseID, *dockID)
	}
	return s.repo.FindFirstAvailableDockDoor(ctx, tenantID, warehouseID, dockTypes)
}
