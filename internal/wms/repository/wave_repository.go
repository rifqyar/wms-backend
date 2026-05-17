package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type WaveRepository interface {
	Save(ctx context.Context, wave *domain.Wave) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Wave, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.WaveStatus) ([]*domain.Wave, int64, error)
	Update(ctx context.Context, wave *domain.Wave) error
	SaveWaveOrders(ctx context.Context, orders []domain.WaveOrder) error
}

type waveRepository struct {
	defaultDB *gorm.DB
}

func NewWaveRepository(db *gorm.DB) WaveRepository {
	return &waveRepository{defaultDB: db}
}

func (r *waveRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *waveRepository) Save(ctx context.Context, wave *domain.Wave) error {
	return r.db(ctx).WithContext(ctx).Create(wave).Error
}

func (r *waveRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Wave, error) {
	var wave domain.Wave
	err := r.db(ctx).WithContext(ctx).
		Preload("Orders").
		Where("id = ?", id).
		First(&wave).Error
	if err != nil {
		return nil, err
	}
	return &wave, nil
}

func (r *waveRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.WaveStatus) ([]*domain.Wave, int64, error) {
	var (
		rows  []*domain.Wave
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("wave_status = ?", *status)
	}
	q.Model(&domain.Wave{}).Count(&total)
	err := q.Preload("Orders").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *waveRepository) Update(ctx context.Context, wave *domain.Wave) error {
	return r.db(ctx).WithContext(ctx).Save(wave).Error
}

func (r *waveRepository) SaveWaveOrders(ctx context.Context, orders []domain.WaveOrder) error {
	return r.db(ctx).WithContext(ctx).CreateInBatches(orders, 100).Error
}