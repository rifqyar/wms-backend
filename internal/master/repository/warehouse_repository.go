package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

type WarehouseRepository interface {
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*domain.Warehouse, error)
}

type warehouseRepository struct {
	db *gorm.DB
}

func NewWarehouseRepository(db *gorm.DB) WarehouseRepository {
	return &warehouseRepository{db: db}
}

func (r *warehouseRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*domain.Warehouse, error) {
	var warehouses []*domain.Warehouse
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Find(&warehouses).Error
	if err != nil {
		return nil, err
	}
	return warehouses, nil
}
