package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/repository"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type TenantUseCase interface {
	ListTenants(ctx context.Context, isSuperAdmin bool) ([]*shared_domain.Tenant, error)
}

type tenantUseCase struct {
	tenantRepo repository.TenantRepository
	log        *zap.Logger
}

func NewTenantUseCase(tenantRepo repository.TenantRepository, log *zap.Logger) TenantUseCase {
	return &tenantUseCase{
		tenantRepo: tenantRepo,
		log:        log,
	}
}

func (uc *tenantUseCase) ListTenants(ctx context.Context, isSuperAdmin bool) ([]*shared_domain.Tenant, error) {
	if !isSuperAdmin {
		return nil, apperr.ErrForbidden("unauthorized: only superadmins can list all tenants")
	}

	tenants, err := uc.tenantRepo.FindAll(ctx)
	if err != nil {
		uc.log.Error("failed to list tenants", zap.Error(err))
		return nil, err
	}

	return tenants, nil
}
