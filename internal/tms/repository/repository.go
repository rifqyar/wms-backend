package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/tms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"gorm.io/gorm"
)

type Repository interface {
	CreateCarrier(ctx context.Context, carrier *domain.Carrier) error
	ListCarriers(ctx context.Context, tenantID uuid.UUID, search string, limit, offset int) ([]domain.Carrier, int64, error)
	FindCarrier(ctx context.Context, tenantID, carrierID uuid.UUID) (*domain.Carrier, error)
	CreateVehicle(ctx context.Context, vehicle *domain.Vehicle) error
	ListVehicles(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Vehicle, error)
	CreateDriver(ctx context.Context, driver *domain.Driver) error
	ListDrivers(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Driver, error)
	CreateAppointment(ctx context.Context, appointment *domain.Appointment) error
	ListAppointments(ctx context.Context, tenantID, warehouseID uuid.UUID, status, appointmentType string, limit, offset int) ([]domain.Appointment, int64, error)
	CountAppointmentsByDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
}

type repository struct {
	defaultDB *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{defaultDB: db}
}

func (r *repository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *repository) CreateCarrier(ctx context.Context, carrier *domain.Carrier) error {
	return r.db(ctx).WithContext(ctx).Create(carrier).Error
}

func (r *repository) ListCarriers(ctx context.Context, tenantID uuid.UUID, search string, limit, offset int) ([]domain.Carrier, int64, error) {
	var rows []domain.Carrier
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.Carrier{}).Where("tenant_id = ?", tenantID)
	if s := strings.TrimSpace(search); s != "" {
		pattern := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(carrier_code) LIKE ? OR LOWER(carrier_name) LIKE ?", pattern, pattern)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("carrier_name ASC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) FindCarrier(ctx context.Context, tenantID, carrierID uuid.UUID) (*domain.Carrier, error) {
	var carrier domain.Carrier
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, carrierID).
		First(&carrier).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("carrier")
	}
	return &carrier, err
}

func (r *repository) CreateVehicle(ctx context.Context, vehicle *domain.Vehicle) error {
	return r.db(ctx).WithContext(ctx).Create(vehicle).Error
}

func (r *repository) ListVehicles(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Vehicle, error) {
	var rows []domain.Vehicle
	err := r.db(ctx).WithContext(ctx).
		Joins("JOIN tms.tms_carriers c ON c.id = tms.tms_vehicles.carrier_id").
		Where("c.tenant_id = ? AND tms.tms_vehicles.carrier_id = ?", tenantID, carrierID).
		Order("plate_no ASC").
		Find(&rows).Error
	return rows, err
}

func (r *repository) CreateDriver(ctx context.Context, driver *domain.Driver) error {
	return r.db(ctx).WithContext(ctx).Create(driver).Error
}

func (r *repository) ListDrivers(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Driver, error) {
	var rows []domain.Driver
	err := r.db(ctx).WithContext(ctx).
		Joins("JOIN tms.tms_carriers c ON c.id = tms.tms_drivers.carrier_id").
		Where("c.tenant_id = ? AND tms.tms_drivers.carrier_id = ?", tenantID, carrierID).
		Order("driver_name ASC").
		Find(&rows).Error
	return rows, err
}

func (r *repository) CreateAppointment(ctx context.Context, appointment *domain.Appointment) error {
	return r.db(ctx).WithContext(ctx).Create(appointment).Error
}

func (r *repository) ListAppointments(ctx context.Context, tenantID, warehouseID uuid.UUID, status, appointmentType string, limit, offset int) ([]domain.Appointment, int64, error) {
	var rows []domain.Appointment
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if appointmentType != "" {
		q = q.Where("appointment_type = ?", appointmentType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Carrier").Preload("Vehicle").Preload("Driver").
		Order("scheduled_time ASC").
		Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) CountAppointmentsByDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	err := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, start, end).
		Count(&count).Error
	return count, err
}
