package domain

import (
	"time"

	"github.com/google/uuid"
)

// Receiving represents a goods receipt transaction.
// Table: wms.wms_receiving
type Receiving struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID       `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID       `gorm:"type:uuid;not null"`
	InboundHeaderID uuid.UUID       `gorm:"type:uuid;not null"`
	ReceivingNo     string          `gorm:"type:varchar(50);not null"`
	ReceivingStatus ReceivingStatus `gorm:"type:smallint;not null;default:0"`
	ReceivedBy      *uuid.UUID      `gorm:"type:uuid"`
	ReceivedAt      *time.Time      `gorm:"type:timestamptz"`
	CreatedAt       time.Time       `gorm:"type:timestamptz;default:now()"`

	Details []ReceivingDetail `gorm:"foreignKey:ReceivingID"`
}

func (Receiving) TableName() string { return "wms.wms_receiving" }

// ReceivingDetail represents a line in a receiving transaction.
// Table: wms.wms_receiving_details
type ReceivingDetail struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	ReceivingID     uuid.UUID  `gorm:"type:uuid;not null"`
	InboundDetailID uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID       uuid.UUID  `gorm:"type:uuid;not null"`
	ReceivedQty     float64    `gorm:"type:numeric(18,4);not null"`
	DamagedQty      float64    `gorm:"type:numeric(18,4);default:0"`
	RejectedQty     float64    `gorm:"type:numeric(18,4);default:0"`
	BatchNo         string     `gorm:"type:varchar(50);default:''"`
	SerialNo        string     `gorm:"type:varchar(100);default:''"`
	ExpiryDate      *time.Time `gorm:"type:date"`
	SourceBinID     *uuid.UUID `gorm:"type:uuid"`
	ExtensionData   []byte     `gorm:"type:jsonb"`
}

func (ReceivingDetail) TableName() string { return "wms.wms_receiving_details" }
