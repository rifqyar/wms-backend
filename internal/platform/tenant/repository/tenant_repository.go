package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/platform/tenant/domain"
)

type tenantRepository struct {
	defaultDB *gorm.DB
}

// NewTenantRepository membuat instance repository tenant.
// Parameter db yang di-inject adalah koneksi ke wms_core.
func NewTenantRepository(db *gorm.DB) domain.Repository {
	return &tenantRepository{defaultDB: db}
}

// db helper untuk ngambil koneksi DB dari Context (mendukung Unit of Work)
func (r *tenantRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *tenantRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error) {
	var tenant domain.Tenant
	err := r.db(ctx).WithContext(ctx).First(&tenant, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil kalau ga ketemu, error handling di-pass ke Usecase
		}
		return nil, err
	}
	return &tenant, nil
}

func (r *tenantRepository) FindByCode(ctx context.Context, code string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	err := r.db(ctx).WithContext(ctx).First(&tenant, "tenant_code = ?", code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tenant, nil
}
