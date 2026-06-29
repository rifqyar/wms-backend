package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

type tenantRepository struct {
	defaultDB *gorm.DB
}

func NewTenantRepository(db *gorm.DB) TenantRepository {
	return &tenantRepository{defaultDB: db}
}

func (r *tenantRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *tenantRepository) FindAll(ctx context.Context) ([]*shared_domain.Tenant, error) {
	var tenants []*shared_domain.Tenant
	err := r.db(ctx).WithContext(ctx).
		Where("is_active = ?", true).
		Find(&tenants).Error
	if err != nil {
		return nil, err
	}
	return tenants, nil
}

func (r *tenantRepository) FindByID(ctx context.Context, tenantID uuid.UUID) (*shared_domain.Tenant, error) {
	var tenant shared_domain.Tenant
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

func (r *tenantRepository) Save(ctx context.Context, tenant *shared_domain.Tenant) error {
	return r.db(ctx).WithContext(ctx).Create(tenant).Error
}

func (r *tenantRepository) Update(ctx context.Context, tenant *shared_domain.Tenant) error {
	return r.db(ctx).WithContext(ctx).
		Where("id = ?", tenant.ID).
		Save(tenant).Error
}
