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
	ListByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]domain.User, error)
	Save(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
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
}

// TenantRepository defines the contract for fetching Tenants for superadmins.
type TenantRepository interface {
	FindAll(ctx context.Context) ([]*shared_domain.Tenant, error)
}

// WarehouseRepository defines the contract for fetching Warehouses for a tenant.
type WarehouseRepository interface {
	FindByTenant(ctx context.Context, tenantID uuid.UUID) ([]*shared_domain.Warehouse, error)
}

// WarehouseAccessRepository defines the contract for user warehouse assignments.
type WarehouseAccessRepository interface {
	FindWarehouseIDsByUserTenant(ctx context.Context, userID, tenantID uuid.UUID) ([]string, error)
}
