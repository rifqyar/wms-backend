package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// DockAppointmentRepository defines persistence for dock appointments.
type DockAppointmentRepository interface {
	Save(ctx context.Context, apt *domain.DockAppointment) error
	FindByID(ctx context.Context, tenantID, appointmentID uuid.UUID) (*domain.DockAppointment, error)
	ListDocks(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.Dock, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.AppointmentStatus) ([]*domain.DockAppointment, int64, error)
	UpdateStatus(ctx context.Context, tenantID, appointmentID uuid.UUID, status domain.AppointmentStatus) error
	FindOverlapping(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) ([]*domain.DockAppointment, error)
	CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
}

type dockAppointmentRepository struct {
	defaultDB *gorm.DB
}

func NewDockAppointmentRepository(db *gorm.DB) DockAppointmentRepository {
	return &dockAppointmentRepository{defaultDB: db}
}

func (r *dockAppointmentRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *dockAppointmentRepository) Save(ctx context.Context, apt *domain.DockAppointment) error {
	return r.db(ctx).WithContext(ctx).Create(apt).Error
}

func (r *dockAppointmentRepository) FindByID(ctx context.Context, tenantID, appointmentID uuid.UUID) (*domain.DockAppointment, error) {
	var apt domain.DockAppointment
	err := r.db(ctx).WithContext(ctx).
		Preload("Dock").
		Where("tenant_id = ? AND id = ?", tenantID, appointmentID).
		First(&apt).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("dock appointment")
	}
	return &apt, err
}

func (r *dockAppointmentRepository) ListDocks(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.Dock, error) {
	var docks []*domain.Dock
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = ?", tenantID, warehouseID, true).
		Order("dock_code ASC").
		Find(&docks).Error
	return docks, err
}

func (r *dockAppointmentRepository) List(
	ctx context.Context,
	tenantID, warehouseID uuid.UUID,
	limit, offset int,
	status *domain.AppointmentStatus,
) ([]*domain.DockAppointment, int64, error) {
	var (
		appointments []*domain.DockAppointment
		total        int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)

	if status != nil {
		q = q.Where("appointment_status = ?", *status)
	}
	q.Model(&domain.DockAppointment{}).Count(&total)

	err := q.Preload("Dock").
		Order("scheduled_start ASC").
		Limit(limit).
		Offset(offset).
		Find(&appointments).Error

	return appointments, total, err
}

func (r *dockAppointmentRepository) UpdateStatus(ctx context.Context, tenantID, appointmentID uuid.UUID, status domain.AppointmentStatus) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.DockAppointment{}).
		Where("tenant_id = ? AND id = ?", tenantID, appointmentID).
		Update("appointment_status", status)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("dock appointment")
	}
	return nil
}

// FindOverlapping checks if any existing appointments overlap with the given time window
// for a specific dock. Used to prevent schedule conflicts.
func (r *dockAppointmentRepository) FindOverlapping(
	ctx context.Context,
	tenantID, warehouseID, dockID uuid.UUID,
	start, end time.Time,
	excludeID *uuid.UUID,
) ([]*domain.DockAppointment, error) {
	var overlapping []*domain.DockAppointment
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND dock_id = ?", tenantID, warehouseID, dockID).
		Where("appointment_status NOT IN (?, ?)", domain.AppointmentStatusCancelled, domain.AppointmentStatusCompleted).
		Where("scheduled_start < ? AND scheduled_end > ?", end, start)

	if excludeID != nil {
		q = q.Where("id != ?", *excludeID)
	}

	err := q.Find(&overlapping).Error
	return overlapping, err
}

func (r *dockAppointmentRepository) CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db(ctx).WithContext(ctx).
		Model(&domain.DockAppointment{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, startOfDay, endOfDay).
		Count(&count).Error

	return count, err
}
