// Package domain contains shared master entities used across WMS modules.
// Maps to: wms_core → shared schema.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Tenant represents a top-level organizational unit (multi-tenant isolation root).
// Table: shared.shared_tenants
type Tenant struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantCode string    `gorm:"type:varchar(30);not null;uniqueIndex"`
	TenantName string    `gorm:"type:varchar(100);not null"`
	TenantType int16     `gorm:"type:smallint;not null;default:1"`
	IsActive   bool      `gorm:"not null;default:true"`
	CreatedAt  time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (Tenant) TableName() string { return "shared.shared_tenants" }

// Warehouse represents a physical warehouse facility owned by a tenant.
// Table: shared.shared_warehouses
type Warehouse struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null;index"`
	WarehouseCode string    `gorm:"type:varchar(30);not null"`
	WarehouseName string    `gorm:"type:varchar(100);not null"`
	Timezone      string    `gorm:"type:varchar(50);not null;default:'UTC'"`
	WarehouseType int16     `gorm:"type:smallint;not null;default:1"`
	IsActive      bool      `gorm:"not null;default:true"`
	CreatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (Warehouse) TableName() string { return "shared.shared_warehouses" }

// BinLocation represents a specific storage position within a warehouse.
// Table: shared.shared_bin_locations
type BinLocation struct {
	ID                    uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID              uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID           uuid.UUID `gorm:"type:uuid;not null"`
	BinCode               string    `gorm:"type:varchar(50);not null"`
	Aisle                 string    `gorm:"type:varchar(20)"`
	Rack                  string    `gorm:"type:varchar(20)"`
	LevelNo               string    `gorm:"type:varchar(20)"`
	PositionNo            string    `gorm:"type:varchar(20)"`
	BinType               int16     `gorm:"type:smallint;not null"`
	CapacityVolume        float64   `gorm:"type:numeric(18,4)"`
	CapacityWeight        float64   `gorm:"type:numeric(18,4)"`
	IsPickable            bool      `gorm:"default:true"`
	IsActive              bool      `gorm:"default:true"`
	PickSequence          *int      `gorm:"type:int"`
	PutawayPriority       *int      `gorm:"type:int"`
	ReplenishmentPriority *int      `gorm:"type:int"`
	CreatedAt             time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (BinLocation) TableName() string { return "shared.shared_bin_locations" }

// UOM represents a unit of measure.
// Table: shared.shared_uoms
type UOM struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UOMCode  string    `gorm:"type:varchar(20);not null;uniqueIndex"`
	UOMName  string    `gorm:"type:varchar(50);not null"`
	IsActive bool      `gorm:"not null;default:true"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (UOM) TableName() string { return "shared.shared_uoms" }
