package domain

import (
	"time"

	"github.com/google/uuid"
)

// OutboundHeader represents an outbound shipment header.
// Table: wms.wms_outbound_headers
type OutboundHeader struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID      `gorm:"type:uuid;not null"`
	WarehouseID    uuid.UUID      `gorm:"type:uuid;not null"`
	OutboundNo     string         `gorm:"type:varchar(50);not null"`
	OutboundStatus OutboundStatus `gorm:"type:smallint;not null;default:0"`
	CustomerID     *uuid.UUID     `gorm:"type:uuid"`
	SalesOrderID   *uuid.UUID     `gorm:"type:uuid"`
	ShipmentDate   *time.Time     `gorm:"type:timestamptz"`
	ExtensionData  []byte         `gorm:"type:jsonb"`
	CreatedBy      *uuid.UUID     `gorm:"type:uuid"`
	CreatedAt      time.Time      `gorm:"type:timestamptz;default:now()"`

	Details []OutboundDetail `gorm:"foreignKey:OutboundHeaderID"`
}

func (OutboundHeader) TableName() string { return "wms.wms_outbound_headers" }

// OutboundDetail represents a line item within an outbound shipment.
// Table: wms.wms_outbound_details
type OutboundDetail struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID  `gorm:"type:uuid;not null"`
	OutboundHeaderID   uuid.UUID  `gorm:"type:uuid;not null"`
	LineNo             int        `gorm:"type:int;not null"`
	ProductID          uuid.UUID  `gorm:"type:uuid;not null"`
	SalesOrderDetailID *uuid.UUID `gorm:"type:uuid"`
	OrderedQty         float64    `gorm:"type:numeric(18,4);not null"`
	PickedQty          float64    `gorm:"type:numeric(18,4);default:0"`
	ShippedQty         float64    `gorm:"type:numeric(18,4);default:0"`
	ExtensionData      []byte     `gorm:"type:jsonb"`
}

func (OutboundDetail) TableName() string { return "wms.wms_outbound_details" }
