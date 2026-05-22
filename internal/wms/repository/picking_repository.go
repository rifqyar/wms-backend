package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type PickingRepository interface {
	Save(ctx context.Context, picking *domain.Picking) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Picking, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.PickingStatus) ([]*domain.Picking, int64, error)
	FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.Picking, error)
	FindByWaveID(ctx context.Context, tenantID, warehouseID, waveID uuid.UUID) ([]*domain.Picking, error)
	Update(ctx context.Context, picking *domain.Picking) error
}

type pickingRepository struct {
	defaultDB *gorm.DB
}

func NewPickingRepository(db *gorm.DB) PickingRepository {
	return &pickingRepository{defaultDB: db}
}

func (r *pickingRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *pickingRepository) Save(ctx context.Context, picking *domain.Picking) error {
	return r.db(ctx).WithContext(ctx).Create(picking).Error
}

func (r *pickingRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Picking, error) {
	var picking domain.Picking
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("id = ?", id).
		First(&picking).Error
	if err != nil {
		return nil, err
	}
	return &picking, nil
}

func (r *pickingRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.PickingStatus) ([]*domain.Picking, int64, error) {
	var (
		rows  []*domain.Picking
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("picking_status = ?", *status)
	}
	q.Model(&domain.Picking{}).Count(&total)
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *pickingRepository) FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.Picking, error) {
	var rows []*domain.Picking
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND outbound_header_id = ?", tenantID, outboundHeaderID).
		Find(&rows).Error
	return rows, err
}

func (r *pickingRepository) FindByWaveID(ctx context.Context, tenantID, warehouseID, waveID uuid.UUID) ([]*domain.Picking, error) {
	var rows []*domain.Picking
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND wave_id = ?", tenantID, warehouseID, waveID).
		Find(&rows).Error
	return rows, err
}

func (r *pickingRepository) Update(ctx context.Context, picking *domain.Picking) error {
	return r.db(ctx).WithContext(ctx).
		Session(&gorm.Session{FullSaveAssociations: true}).
		Save(picking).Error
}
