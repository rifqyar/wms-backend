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

// PutawayRepository defines the contract for wms_putaway persistence.
type PutawayRepository interface {
	Save(ctx context.Context, putaway *domain.Putaway) error
	FindByID(ctx context.Context, tenantID, warehouseID, putawayID uuid.UUID) (*domain.Putaway, error)
	UpdateStatus(ctx context.Context, tenantID, warehouseID, putawayID uuid.UUID, status domain.PutawayStatus) error
	UpdateDetailStatus(ctx context.Context, tenantID, detailID uuid.UUID, status domain.PutawayStatus) error
	CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
}

type putawayRepository struct {
	defaultDB *gorm.DB
}

func NewPutawayRepository(db *gorm.DB) PutawayRepository {
	return &putawayRepository{defaultDB: db}
}

func (r *putawayRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *putawayRepository) Save(ctx context.Context, putaway *domain.Putaway) error {
	return r.db(ctx).WithContext(ctx).Create(putaway).Error
}

func (r *putawayRepository) FindByID(ctx context.Context, tenantID, warehouseID, putawayID uuid.UUID) (*domain.Putaway, error) {
	var putaway domain.Putaway
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, putawayID).
		First(&putaway).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("putaway document")
	}
	return &putaway, err
}

func (r *putawayRepository) UpdateStatus(ctx context.Context, tenantID, warehouseID, putawayID uuid.UUID, status domain.PutawayStatus) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.Putaway{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, putawayID).
		Update("putaway_status", status)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("putaway document")
	}
	return nil
}

func (r *putawayRepository) UpdateDetailStatus(ctx context.Context, tenantID, detailID uuid.UUID, status domain.PutawayStatus) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.PutawayDetail{}).
		Where("tenant_id = ? AND id = ?", tenantID, detailID).
		Update("putaway_status", status)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("putaway detail")
	}
	return nil
}

func (r *putawayRepository) CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db(ctx).WithContext(ctx).
		Model(&domain.Putaway{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, startOfDay, endOfDay).
		Count(&count).Error

	return count, err
}
