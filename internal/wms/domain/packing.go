package domain

import (
	"time"

	"github.com/google/uuid"
)

// Packing represents a packing operation.
// Table: wms.wms_packing
type Packing struct {
	ID               uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID     `gorm:"type:uuid;not null"`
	PackingNo        string        `gorm:"type:varchar(50);not null"`
	OutboundHeaderID uuid.UUID     `gorm:"type:uuid;not null"`
	PackingStatus    PackingStatus `gorm:"type:smallint;not null;default:0"`
	PackedBy         *uuid.UUID    `gorm:"type:uuid"`
	PackedAt         *time.Time    `gorm:"type:timestamptz"`
	CreatedAt        time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []PackingDetail `gorm:"foreignKey:PackingID"`
}

func (Packing) TableName() string { return "wms.wms_packing" }

// PackingDetail represents a line in a packing operation.
// Table: wms.wms_packing_details
type PackingDetail struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID  `gorm:"type:uuid;not null"`
	PackingID        uuid.UUID  `gorm:"type:uuid;not null"`
	OutboundDetailID uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID        uuid.UUID  `gorm:"type:uuid;not null"`
	PackedQty        float64    `gorm:"type:numeric(18,4);not null"`
	CartonNo         string     `gorm:"type:varchar(50)"`
	PalletNo         string     `gorm:"type:varchar(50)"`
	PackedBy         *uuid.UUID `gorm:"type:uuid"`
	PackedAt         *time.Time `gorm:"type:timestamptz"`
}

func (PackingDetail) TableName() string { return "wms.wms_packing_details" }
