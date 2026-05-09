// Package repository contains WMS persistence implementations.
package repository

import (
	"context"
	"errors"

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
