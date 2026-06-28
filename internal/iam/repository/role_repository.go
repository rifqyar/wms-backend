package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type roleRepository struct {
	defaultDB *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{defaultDB: db}
}

func (r *roleRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *roleRepository) FindByCode(ctx context.Context, tenantID uuid.UUID, roleCode string) (*domain.Role, error) {
	var role domain.Role
	err := r.db(ctx).WithContext(ctx).
		Preload("Permissions").
		Where("tenant_id = ? AND role_code = ?", tenantID, roleCode).
		First(&role).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) FindAllByTenant(ctx context.Context, tenantID uuid.UUID) ([]domain.Role, error) {
	var roles []domain.Role
	err := r.db(ctx).WithContext(ctx).
		Preload("Permissions").
		Where("tenant_id = ?", tenantID).
		Find(&roles).Error

	return roles, err
}

func (r *roleRepository) FindAll(ctx context.Context) ([]domain.Role, error) {
	var roles []domain.Role
	err := r.db(ctx).WithContext(ctx).
		Preload("Permissions").
		Find(&roles).Error
	return roles, err
}

func (r *roleRepository) FindAllPermissions(ctx context.Context) ([]domain.Permission, error) {
	var permissions []domain.Permission
	err := r.db(ctx).WithContext(ctx).
		Order("module_name ASC, permission_code ASC").
		Find(&permissions).Error
	return permissions, err
}
