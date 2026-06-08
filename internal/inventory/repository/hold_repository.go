package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

type HoldRepository interface {
	Save(ctx context.Context, hold *domain.InventoryHold) error
	Update(ctx context.Context, hold *domain.InventoryHold) error
	FindByID(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryHold, error)
	FindByIDForUpdate(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryHold, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.InventoryHold, error)
}

type holdRepository struct{ defaultDB *gorm.DB }

func NewHoldRepository(db *gorm.DB) HoldRepository {
	return &holdRepository{defaultDB: db}
}

func (r *holdRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *holdRepository) Save(ctx context.Context, hold *domain.InventoryHold) error {
	return r.db(ctx).WithContext(ctx).Create(hold).Error
}

func (r *holdRepository) Update(ctx context.Context, hold *domain.InventoryHold) error {
	return r.db(ctx).WithContext(ctx).Save(hold).Error
}

func (r *holdRepository) FindByID(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryHold, error) {
	var hold domain.InventoryHold
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, id).
		First(&hold).Error
	return &hold, err
}

func (r *holdRepository) FindByIDForUpdate(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryHold, error) {
	var hold domain.InventoryHold
	err := r.db(ctx).WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, id).
		First(&hold).Error
	return &hold, err
}

func (r *holdRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.InventoryHold, error) {
	var rows []domain.InventoryHold
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("created_at DESC").
		Find(&rows).Error
	return rows, err
}
