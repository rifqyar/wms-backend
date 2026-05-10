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

// TruckCheckinRepository defines persistence for truck check-in records.
type TruckCheckinRepository interface {
	Save(ctx context.Context, checkin *domain.TruckCheckin) error
	FindByID(ctx context.Context, tenantID, checkinID uuid.UUID) (*domain.TruckCheckin, error)
	UpdateStatus(ctx context.Context, tenantID, checkinID uuid.UUID, status domain.CheckinStatus) error
	UpdateDockAssignment(ctx context.Context, tenantID, checkinID, dockID uuid.UUID) error
	CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
}

type truckCheckinRepository struct {
	defaultDB *gorm.DB
}

func NewTruckCheckinRepository(db *gorm.DB) TruckCheckinRepository {
	return &truckCheckinRepository{defaultDB: db}
}

func (r *truckCheckinRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *truckCheckinRepository) Save(ctx context.Context, checkin *domain.TruckCheckin) error {
	return r.db(ctx).WithContext(ctx).Create(checkin).Error
}

func (r *truckCheckinRepository) FindByID(ctx context.Context, tenantID, checkinID uuid.UUID) (*domain.TruckCheckin, error) {
	var checkin domain.TruckCheckin
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, checkinID).
		First(&checkin).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("truck checkin")
	}
	return &checkin, err
}

func (r *truckCheckinRepository) UpdateStatus(ctx context.Context, tenantID, checkinID uuid.UUID, status domain.CheckinStatus) error {
	updates := map[string]any{
		"checkin_status": status,
	}

	// Set checkin_time when status transitions to CHECKED_IN
	if status == domain.CheckinStatusCheckedIn {
		now := time.Now().UTC()
		updates["checkin_time"] = now
	}

	// Set checkout_time when status transitions to CHECKED_OUT
	if status == domain.CheckinStatusCheckedOut {
		now := time.Now().UTC()
		updates["checkout_time"] = now
	}

	result := r.db(ctx).WithContext(ctx).
		Model(&domain.TruckCheckin{}).
		Where("tenant_id = ? AND id = ?", tenantID, checkinID).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("truck checkin")
	}
	return nil
}

func (r *truckCheckinRepository) UpdateDockAssignment(ctx context.Context, tenantID, checkinID, dockID uuid.UUID) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.TruckCheckin{}).
		Where("tenant_id = ? AND id = ?", tenantID, checkinID).
		Update("dock_id", dockID)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("truck checkin")
	}
	return nil
}

func (r *truckCheckinRepository) CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db(ctx).WithContext(ctx).
		Model(&domain.TruckCheckin{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, startOfDay, endOfDay).
		Count(&count).Error

	return count, err
}
