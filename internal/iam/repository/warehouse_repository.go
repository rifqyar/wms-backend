package repository

import (
	"context"
	"errors"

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

func (r *warehouseRepository) FindAll(ctx context.Context) ([]*shared_domain.Warehouse, error) {
	var warehouses []*shared_domain.Warehouse
	err := r.db(ctx).WithContext(ctx).
		Find(&warehouses).Error
	if err != nil {
		return nil, err
	}
	return warehouses, nil
}

func (r *warehouseRepository) FindByID(ctx context.Context, warehouseID uuid.UUID) (*shared_domain.Warehouse, error) {
	var warehouse shared_domain.Warehouse
	err := r.db(ctx).WithContext(ctx).
		Where("id = ?", warehouseID).
		First(&warehouse).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &warehouse, nil
}

func (r *warehouseRepository) Save(ctx context.Context, warehouse *shared_domain.Warehouse) error {
	return r.db(ctx).WithContext(ctx).Create(warehouse).Error
}

func (r *warehouseRepository) Update(ctx context.Context, warehouse *shared_domain.Warehouse) error {
	return r.db(ctx).WithContext(ctx).
		Where("id = ?", warehouse.ID).
		Save(warehouse).Error
}
