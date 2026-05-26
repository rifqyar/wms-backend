package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type ReplenishmentRepository interface {
	Save(ctx context.Context, replenishment *domain.Replenishment) error
	Update(ctx context.Context, replenishment *domain.Replenishment) error
	FindByTaskID(ctx context.Context, tenantID, warehouseID, taskID uuid.UUID) (*domain.Replenishment, error)
	ListActivePolicies(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.ReplenishmentPolicy, error)
}

type replenishmentRepository struct {
	defaultDB *gorm.DB
}

func NewReplenishmentRepository(db *gorm.DB) ReplenishmentRepository {
	return &replenishmentRepository{defaultDB: db}
}

func (r *replenishmentRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *replenishmentRepository) Save(ctx context.Context, replenishment *domain.Replenishment) error {
	return r.db(ctx).WithContext(ctx).Create(replenishment).Error
}

func (r *replenishmentRepository) Update(ctx context.Context, replenishment *domain.Replenishment) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", replenishment.TenantID, replenishment.WarehouseID, replenishment.ID).
		Save(replenishment).Error
}

func (r *replenishmentRepository) FindByTaskID(ctx context.Context, tenantID, warehouseID, taskID uuid.UUID) (*domain.Replenishment, error) {
	var replenishment domain.Replenishment
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND task_id = ?", tenantID, warehouseID, taskID).
		First(&replenishment).Error
	return &replenishment, err
}

func (r *replenishmentRepository) ListActivePolicies(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.ReplenishmentPolicy, error) {
	var policies []domain.ReplenishmentPolicy
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = ?", tenantID, warehouseID, true).
		Order("base_priority DESC, created_at ASC").
		Find(&policies).Error
	return policies, err
}
