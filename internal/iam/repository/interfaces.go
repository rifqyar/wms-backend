// Package repository defines the IAM repository interfaces.
package repository

import (
	"context"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
)

// UserRepository defines the persistence contract for User aggregates.
type UserRepository interface {
	FindByEmail(ctx context.Context, tenantID, email string) (*domain.User, error)
	FindByID(ctx context.Context, tenantID, userID string) (*domain.User, error)
	Save(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
}

// SessionRepository defines the persistence contract for Session entities.
type SessionRepository interface {
	Save(ctx context.Context, session *domain.UserSession) error
	FindByTokenHash(ctx context.Context, hash string) (*domain.UserSession, error)
	Revoke(ctx context.Context, sessionID string) error
	RevokeAllByUser(ctx context.Context, tenantID, userID string) error
}

// RoleRepository defines the persistence contract for Roles and Permissions.
type RoleRepository interface {
	FindByCode(ctx context.Context, tenantID, roleCode string) (*domain.Role, error)
	FindAllByTenant(ctx context.Context, tenantID string) ([]domain.Role, error)
}
