package usecase

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/iam/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// AdminRoleUseCase handles role & permission listing for tenant admins.
type AdminRoleUseCase struct {
	roleRepo repository.RoleRepository
	log      *zap.Logger
}

func NewAdminRoleUseCase(roleRepo repository.RoleRepository, log *zap.Logger) *AdminRoleUseCase {
	return &AdminRoleUseCase{roleRepo: roleRepo, log: log}
}

type RoleDetailDTO struct {
	ID           uuid.UUID       `json:"id"`
	RoleCode     string          `json:"role_code"`
	RoleName     string          `json:"role_name"`
	IsSystemRole bool            `json:"is_system_role"`
	Permissions  []PermissionDTO `json:"permissions"`
}

type PermissionDTO struct {
	ID             uuid.UUID `json:"id"`
	PermissionCode string    `json:"permission_code"`
	PermissionName string    `json:"permission_name"`
	ModuleName     string    `json:"module_name"`
}

func (uc *AdminRoleUseCase) ListRoles(ctx context.Context, tenantID uuid.UUID) ([]RoleDetailDTO, error) {
	var roles []domain.Role
	var err error

	if tenantID == uuid.Nil {
		roles, err = uc.roleRepo.FindAll(ctx)
	} else {
		roles, err = uc.roleRepo.FindAllByTenant(ctx, tenantID)
	}
	if err != nil {
		uc.log.Error("admin: failed to list roles", zap.Error(err))
		return nil, apperr.ErrInternal("failed to list roles").WithCause(err)
	}

	dtos := make([]RoleDetailDTO, 0, len(roles))
	for _, r := range roles {
		perms := make([]PermissionDTO, 0, len(r.Permissions))
		for _, p := range r.Permissions {
			perms = append(perms, PermissionDTO{
				ID:             p.ID,
				PermissionCode: p.PermissionCode,
				PermissionName: p.PermissionName,
				ModuleName:     p.ModuleName,
			})
		}
		dtos = append(dtos, RoleDetailDTO{
			ID:           r.ID,
			RoleCode:     r.RoleCode,
			RoleName:     r.RoleName,
			IsSystemRole: r.IsSystemRole,
			Permissions:  perms,
		})
	}
	return dtos, nil
}

func (uc *AdminRoleUseCase) ListPermissions(ctx context.Context) ([]PermissionDTO, error) {
	permissions, err := uc.roleRepo.FindAllPermissions(ctx)
	if err != nil {
		uc.log.Error("admin: failed to list permissions", zap.Error(err))
		return nil, apperr.ErrInternal("failed to list permissions").WithCause(err)
	}

	dtos := make([]PermissionDTO, 0, len(permissions))
	for _, p := range permissions {
		dtos = append(dtos, PermissionDTO{
			ID:             p.ID,
			PermissionCode: p.PermissionCode,
			PermissionName: p.PermissionName,
			ModuleName:     p.ModuleName,
		})
	}
	return dtos, nil
}
