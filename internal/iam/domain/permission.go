package domain

import (
	"github.com/google/uuid"
)

// Permission is a fine-grained access right (module:action).
// Table: auth.permissions
type Permission struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PermissionCode string    `gorm:"type:varchar(150);not null;uniqueIndex"`
	PermissionName string    `gorm:"type:varchar(255)"`
	ModuleName     string    `gorm:"type:varchar(100)"`
}

func (Permission) TableName() string { return "auth.permissions" }

// UserRole is the junction table for user-role assignment.
// Table: auth.user_roles
type UserRole struct {
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoleID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	AssignedAt *string   `gorm:"type:timestamptz;default:now()"`
}

func (UserRole) TableName() string { return "auth.user_roles" }

// RolePermission is the junction table for role-permission assignment.
// Table: auth.role_permissions
type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	PermissionID uuid.UUID `gorm:"type:uuid;primaryKey"`
}

func (RolePermission) TableName() string { return "auth.role_permissions" }
