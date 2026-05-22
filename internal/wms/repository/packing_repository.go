package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type PackingRepository interface {
	Save(ctx context.Context, packing *domain.Packing) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Packing, error)
	FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.Packing, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.PackingStatus) ([]*domain.Packing, int64, error)
	Update(ctx context.Context, packing *domain.Packing) error
}

type packingRepository struct {
	defaultDB *gorm.DB
}

func NewPackingRepository(db *gorm.DB) PackingRepository {
	return &packingRepository{defaultDB: db}
}

func (r *packingRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *packingRepository) Save(ctx context.Context, packing *domain.Packing) error {
	return r.db(ctx).WithContext(ctx).Create(packing).Error
}

func (r *packingRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Packing, error) {
	var packing domain.Packing
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("id = ?", id).
		First(&packing).Error
	if err != nil {
		return nil, err
	}
	return &packing, nil
}

func (r *packingRepository) FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.Packing, error) {
	var rows []*domain.Packing
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND outbound_header_id = ?", tenantID, outboundHeaderID).
		Find(&rows).Error
	return rows, err
}

func (r *packingRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.PackingStatus) ([]*domain.Packing, int64, error) {
	var (
		rows  []*domain.Packing
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("packing_status = ?", *status)
	}
	q.Model(&domain.Packing{}).Count(&total)
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *packingRepository) Update(ctx context.Context, packing *domain.Packing) error {
	return r.db(ctx).WithContext(ctx).
		Session(&gorm.Session{FullSaveAssociations: true}).
		Save(packing).Error
}
