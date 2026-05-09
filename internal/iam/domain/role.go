package domain

import (
	"github.com/rifqyar/wms-backend/internal/shared"
)

// Role represents a named collection of permissions.
type Role struct {
	shared.BaseAggregate

	Name        string       `gorm:"type:varchar(100);not null"`
	Code        string       `gorm:"type:varchar(100);uniqueIndex:uix_tenant_role_code"`
	Description string       `gorm:"type:text"`
	IsSystem    bool         `gorm:"default:false"` // System roles cannot be deleted
	Permissions []Permission `gorm:"many2many:role_permissions;"`
}

// TableName sets the GORM table name mengarah ke schema auth.
func (Role) TableName() string { return "auth.roles" }
