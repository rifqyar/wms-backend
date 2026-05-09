package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/platform/warehouse/domain"
)

type warehouseRepository struct {
	defaultDB *gorm.DB
}

// NewWarehouseRepository membuat instance repository warehouse.
func NewWarehouseRepository(db *gorm.DB) domain.Repository {
	return &warehouseRepository{defaultDB: db}
}

func (r *warehouseRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *warehouseRepository) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Warehouse, error) {
	var wh domain.Warehouse
	// Selalu enforce tenant_id untuk keamanan SaaS (Row Level Isolation di level query)
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&wh).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wh, nil
}

func (r *warehouseRepository) FindByTenant(ctx context.Context, tenantID uuid.UUID) ([]domain.Warehouse, error) {
	var warehouses []domain.Warehouse
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Find(&warehouses).Error

	if err != nil {
		return nil, err
	}
	return warehouses, nil
}
