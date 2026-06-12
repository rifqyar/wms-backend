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
	TaskID              *uuid.UUID          `gorm:"type:uuid"`
	PolicyID            *uuid.UUID          `gorm:"type:uuid"`
	TriggerType         string              `gorm:"type:varchar(30);not null;default:'MANUAL'"`
	Priority            int16               `gorm:"type:smallint;not null;default:3"`
	RequestedQty        *float64            `gorm:"type:numeric(18,4)"`
	AvailableSourceQty  *float64            `gorm:"type:numeric(18,4)"`
	ShortageQty         float64             `gorm:"type:numeric(18,4);default:0"`
	ExceptionCode       *string             `gorm:"type:varchar(50)"`
	Notes               string              `gorm:"type:text"`
	CreatedBy           *uuid.UUID          `gorm:"type:uuid"`
	CreatedAt           time.Time           `gorm:"type:timestamptz;default:now()"`
	UpdatedAt           time.Time           `gorm:"type:timestamptz;default:now()"`
}

func (Replenishment) TableName() string { return "wms.wms_replenishments" }

// ReplenishmentPolicy defines min/max and source/forward-pick replenishment rules.
type ReplenishmentPolicy struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID  uuid.UUID `gorm:"type:uuid;not null" json:"warehouse_id"`
	ProductID    uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	SourceBinID  uuid.UUID `gorm:"type:uuid;not null" json:"source_bin_id"`
	TargetBinID  uuid.UUID `gorm:"type:uuid;not null" json:"target_bin_id"`
	MinQty       float64   `gorm:"type:numeric(18,4);not null" json:"min_qty"`
	MaxQty       float64   `gorm:"type:numeric(18,4);not null" json:"max_qty"`
	BasePriority int16     `gorm:"type:smallint;not null;default:3" json:"base_priority"`
	AllowPartial bool      `gorm:"not null;default:false" json:"allow_partial"`
	IsActive     bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (ReplenishmentPolicy) TableName() string { return "wms.wms_replenishment_policies" }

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

// HandlingUnit represents a pallet, carton, tote, or inner pack (LPN tracked).
// Table: wms.wms_handling_units
type HandlingUnit struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID  uuid.UUID  `gorm:"type:uuid;not null" json:"warehouse_id"`
	HUNo         string     `gorm:"column:hu_no;type:varchar(50);not null" json:"hu_no"`
	LPNCode      string     `gorm:"type:varchar(50);not null" json:"lpn_code"`
	HUType       *HUType    `gorm:"column:hu_type;type:smallint" json:"hu_type"`
	Status       HUStatus   `gorm:"type:smallint;not null;default:0" json:"status"`
	ParentHUID   *uuid.UUID `gorm:"column:parent_hu_id;type:uuid" json:"parent_hu_id,omitempty"`
	CurrentBinID *uuid.UUID `gorm:"type:uuid" json:"current_bin_id,omitempty"`
	ClosedAt     *time.Time `gorm:"type:timestamptz" json:"closed_at,omitempty"`
	CreatedBy    *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	UpdatedBy    *uuid.UUID `gorm:"type:uuid" json:"updated_by,omitempty"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;default:now()" json:"updated_at"`

	Contents []HUContent `gorm:"foreignKey:HUID" json:"contents,omitempty"`
}

func (HandlingUnit) TableName() string { return "wms.wms_handling_units" }

// HUEvent is an immutable operational timeline entry for an LPN.
type HUEvent struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID  `gorm:"type:uuid;not null"`
	HUID            uuid.UUID  `gorm:"column:hu_id;type:uuid;not null"`
	EventType       string     `gorm:"type:varchar(40);not null"`
	PreviousStatus  *HUStatus  `gorm:"type:smallint"`
	NewStatus       *HUStatus  `gorm:"type:smallint"`
	RelatedHUID     *uuid.UUID `gorm:"column:related_hu_id;type:uuid"`
	PreviousLPNCode *string    `gorm:"type:varchar(50)"`
	NewLPNCode      *string    `gorm:"type:varchar(50)"`
	Payload         []byte     `gorm:"type:jsonb;not null"`
	PerformedBy     *uuid.UUID `gorm:"type:uuid"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (HUEvent) TableName() string { return "wms.wms_hu_events" }
