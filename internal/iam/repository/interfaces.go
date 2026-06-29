// Package repository defines the IAM repository interfaces.
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/iam/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// UserRepository defines the persistence contract for User aggregates.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	FindByIDWithRoles(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]domain.User, error)
	ListByTenantWithRoles(ctx context.Context, tenantID uuid.UUID, search string, page, limit int) ([]domain.User, int64, error)
	ListAllWithRoles(ctx context.Context, search string, page, limit int) ([]domain.User, int64, error)
	Save(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	AssignRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error
	CountByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error)
}

// PortalAccountBindingRepository resolves external account ownership for
// customer/supplier portal users.
type PortalAccountBindingRepository interface {
	FindByUserTenant(ctx context.Context, userID, tenantID uuid.UUID) (*domain.PortalAccountBinding, error)
}

// SessionRepository defines the persistence contract for Session entities.
type SessionRepository interface {
	Save(ctx context.Context, session *domain.UserSession) error
	FindByTokenHash(ctx context.Context, hash string) (*domain.UserSession, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.UserSession, error)
	Revoke(ctx context.Context, sessionID uuid.UUID) error
	RevokeAllByUser(ctx context.Context, userID uuid.UUID) error
}

// RoleRepository defines the persistence contract for Roles and Permissions.
type RoleRepository interface {
	FindByCode(ctx context.Context, tenantID uuid.UUID, roleCode string) (*domain.Role, error)
	FindAllByTenant(ctx context.Context, tenantID uuid.UUID) ([]domain.Role, error)
	FindAll(ctx context.Context) ([]domain.Role, error)
	FindAllPermissions(ctx context.Context) ([]domain.Permission, error)
}

// TenantRepository defines the contract for fetching Tenants for superadmins.
type TenantRepository interface {
	FindAll(ctx context.Context) ([]*shared_domain.Tenant, error)
	FindByID(ctx context.Context, tenantID uuid.UUID) (*shared_domain.Tenant, error)
	Save(ctx context.Context, tenant *shared_domain.Tenant) error
	Update(ctx context.Context, tenant *shared_domain.Tenant) error
}

// OrganizationTenantRepository manages the organization.tenants table (IAM DB)
// which holds subscription_plan and tenant_status — used by the superadmin console.
type OrganizationTenantRepository interface {
	FindAll(ctx context.Context) ([]*domain.OrganizationTenant, error)
	FindByID(ctx context.Context, tenantID uuid.UUID) (*domain.OrganizationTenant, error)
	FindByCode(ctx context.Context, tenantCode string) (*domain.OrganizationTenant, error)
	Save(ctx context.Context, tenant *domain.OrganizationTenant) error
	Update(ctx context.Context, tenant *domain.OrganizationTenant) error
}

// WarehouseRepository defines the contract for fetching Warehouses for a tenant.
type WarehouseRepository interface {
	FindByTenant(ctx context.Context, tenantID uuid.UUID) ([]*shared_domain.Warehouse, error)
	FindAll(ctx context.Context) ([]*shared_domain.Warehouse, error)
	FindByID(ctx context.Context, warehouseID uuid.UUID) (*shared_domain.Warehouse, error)
	Save(ctx context.Context, warehouse *shared_domain.Warehouse) error
	Update(ctx context.Context, warehouse *shared_domain.Warehouse) error
}

// WarehouseAccessRepository defines the contract for user warehouse assignments.
type WarehouseAccessRepository interface {
	FindWarehouseIDsByUserTenant(ctx context.Context, userID, tenantID uuid.UUID) ([]string, error)
	ReplaceUserAccess(ctx context.Context, userID, tenantID uuid.UUID, warehouseIDs []uuid.UUID) error
	FindUsersByWarehouse(ctx context.Context, warehouseID, tenantID uuid.UUID) ([]domain.User, error)
	FindUsersByWarehouseAll(ctx context.Context, warehouseID uuid.UUID) ([]domain.User, error)
}
