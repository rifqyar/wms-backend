package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/iam/repository"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// AdminTenantUseCase handles superadmin tenant management.
type AdminTenantUseCase struct {
	orgTenantRepo repository.OrganizationTenantRepository
	coreTenantRepo repository.TenantRepository
	log           *zap.Logger
}

func NewAdminTenantUseCase(
	orgTenantRepo repository.OrganizationTenantRepository,
	coreTenantRepo repository.TenantRepository,
	log *zap.Logger,
) *AdminTenantUseCase {
	return &AdminTenantUseCase{
		orgTenantRepo:  orgTenantRepo,
		coreTenantRepo: coreTenantRepo,
		log:            log,
	}
}

type AdminTenantDTO struct {
	ID               uuid.UUID  `json:"id"`
	TenantCode       string     `json:"tenant_code"`
	TenantName       string     `json:"tenant_name"`
	TenantStatus     int16      `json:"tenant_status"`
	SubscriptionPlan string     `json:"subscription_plan"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
}

type CreateTenantInput struct {
	TenantCode       string `json:"tenant_code"`
	TenantName       string `json:"tenant_name"`
	SubscriptionPlan string `json:"subscription_plan"`
}

type UpdateTenantInput struct {
	TenantName       *string `json:"tenant_name,omitempty"`
	TenantStatus     *int16  `json:"tenant_status,omitempty"`
	SubscriptionPlan *string `json:"subscription_plan,omitempty"`
	IsActive         *bool   `json:"is_active,omitempty"`
}

func (uc *AdminTenantUseCase) ListTenants(ctx context.Context) ([]AdminTenantDTO, error) {
	tenants, err := uc.orgTenantRepo.FindAll(ctx)
	if err != nil {
		uc.log.Error("admin: failed to list tenants", zap.Error(err))
		return nil, apperr.ErrInternal("failed to list tenants").WithCause(err)
	}

	dtos := make([]AdminTenantDTO, 0, len(tenants))
	for _, t := range tenants {
		dtos = append(dtos, toAdminTenantDTO(t))
	}
	return dtos, nil
}

func (uc *AdminTenantUseCase) GetTenant(ctx context.Context, tenantID uuid.UUID) (*AdminTenantDTO, error) {
	t, err := uc.orgTenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch tenant").WithCause(err)
	}
	if t == nil {
		return nil, apperr.ErrNotFound("tenant")
	}
	dto := toAdminTenantDTO(t)
	return &dto, nil
}

func (uc *AdminTenantUseCase) CreateTenant(ctx context.Context, input CreateTenantInput) (*AdminTenantDTO, error) {
	if input.TenantCode == "" || input.TenantName == "" {
		return nil, apperr.ErrBadRequest("tenant_code and tenant_name are required")
	}

	existing, err := uc.orgTenantRepo.FindByCode(ctx, input.TenantCode)
	if err != nil {
		return nil, apperr.ErrInternal("failed to check tenant existence").WithCause(err)
	}
	if existing != nil {
		return nil, apperr.ErrConflict("tenant with this code already exists")
	}

	orgTenant := &domain.OrganizationTenant{
		TenantCode:       input.TenantCode,
		TenantName:       input.TenantName,
		TenantStatus:     1,
		SubscriptionPlan: input.SubscriptionPlan,
	}
	if err := uc.orgTenantRepo.Save(ctx, orgTenant); err != nil {
		uc.log.Error("admin: failed to create org tenant", zap.Error(err))
		return nil, apperr.ErrInternal("failed to create tenant").WithCause(err)
	}

	coreTenant := &shared_domain.Tenant{
		TenantCode: input.TenantCode,
		TenantName: input.TenantName,
		TenantType: 1,
		IsActive:   true,
	}
	if err := uc.coreTenantRepo.Save(ctx, coreTenant); err != nil {
		uc.log.Error("admin: failed to create core tenant", zap.Error(err), zap.String("code", input.TenantCode))
	}

	dto := toAdminTenantDTO(orgTenant)
	return &dto, nil
}

func (uc *AdminTenantUseCase) UpdateTenant(ctx context.Context, tenantID uuid.UUID, input UpdateTenantInput) (*AdminTenantDTO, error) {
	t, err := uc.orgTenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch tenant").WithCause(err)
	}
	if t == nil {
		return nil, apperr.ErrNotFound("tenant")
	}

	if input.TenantName != nil {
		t.TenantName = *input.TenantName
	}
	if input.TenantStatus != nil {
		t.TenantStatus = *input.TenantStatus
	}
	if input.SubscriptionPlan != nil {
		t.SubscriptionPlan = *input.SubscriptionPlan
	}

	if err := uc.orgTenantRepo.Update(ctx, t); err != nil {
		uc.log.Error("admin: failed to update org tenant", zap.Error(err))
		return nil, apperr.ErrInternal("failed to update tenant").WithCause(err)
	}

	if input.TenantName != nil || input.IsActive != nil {
		coreTenant, err := uc.coreTenantRepo.FindByID(ctx, tenantID)
		if err == nil && coreTenant != nil {
			if input.TenantName != nil {
				coreTenant.TenantName = *input.TenantName
			}
			if input.IsActive != nil {
				coreTenant.IsActive = *input.IsActive
			}
			_ = uc.coreTenantRepo.Update(ctx, coreTenant)
		}
	}

	dto := toAdminTenantDTO(t)
	return &dto, nil
}

func (uc *AdminTenantUseCase) UpdateSubscription(ctx context.Context, tenantID uuid.UUID, plan string) (*AdminTenantDTO, error) {
	t, err := uc.orgTenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch tenant").WithCause(err)
	}
	if t == nil {
		return nil, apperr.ErrNotFound("tenant")
	}

	t.SubscriptionPlan = plan
	if err := uc.orgTenantRepo.Update(ctx, t); err != nil {
		return nil, apperr.ErrInternal("failed to update subscription").WithCause(err)
	}

	dto := toAdminTenantDTO(t)
	return &dto, nil
}

func toAdminTenantDTO(t *domain.OrganizationTenant) AdminTenantDTO {
	return AdminTenantDTO{
		ID:               t.ID,
		TenantCode:       t.TenantCode,
		TenantName:       t.TenantName,
		TenantStatus:     t.TenantStatus,
		SubscriptionPlan: t.SubscriptionPlan,
		IsActive:         t.TenantStatus == 1,
		CreatedAt:        t.CreatedAt,
	}
}
