package domain

import (
	"github.com/google/uuid"
)

// Role represents a named collection of permissions scoped to a tenant.
// Table: auth.roles
type Role struct {
	ID           uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID    `gorm:"type:uuid;not null;index"`
	RoleCode     string       `gorm:"type:varchar(100);not null"`
	RoleName     string       `gorm:"type:varchar(255);not null"`
	IsSystemRole bool         `gorm:"default:false"`
	Permissions  []Permission `gorm:"many2many:auth.role_permissions;joinForeignKey:RoleID;joinReferences:PermissionID"`
}

func (Role) TableName() string { return "auth.roles" }
