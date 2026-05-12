package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/master/domain"
)

type ReferenceRepository interface {
	FindProductsByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Product, error)
	FindSuppliersByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Supplier, error)
	FindCustomersByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error)
}

type referenceRepository struct {
	db *gorm.DB
}

func NewReferenceRepository(db *gorm.DB) ReferenceRepository {
	return &referenceRepository{db: db}
}

func (r *referenceRepository) FindProductsByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Product, error) {
	var products []*domain.Product
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Order("sku_name ASC").
		Find(&products).Error
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		err = r.db.WithContext(ctx).
			Table("ms_products").
			Where("tenant_id = ? AND is_active = ?", tenantID, true).
			Order("sku_name ASC").
			Find(&products).Error
	}
	return products, err
}

func (r *referenceRepository) FindSuppliersByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Supplier, error) {
	var suppliers []*domain.Supplier
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Order("supplier_name ASC").
		Find(&suppliers).Error
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		err = r.db.WithContext(ctx).
			Table("ms_suppliers").
			Where("tenant_id = ? AND is_active = ?", tenantID, true).
			Order("supplier_name ASC").
			Find(&suppliers).Error
	}
	return suppliers, err
}

func (r *referenceRepository) FindCustomersByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error) {
	var customers []*domain.Customer
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Order("customer_name ASC").
		Find(&customers).Error
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		err = r.db.WithContext(ctx).
			Table("ms_customers").
			Where("tenant_id = ? AND is_active = ?", tenantID, true).
			Order("customer_name ASC").
			Find(&customers).Error
	}
	return customers, err
}
