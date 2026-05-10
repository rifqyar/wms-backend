// Package repository contains WMS persistence implementations.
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

// InboundRepository defines the WMS inbound persistence contract.
type InboundRepository interface {
	Save(ctx context.Context, inbound *domain.InboundHeader) error
	FindByID(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID) (*domain.InboundHeader, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.InboundStatus) ([]*domain.InboundHeader, int64, error)
	Update(ctx context.Context, inbound *domain.InboundHeader) error
	FindByInboundNo(ctx context.Context, tenantID uuid.UUID, inboundNo string) (*domain.InboundHeader, error)
	UpdateStatus(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID, newStatus domain.InboundStatus) error
	CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
	DeleteDetails(ctx context.Context, inboundHeaderID uuid.UUID) error
	UpdateDetailReceivedQty(ctx context.Context, tenantID, detailID uuid.UUID, addedQty float64) error
	UpdateDetail(ctx context.Context, detail *domain.InboundDetail) error
}

// inboundRepository implements InboundRepository using GORM.
type inboundRepository struct {
	defaultDB *gorm.DB
}

func NewInboundRepository(db *gorm.DB) InboundRepository {
	return &inboundRepository{defaultDB: db}
}

func (r *inboundRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *inboundRepository) Save(ctx context.Context, inbound *domain.InboundHeader) error {
	return r.db(ctx).WithContext(ctx).Create(inbound).Error
}

func (r *inboundRepository) FindByID(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID) (*domain.InboundHeader, error) {
	var inbound domain.InboundHeader
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, inboundID).
		First(&inbound).Error
		
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("inbound header")
	}
	return &inbound, err
}

func (r *inboundRepository) List(
	ctx context.Context,
	tenantID, warehouseID uuid.UUID,
	limit, offset int,
	status *domain.InboundStatus,
) ([]*domain.InboundHeader, int64, error) {
	var (
		inbounds []*domain.InboundHeader
		total    int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
		
	if status != nil {
		q = q.Where("inbound_status = ?", *status)
	}
	q.Model(&domain.InboundHeader{}).Count(&total)
	
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&inbounds).Error
		
	return inbounds, total, err
}

func (r *inboundRepository) Update(ctx context.Context, inbound *domain.InboundHeader) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", inbound.TenantID, inbound.WarehouseID, inbound.ID).
		Save(inbound).Error
}

// FindByInboundNo finds an inbound header by its unique inbound number within a tenant.
func (r *inboundRepository) FindByInboundNo(ctx context.Context, tenantID uuid.UUID, inboundNo string) (*domain.InboundHeader, error) {
	var inbound domain.InboundHeader
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND inbound_no = ?", tenantID, inboundNo).
		First(&inbound).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // Not found is not an error for existence checks
	}
	return &inbound, err
}

// UpdateStatus atomically updates only the inbound_status column.
// Uses tenant and warehouse isolation to prevent cross-tenant mutations.
func (r *inboundRepository) UpdateStatus(ctx context.Context, tenantID, warehouseID, inboundID uuid.UUID, newStatus domain.InboundStatus) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.InboundHeader{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, inboundID).
		Update("inbound_status", newStatus)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("inbound header")
	}
	return nil
}

// CountByTenantAndDate counts inbound headers created on a specific date for a tenant.
// Used for sequential inbound number generation (IBD-YYYYMMDD-XXXXX).
func (r *inboundRepository) CountByTenantAndDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db(ctx).WithContext(ctx).
		Model(&domain.InboundHeader{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, startOfDay, endOfDay).
		Count(&count).Error

	return count, err
}

// DeleteDetails removes all detail lines for a given inbound header.
// Used during inbound updates to replace detail lines.
func (r *inboundRepository) DeleteDetails(ctx context.Context, inboundHeaderID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Where("inbound_header_id = ?", inboundHeaderID).
		Delete(&domain.InboundDetail{}).Error
}

// UpdateDetailReceivedQty atomically increments the received_qty for a specific inbound detail line.
func (r *inboundRepository) UpdateDetailReceivedQty(ctx context.Context, tenantID, detailID uuid.UUID, addedQty float64) error {
	result := r.db(ctx).WithContext(ctx).
		Model(&domain.InboundDetail{}).
		Where("tenant_id = ? AND id = ?", tenantID, detailID).
		UpdateColumn("received_qty", gorm.Expr("received_qty + ?", addedQty))

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("inbound detail")
	}
	return nil
}

func (r *inboundRepository) UpdateDetail(ctx context.Context, detail *domain.InboundDetail) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", detail.TenantID, detail.ID).
		Save(detail).Error
}
