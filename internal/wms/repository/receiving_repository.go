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

// ReceivingRepository defines the contract for wms_receiving persistence.
type ReceivingRepository interface {
	Save(ctx context.Context, receiving *domain.Receiving) error
	FindByID(ctx context.Context, tenantID, warehouseID, receivingID uuid.UUID) (*domain.Receiving, error)
	FindByInboundID(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID) (*domain.Receiving, error)
	UpdateStatus(ctx context.Context, tenantID, warehouseID, receivingID uuid.UUID, status domain.ReceivingStatus) error
	UpdateDetailReceivedQty(ctx context.Context, tenantID, detailID uuid.UUID, addedQty, damagedQty, rejectedQty float64) error
	CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
	SaveDetail(ctx context.Context, detail *domain.ReceivingDetail) error
}

type receivingRepository struct {
	defaultDB *gorm.DB
}

func NewReceivingRepository(db *gorm.DB) ReceivingRepository {
	return &receivingRepository{defaultDB: db}
}

func (r *receivingRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *receivingRepository) Save(ctx context.Context, receiving *domain.Receiving) error {
	return r.db(ctx).WithContext(ctx).Create(receiving).Error
}

func (r *receivingRepository) FindByID(ctx context.Context, tenantID, warehouseID, receivingID uuid.UUID) (*domain.Receiving, error) {
	var receiving domain.Receiving
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, receivingID).
		First(&receiving).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("receiving document")
	}
	return &receiving, err
}

func (r *receivingRepository) FindByInboundID(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID) (*domain.Receiving, error) {
	var receiving domain.Receiving
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND inbound_header_id = ?", tenantID, warehouseID, inboundID).
		First(&receiving).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("receiving document")
	}
	return &receiving, err
}

func (r *receivingRepository) UpdateStatus(ctx context.Context, tenantID, warehouseID, receivingID uuid.UUID, status domain.ReceivingStatus) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.Receiving{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, receivingID).
		Update("receiving_status", status)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("receiving document")
	}
	return nil
}

// UpdateDetailReceivedQty atomically updates quantities on a receiving detail line.
func (r *receivingRepository) UpdateDetailReceivedQty(
	ctx context.Context,
	tenantID, detailID uuid.UUID,
	addedQty, damagedQty, rejectedQty float64,
) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.ReceivingDetail{}).
		Where("tenant_id = ? AND id = ?", tenantID, detailID).
		Updates(map[string]interface{}{
			"received_qty": gorm.Expr("received_qty + ?", addedQty),
			"damaged_qty":  gorm.Expr("damaged_qty + ?", damagedQty),
			"rejected_qty": gorm.Expr("rejected_qty + ?", rejectedQty),
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("receiving detail")
	}
	return nil
}

func (r *receivingRepository) CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db(ctx).WithContext(ctx).
		Model(&domain.Receiving{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, startOfDay, endOfDay).
		Count(&count).Error

	return count, err
}

func (r *receivingRepository) SaveDetail(ctx context.Context, detail *domain.ReceivingDetail) error {
	return r.db(ctx).WithContext(ctx).Create(detail).Error
}
