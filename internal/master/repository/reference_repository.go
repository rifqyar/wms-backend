package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/master/domain"
)

type ReferenceRepository interface {
	FindProductsByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Product, error)
	CreateProduct(ctx context.Context, product *domain.Product, categoryCode, categoryName string) (*domain.Product, error)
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

func (r *referenceRepository) CreateProduct(ctx context.Context, product *domain.Product, categoryCode, categoryName string) (*domain.Product, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if product.CategoryID == uuid.Nil {
			category := domain.ProductCategory{
				ID:           uuid.New(),
				TenantID:     product.TenantID,
				CategoryCode: categoryCode,
				CategoryName: categoryName,
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "category_code"}},
				DoUpdates: clause.AssignmentColumns([]string{"category_name"}),
			}).Create(&category).Error; err != nil {
				return fmt.Errorf("upsert product category: %w", err)
			}
			if err := tx.Where("tenant_id = ? AND category_code = ?", product.TenantID, categoryCode).
				First(&category).Error; err != nil {
				return fmt.Errorf("load product category: %w", err)
			}
			product.CategoryID = category.ID
		}

		product.ID = uuid.New()
		if product.ProductAttributes == nil {
			product.ProductAttributes = []byte("{}")
		}
		if err := tx.Create(product).Error; err != nil {
			return fmt.Errorf("create product: %w", err)
		}
		return nil
	})
	if err != nil {
		if isDuplicateKey(err) {
			return nil, fmt.Errorf("sku_code already exists for this tenant")
		}
		return nil, err
	}
	return product, nil
}

func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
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
