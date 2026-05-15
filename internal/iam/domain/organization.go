package domain

import (
	"time"

	"github.com/google/uuid"
)

// OrganizationTenant represents a tenant in the IAM context.
// Table: organization.tenants
type OrganizationTenant struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantCode       string    `gorm:"type:varchar(50);not null;uniqueIndex"`
	TenantName       string    `gorm:"type:varchar(255);not null"`
	TenantStatus     int16     `gorm:"type:smallint;default:1"`
	SubscriptionPlan string    `gorm:"type:varchar(50)"`
	CreatedAt        time.Time `gorm:"type:timestamptz;default:now()"`
}

func (OrganizationTenant) TableName() string { return "organization.tenants" }

// TenantUser is the junction for multi-tenant user membership.
// Table: organization.tenant_users
type TenantUser struct {
	TenantID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	JoinedAt time.Time `gorm:"type:timestamptz;default:now()"`
}

func (TenantUser) TableName() string { return "organization.tenant_users" }

// Department represents an organizational unit within a tenant.
// Table: organization.departments
type Department struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null;index"`
	DepartmentName string    `gorm:"type:varchar(255);not null"`
}

func (Department) TableName() string { return "organization.departments" }

// Team represents a team within a department.
// Table: organization.teams
type Team struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null;index"`
	DepartmentID *uuid.UUID `gorm:"type:uuid;index"`
	TeamName     string     `gorm:"type:varchar(255);not null"`
}

func (Team) TableName() string { return "organization.teams" }

// WarehouseAccess controls which warehouses a user can access.
// Table: organization.warehouse_access
type WarehouseAccess struct {
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;uniqueIndex:ux_warehouse_access_user_tenant"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index:idx_warehouse_access_tenant;uniqueIndex:ux_warehouse_access_user_tenant"`
	WarehouseID uuid.UUID `gorm:"type:uuid;primaryKey"`
	AccessLevel int16     `gorm:"type:smallint;default:1"`
}

func (WarehouseAccess) TableName() string { return "organization.warehouse_access" }
