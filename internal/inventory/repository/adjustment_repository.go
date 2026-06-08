package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

type AdjustmentRepository interface {
	Save(ctx context.Context, adjustment *domain.InventoryAdjustment) error
	Update(ctx context.Context, adjustment *domain.InventoryAdjustment) error
	FindByID(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryAdjustment, error)
	FindByIDForUpdate(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryAdjustment, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.InventoryAdjustment, error)
}

type adjustmentRepository struct{ defaultDB *gorm.DB }

func NewAdjustmentRepository(db *gorm.DB) AdjustmentRepository {
	return &adjustmentRepository{defaultDB: db}
}

func (r *adjustmentRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *adjustmentRepository) Save(ctx context.Context, adjustment *domain.InventoryAdjustment) error {
	return r.db(ctx).WithContext(ctx).Create(adjustment).Error
}

func (r *adjustmentRepository) Update(ctx context.Context, adjustment *domain.InventoryAdjustment) error {
	return r.db(ctx).WithContext(ctx).Session(&gorm.Session{FullSaveAssociations: true}).Save(adjustment).Error
}

func (r *adjustmentRepository) FindByID(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryAdjustment, error) {
	var adjustment domain.InventoryAdjustment
	err := r.db(ctx).WithContext(ctx).Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, id).
		First(&adjustment).Error
	return &adjustment, err
}

func (r *adjustmentRepository) FindByIDForUpdate(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryAdjustment, error) {
	var adjustment domain.InventoryAdjustment
	err := r.db(ctx).WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, id).
		First(&adjustment).Error
	return &adjustment, err
}

func (r *adjustmentRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.InventoryAdjustment, error) {
	var rows []domain.InventoryAdjustment
	err := r.db(ctx).WithContext(ctx).Preload("Details").
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("created_at DESC").
		Find(&rows).Error
	return rows, err
}
