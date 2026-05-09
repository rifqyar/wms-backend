package domain

import (
	"time"

	"github.com/google/uuid"
)

// Putaway represents a putaway operation.
// Table: wms.wms_putaway
type Putaway struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID   uuid.UUID     `gorm:"type:uuid;not null"`
	PutawayNo     string        `gorm:"type:varchar(50);not null"`
	PutawayStatus PutawayStatus `gorm:"type:smallint;not null;default:0"`
	SourceBinID   *uuid.UUID    `gorm:"type:uuid"`
	TargetBinID   *uuid.UUID    `gorm:"type:uuid"`
	CreatedBy     *uuid.UUID    `gorm:"type:uuid"`
	CreatedAt     time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []PutawayDetail `gorm:"foreignKey:PutawayID"`
}

func (Putaway) TableName() string { return "wms.wms_putaway" }

// PutawayDetail represents a line in a putaway operation.
// Table: wms.wms_putaway_details
type PutawayDetail struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID     `gorm:"type:uuid;not null"`
	PutawayID     uuid.UUID     `gorm:"type:uuid;not null"`
	ProductID     uuid.UUID     `gorm:"type:uuid;not null"`
	SourceBinID   uuid.UUID     `gorm:"type:uuid;not null"`
	TargetBinID   uuid.UUID     `gorm:"type:uuid;not null"`
	Qty           float64       `gorm:"type:numeric(18,4);not null"`
	BatchNo       string        `gorm:"type:varchar(50);default:''"`
	SerialNo      string        `gorm:"type:varchar(100);default:''"`
	PutawayStatus PutawayStatus `gorm:"type:smallint;default:0"`
}

func (PutawayDetail) TableName() string { return "wms.wms_putaway_details" }
