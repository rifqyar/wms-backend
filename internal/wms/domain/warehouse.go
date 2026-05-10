package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Replenishment represents a stock replenishment from bulk to pick zone.
// Table: wms.wms_replenishments
type Replenishment struct {
	ID                  uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID            uuid.UUID           `gorm:"type:uuid;not null"`
	WarehouseID         uuid.UUID           `gorm:"type:uuid;not null"`
	ReplenishmentNo     string              `gorm:"type:varchar(50);not null"`
	ReplenishmentStatus ReplenishmentStatus `gorm:"type:smallint;default:0"`
	SourceBinID         uuid.UUID           `gorm:"type:uuid;not null"`
	TargetBinID         uuid.UUID           `gorm:"type:uuid;not null"`
	ProductID           uuid.UUID           `gorm:"type:uuid;not null"`
	Qty                 float64             `gorm:"type:numeric(18,4);not null"`
	CreatedAt           time.Time           `gorm:"type:timestamptz;default:now()"`
}

func (Replenishment) TableName() string { return "wms.wms_replenishments" }

// InventoryHold represents a hold on specific inventory.
// Table: wms.wms_inventory_holds
type InventoryHold struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID   uuid.UUID  `gorm:"type:uuid;not null"`
	BatchNo     string     `gorm:"type:varchar(50);default:''"`
	SerialNo    string     `gorm:"type:varchar(100);default:''"`
	HoldReason  string     `gorm:"type:text"`
	HoldStatus  HoldStatus `gorm:"type:smallint;default:1"`
	Qty         float64    `gorm:"type:numeric(18,4)"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (InventoryHold) TableName() string { return "wms.wms_inventory_holds" }

// Dock represents a loading/unloading dock.
// Table: wms.wms_docks
type Dock struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID `gorm:"type:uuid;not null"`
	DockCode    string    `gorm:"type:varchar(50);not null"`
	DockType    *DockType `gorm:"type:smallint"`
	IsActive    bool      `gorm:"default:true"`
}

func (Dock) TableName() string { return "wms.wms_docks" }

// ASN represents an Advanced Shipment Notice.
// Table: wms.wms_asn
type ASN struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID  `gorm:"type:uuid;not null"`
	ASNNo           string     `gorm:"type:varchar(50);not null"`
	SupplierID      *uuid.UUID `gorm:"type:uuid"`
	ExpectedArrival *time.Time `gorm:"type:timestamptz"`
	ASNStatus       ASNStatus  `gorm:"type:smallint;default:0"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;default:now()"`

	// Application-level link (not in original DDL but stored via extension or join)
	InboundHeaderID *uuid.UUID `gorm:"-"` // transient, used in usecase orchestration
}

func (ASN) TableName() string { return "wms.wms_asn" }

// NewASNNo generates a sequential ASN number.
func NewASNNo(seq int64) string {
	return fmt.Sprintf("ASN-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}

// HandlingUnit represents a pallet, carton, or tote (LPN tracked).
// Table: wms.wms_handling_units
type HandlingUnit struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID  uuid.UUID  `gorm:"type:uuid;not null"`
	HUNo         string     `gorm:"type:varchar(50);not null"`
	LPNCode      string     `gorm:"type:varchar(50);not null"`
	HUType       *HUType    `gorm:"type:smallint"`
	Status       HUStatus   `gorm:"type:smallint;not null;default:0"`
	ParentHUID   *uuid.UUID `gorm:"type:uuid"`
	CurrentBinID *uuid.UUID `gorm:"type:uuid"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;default:now()"`

	Contents []HUContent `gorm:"foreignKey:HUID"`
}

func (HandlingUnit) TableName() string { return "wms.wms_handling_units" }
