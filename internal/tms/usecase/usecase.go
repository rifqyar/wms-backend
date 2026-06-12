package usecase

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	intdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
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

func publishAppointmentPlanned(ctx context.Context, appointment *domain.Appointment) error {
	payload, _ := json.Marshal(map[string]any{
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
	outboxEvent := &intdomain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      appointment.TenantID,
		AggregateType: "TMSAppointment",
		AggregateID:   appointment.ID,
		EventType:     "AppointmentPlanned",
		EventPayload:  payload,
	}
	return transaction.GetTx(ctx, nil).Create(outboxEvent).Error
}

func normalizeStatus(status, fallback string) string {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status == "" {
		return fallback
	}
	return status
}
