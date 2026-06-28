package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type organizationTenantRepository struct {
	defaultDB *gorm.DB
}

func NewOrganizationTenantRepository(db *gorm.DB) OrganizationTenantRepository {
	return &organizationTenantRepository{defaultDB: db}
}

func (r *organizationTenantRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *organizationTenantRepository) FindAll(ctx context.Context) ([]*domain.OrganizationTenant, error) {
	var tenants []*domain.OrganizationTenant
	err := r.db(ctx).WithContext(ctx).
		Order("created_at DESC").
		Find(&tenants).Error
	if err != nil {
		return nil, err
	}
	return tenants, nil
}

func (r *organizationTenantRepository) FindByID(ctx context.Context, tenantID uuid.UUID) (*domain.OrganizationTenant, error) {
	var tenant domain.OrganizationTenant
	err := r.db(ctx).WithContext(ctx).
		Where("id = ?", tenantID).
		First(&tenant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tenant, nil
}

func (r *organizationTenantRepository) FindByCode(ctx context.Context, tenantCode string) (*domain.OrganizationTenant, error) {
	var tenant domain.OrganizationTenant
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		First(&tenant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tenant, nil
}

func (r *organizationTenantRepository) Save(ctx context.Context, tenant *domain.OrganizationTenant) error {
	return r.db(ctx).WithContext(ctx).Create(tenant).Error
}

func (r *organizationTenantRepository) Update(ctx context.Context, tenant *domain.OrganizationTenant) error {
	return r.db(ctx).WithContext(ctx).
		Where("id = ?", tenant.ID).
		Save(tenant).Error
}
