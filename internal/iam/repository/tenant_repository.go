package repository

import (
	"context"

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
