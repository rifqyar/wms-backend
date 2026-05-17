package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	masterDomain "github.com/rifqyar/wms-backend/internal/master/domain"
	"github.com/rifqyar/wms-backend/internal/shared/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// MasterLookupRepository resolves business codes used by OMS APIs.
type MasterLookupRepository interface {
	FindCustomerByCode(ctx context.Context, tenantID uuid.UUID, code string) (*masterDomain.Customer, error)
	FindCustomerByID(ctx context.Context, tenantID, customerID uuid.UUID) (*masterDomain.Customer, error)
	FindCustomerByInternalTenant(ctx context.Context, tenantID, internalTenantID uuid.UUID) (*masterDomain.Customer, error)
	FindSupplierByID(ctx context.Context, tenantID, supplierID uuid.UUID) (*masterDomain.Supplier, error)
	FindProductBySKU(ctx context.Context, tenantID uuid.UUID, skuCode string) (*masterDomain.Product, error)
	FindProductByID(ctx context.Context, tenantID, productID uuid.UUID) (*masterDomain.Product, error)
	FindWarehouseByCode(ctx context.Context, tenantID uuid.UUID, code string) (*domain.Warehouse, error)
	FindWarehouseByID(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.Warehouse, error)
}

type masterLookupRepository struct {
	db *gorm.DB
}

func NewMasterLookupRepository(db *gorm.DB) MasterLookupRepository {
	return &masterLookupRepository{db: db}
}

func (r *masterLookupRepository) FindCustomerByCode(ctx context.Context, tenantID uuid.UUID, code string) (*masterDomain.Customer, error) {
	var customer masterDomain.Customer
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND customer_code = ? AND is_active = ?", tenantID, strings.TrimSpace(code), true).
		First(&customer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("customer code")
	}
	return &customer, err
}

func (r *masterLookupRepository) FindCustomerByID(ctx context.Context, tenantID, customerID uuid.UUID) (*masterDomain.Customer, error) {
	var customer masterDomain.Customer
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_active = ?", tenantID, customerID, true).
		First(&customer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("customer")
	}
	return &customer, err
}

func (r *masterLookupRepository) FindCustomerByInternalTenant(ctx context.Context, tenantID, internalTenantID uuid.UUID) (*masterDomain.Customer, error) {
	var customer masterDomain.Customer
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND internal_tenant_id = ? AND is_active = ?", tenantID, internalTenantID, true).
		First(&customer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("internal customer mapping")
	}
	return &customer, err
}

func (r *masterLookupRepository) FindSupplierByID(ctx context.Context, tenantID, supplierID uuid.UUID) (*masterDomain.Supplier, error) {
	var supplier masterDomain.Supplier
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_active = ?", tenantID, supplierID, true).
		First(&supplier).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("supplier")
	}
	return &supplier, err
}

func (r *masterLookupRepository) FindProductBySKU(ctx context.Context, tenantID uuid.UUID, skuCode string) (*masterDomain.Product, error) {
	var product masterDomain.Product
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND sku_code = ? AND is_active = ?", tenantID, strings.TrimSpace(skuCode), true).
		First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("product sku")
	}
	return &product, err
}

func (r *masterLookupRepository) FindProductByID(ctx context.Context, tenantID, productID uuid.UUID) (*masterDomain.Product, error) {
	var product masterDomain.Product
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_active = ?", tenantID, productID, true).
		First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("product")
	}
	return &product, err
}

func (r *masterLookupRepository) FindWarehouseByCode(ctx context.Context, tenantID uuid.UUID, code string) (*domain.Warehouse, error) {
	var warehouse domain.Warehouse
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_code = ? AND is_active = ?", tenantID, strings.TrimSpace(code), true).
		First(&warehouse).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("warehouse code")
	}
	return &warehouse, err
}

func (r *masterLookupRepository) FindWarehouseByID(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.Warehouse, error) {
	var warehouse domain.Warehouse
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_active = ?", tenantID, warehouseID, true).
		First(&warehouse).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("warehouse")
	}
	return &warehouse, err
}
