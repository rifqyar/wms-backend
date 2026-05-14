package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/master/domain"
)

type ReferenceRepository interface {
	FindProductsByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Product, error)
	FindSuppliersByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Supplier, error)
	FindCustomersByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error)
}

type referenceRepository struct {
	db *gorm.DB
}

func NewReferenceRepository(db *gorm.DB) ReferenceRepository {
	return &referenceRepository{db: db}
}

func clampReferenceLimit(limit int) int {
	const defaultLimit = 500
	const maxLimit = 2000
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}

func (r *referenceRepository) FindProductsByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Product, error) {
	limit = clampReferenceLimit(limit)
	var products []*domain.Product
	q := r.db.WithContext(ctx).Model(&domain.Product{}).
		Where("tenant_id = ? AND is_active = ?", tenantID, true)
	if s := strings.TrimSpace(search); s != "" {
		pattern := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(sku_code) LIKE ? OR LOWER(sku_name) LIKE ?", pattern, pattern)
	}
	err := q.Order("sku_name ASC").Limit(limit).Find(&products).Error
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		q2 := r.db.WithContext(ctx).Table("ms_products").
			Where("tenant_id = ? AND is_active = ?", tenantID, true)
		if s := strings.TrimSpace(search); s != "" {
			pattern := "%" + strings.ToLower(s) + "%"
			q2 = q2.Where("LOWER(sku_code) LIKE ? OR LOWER(sku_name) LIKE ?", pattern, pattern)
		}
		err = q2.Order("sku_name ASC").Limit(limit).Find(&products).Error
	}
	return products, err
}

func (r *referenceRepository) FindSuppliersByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Supplier, error) {
	limit = clampReferenceLimit(limit)
	var suppliers []*domain.Supplier
	q := r.db.WithContext(ctx).Model(&domain.Supplier{}).
		Where("tenant_id = ? AND is_active = ?", tenantID, true)
	if s := strings.TrimSpace(search); s != "" {
		pattern := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(supplier_code) LIKE ? OR LOWER(supplier_name) LIKE ?", pattern, pattern)
	}
	err := q.Order("supplier_name ASC").Limit(limit).Find(&suppliers).Error
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		q2 := r.db.WithContext(ctx).Table("ms_suppliers").
			Where("tenant_id = ? AND is_active = ?", tenantID, true)
		if s := strings.TrimSpace(search); s != "" {
			pattern := "%" + strings.ToLower(s) + "%"
			q2 = q2.Where("LOWER(supplier_code) LIKE ? OR LOWER(supplier_name) LIKE ?", pattern, pattern)
		}
		err = q2.Order("supplier_name ASC").Limit(limit).Find(&suppliers).Error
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
