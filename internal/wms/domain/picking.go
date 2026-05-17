package domain

import (
	"time"

	"github.com/google/uuid"
)

type Picking struct {
	ID               uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID     `gorm:"type:uuid;not null"`
	PickingNo        string        `gorm:"type:varchar(50);not null"`
	OutboundHeaderID uuid.UUID     `gorm:"type:uuid;not null"`
	WaveID           *uuid.UUID    `gorm:"type:uuid"`
	PickingStatus    PickingStatus `gorm:"type:smallint;not null;default:0"`
	PickedBy         *uuid.UUID    `gorm:"type:uuid"`
	PickedAt         *time.Time    `gorm:"type:timestamptz"`
	AssignedTo       *uuid.UUID    `gorm:"type:uuid"`
	StartedAt        *time.Time    `gorm:"type:timestamptz"`
	CompletedAt      *time.Time    `gorm:"type:timestamptz"`
	TotalLines       int           `gorm:"default:0"`
	TotalQty         float64       `gorm:"type:numeric(18,4);default:0"`
	PickedQty        float64       `gorm:"type:numeric(18,4);default:0"`
	ShortQty         float64       `gorm:"type:numeric(18,4);default:0"`
	CreatedAt        time.Time     `gorm:"type:timestamptz;default:now()"`
	ExtensionData    []byte        `gorm:"type:jsonb"`

	Details []PickingDetail `gorm:"foreignKey:PickingID"`
}

func (Picking) TableName() string { return "wms.wms_picking" }

type PickingDetail struct {
	ID               uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID         `gorm:"type:uuid;not null"`
	PickingID        uuid.UUID         `gorm:"type:uuid;not null"`
	OutboundDetailID uuid.UUID         `gorm:"type:uuid;not null"`
	ProductID        uuid.UUID         `gorm:"type:uuid;not null"`
	SourceBinID      uuid.UUID         `gorm:"type:uuid;not null"`
	TargetBinID      *uuid.UUID        `gorm:"type:uuid"`
	PickedQty        float64           `gorm:"type:numeric(18,4);not null"`
	ConfirmedQty     float64           `gorm:"type:numeric(18,4);default:0"`
	ShortQty         float64           `gorm:"type:numeric(18,4);default:0"`
	BatchNo          string            `gorm:"type:varchar(50);default:''"`
	SerialNo         string            `gorm:"type:varchar(100);default:''"`
	PickedBy         *uuid.UUID        `gorm:"type:uuid"`
	PickedAt         *time.Time        `gorm:"type:timestamptz"`
	ConfirmedAt      *time.Time        `gorm:"type:timestamptz"`
	LineStatus       PickingLineStatus `gorm:"type:smallint;default:0"`
	DenialReason     *string           `gorm:"type:varchar(100)"`
}

func (PickingDetail) TableName() string { return "wms.wms_picking_details" }
