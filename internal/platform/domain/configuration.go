package domain

import (
	"time"

	"github.com/google/uuid"
)

// TenantSetting stores per-tenant configuration.
// Table: configuration.tenant_settings
type TenantSetting struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null"`
	SettingKey   string    `gorm:"type:varchar(100);not null"`
	SettingValue []byte    `gorm:"type:jsonb;not null"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (TenantSetting) TableName() string { return "configuration.tenant_settings" }

// FeatureFlag controls feature availability per tenant.
// Table: configuration.feature_flags
type FeatureFlag struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	FeatureCode string    `gorm:"type:varchar(100);not null"`
	IsEnabled   bool      `gorm:"default:false"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (FeatureFlag) TableName() string { return "configuration.feature_flags" }

// ModuleSetting stores per-module configuration for a tenant.
// Table: configuration.module_settings
type ModuleSetting struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null"`
	ModuleName string    `gorm:"type:varchar(100);not null"`
	Settings   []byte    `gorm:"type:jsonb;not null"`
	UpdatedAt  time.Time `gorm:"type:timestamptz;default:now()"`
}

func (ModuleSetting) TableName() string { return "configuration.module_settings" }

// WarehouseSetting stores per-warehouse configuration.
// Table: configuration.warehouse_settings
type WarehouseSetting struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID `gorm:"type:uuid;not null"`
	Settings    []byte    `gorm:"type:jsonb;not null"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (WarehouseSetting) TableName() string { return "configuration.warehouse_settings" }
