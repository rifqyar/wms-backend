package domain

import (
	"time"

	"github.com/google/uuid"
)

type Packing struct {
	ID               uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID     `gorm:"type:uuid;not null"`
	PackingNo        string        `gorm:"type:varchar(50);not null"`
	OutboundHeaderID uuid.UUID     `gorm:"type:uuid;not null"`
	PackingStatus    PackingStatus `gorm:"type:smallint;not null;default:0"`
	CartonCount     int           `gorm:"default:0"`
	PalletCount     int           `gorm:"default:0"`
	TotalWeight     float64       `gorm:"type:numeric(18,4);default:0"`
	TotalVolume     float64       `gorm:"type:numeric(18,4);default:0"`
	WeightUOM       *string       `gorm:"type:varchar(10);default:'KG'"`
	VolumeUOM       *string       `gorm:"type:varchar(10);default:'M3'"`
	PackedBy        *uuid.UUID    `gorm:"type:uuid"`
	PackedAt        *time.Time    `gorm:"type:timestamptz"`
	StartedAt      *time.Time    `gorm:"type:timestamptz"`
	CompletedAt    *time.Time    `gorm:"type:timestamptz"`
	CreatedAt       time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []PackingDetail `gorm:"foreignKey:PackingID"`
}

func (Packing) TableName() string { return "wms.wms_packing" }

type PackingDetail struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID  `gorm:"type:uuid;not null"`
	PackingID        uuid.UUID  `gorm:"type:uuid;not null"`
	OutboundDetailID uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID        uuid.UUID  `gorm:"type:uuid;not null"`
	PackedQty        float64    `gorm:"type:numeric(18,4);not null"`
	Weight           float64    `gorm:"type:numeric(18,4);default:0"`
	Volume           float64    `gorm:"type:numeric(18,4);default:0"`
	CartonNo         string     `gorm:"type:varchar(50)"`
	PalletNo         string     `gorm:"type:varchar(50)"`
	BatchNo          string     `gorm:"type:varchar(50);default:''"`
	SerialNo         string     `gorm:"type:varchar(100);default:''"`
	PackedBy         *uuid.UUID `gorm:"type:uuid"`
	PackedAt         *time.Time `gorm:"type:timestamptz"`
}

func (PackingDetail) TableName() string { return "wms.wms_packing_details" }
