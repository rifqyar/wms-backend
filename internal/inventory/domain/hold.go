package domain

import (
	"time"

	"github.com/google/uuid"
)

type InventoryHoldStatus int16

const (
	InventoryHoldStatusActive   InventoryHoldStatus = 1
	InventoryHoldStatusReleased InventoryHoldStatus = 2
)

type InventoryHold struct {
	ID            uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID           `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID   uuid.UUID           `gorm:"type:uuid;not null" json:"warehouse_id"`
	ProductID     uuid.UUID           `gorm:"type:uuid;not null" json:"product_id"`
	BinLocationID uuid.UUID           `gorm:"type:uuid;not null" json:"bin_location_id"`
	BatchNo       string              `gorm:"type:varchar(50);default:''" json:"batch_no"`
	SerialNo      string              `gorm:"type:varchar(100);default:''" json:"serial_no"`
	HoldType      string              `gorm:"type:varchar(30);not null;default:'manual'" json:"hold_type"`
	HoldReason    string              `gorm:"type:text" json:"hold_reason"`
	HoldStatus    InventoryHoldStatus `gorm:"type:smallint;default:1" json:"hold_status"`
	SourceStatus  InventoryStatus     `gorm:"type:smallint;not null;default:1" json:"source_status"`
	TargetStatus  InventoryStatus     `gorm:"type:smallint;not null;default:4" json:"target_status"`
	Qty           float64             `gorm:"type:numeric(18,4)" json:"qty"`
	CreatedBy     *uuid.UUID          `gorm:"type:uuid" json:"created_by,omitempty"`
	ReleasedBy    *uuid.UUID          `gorm:"type:uuid" json:"released_by,omitempty"`
	ReleasedAt    *time.Time          `gorm:"type:timestamptz" json:"released_at,omitempty"`
	ReleaseReason string              `gorm:"type:text" json:"release_reason,omitempty"`
	CreatedAt     time.Time           `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt     time.Time           `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (InventoryHold) TableName() string { return "wms.wms_inventory_holds" }
