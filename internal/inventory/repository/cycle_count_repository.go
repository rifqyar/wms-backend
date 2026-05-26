package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

type CycleCountRepository interface {
	Save(ctx context.Context, count *domain.CycleCount) error
	Update(ctx context.Context, count *domain.CycleCount) error
	FindByID(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.CycleCount, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.CycleCount, error)
}

type cycleCountRepository struct{ defaultDB *gorm.DB }

func NewCycleCountRepository(db *gorm.DB) CycleCountRepository {
	return &cycleCountRepository{defaultDB: db}
}

func (r *cycleCountRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *cycleCountRepository) Save(ctx context.Context, count *domain.CycleCount) error {
	return r.db(ctx).WithContext(ctx).Create(count).Error
}

func (r *cycleCountRepository) Update(ctx context.Context, count *domain.CycleCount) error {
	return r.db(ctx).WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(count).Error
}

func (r *cycleCountRepository) FindByID(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.CycleCount, error) {
	var count domain.CycleCount
	err := r.db(ctx).WithContext(ctx).Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, id).
		First(&count).Error
	return &count, err
}

func (r *cycleCountRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.CycleCount, error) {
	var rows []domain.CycleCount
	err := r.db(ctx).WithContext(ctx).Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("created_at DESC").Find(&rows).Error
	return rows, err
}
