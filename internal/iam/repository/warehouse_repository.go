package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

type warehouseRepository struct {
	defaultDB *gorm.DB
}

func NewWarehouseRepository(db *gorm.DB) WarehouseRepository {
	return &warehouseRepository{defaultDB: db}
}

func (r *warehouseRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *warehouseRepository) FindByTenant(ctx context.Context, tenantID uuid.UUID) ([]*shared_domain.Warehouse, error) {
	var warehouses []*shared_domain.Warehouse
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Find(&warehouses).Error
	if err != nil {
		return nil, err
	}
	return warehouses, nil
}
