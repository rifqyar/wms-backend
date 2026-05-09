package domain

import (
	"time"

	"github.com/google/uuid"
)

// Picking represents a picking operation.
// Table: wms.wms_picking
type Picking struct {
	ID               uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID     `gorm:"type:uuid;not null"`
	PickingNo        string        `gorm:"type:varchar(50);not null"`
	OutboundHeaderID uuid.UUID     `gorm:"type:uuid;not null"`
	PickingStatus    PickingStatus `gorm:"type:smallint;not null;default:0"`
	PickedBy         *uuid.UUID    `gorm:"type:uuid"`
	PickedAt         *time.Time    `gorm:"type:timestamptz"`
	CreatedAt        time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []PickingDetail `gorm:"foreignKey:PickingID"`
}

func (Picking) TableName() string { return "wms.wms_picking" }

// PickingDetail represents a line in a picking operation.
// Table: wms.wms_picking_details
type PickingDetail struct {
	ID               uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID         `gorm:"type:uuid;not null"`
	PickingID        uuid.UUID         `gorm:"type:uuid;not null"`
	OutboundDetailID uuid.UUID         `gorm:"type:uuid;not null"`
	ProductID        uuid.UUID         `gorm:"type:uuid;not null"`
	SourceBinID      uuid.UUID         `gorm:"type:uuid;not null"`
	PickedQty        float64           `gorm:"type:numeric(18,4);not null"`
	BatchNo          string            `gorm:"type:varchar(50);default:''"`
	SerialNo         string            `gorm:"type:varchar(100);default:''"`
	PickedBy         *uuid.UUID        `gorm:"type:uuid"`
	PickedAt         *time.Time        `gorm:"type:timestamptz"`
	LineStatus       PickingLineStatus `gorm:"type:smallint;default:0"`
}

func (PickingDetail) TableName() string { return "wms.wms_picking_details" }
