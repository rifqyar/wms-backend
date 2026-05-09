// Package domain contains WMS (Warehouse Management System) aggregate roots.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// InboundHeader represents an inbound shipment header.
// Table: wms.wms_inbound_headers
type InboundHeader struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID   uuid.UUID     `gorm:"type:uuid;not null"`
	InboundNo     string        `gorm:"type:varchar(50);not null"`
	InboundType   InboundType   `gorm:"type:smallint;not null"`
	InboundStatus InboundStatus `gorm:"type:smallint;not null;default:0"`
	SupplierID    *uuid.UUID    `gorm:"type:uuid"`
	ArrivalDate   *time.Time    `gorm:"type:timestamptz"`
	ExtensionData []byte        `gorm:"type:jsonb"`
	CreatedBy     *uuid.UUID    `gorm:"type:uuid"`
	CreatedAt     time.Time     `gorm:"type:timestamptz;default:now()"`

	Details []InboundDetail `gorm:"foreignKey:InboundHeaderID"`
}

func (InboundHeader) TableName() string { return "wms.wms_inbound_headers" }

// CanReceive returns true if the inbound is in a state to accept goods.
func (h *InboundHeader) CanReceive() bool {
	return h.InboundStatus == InboundStatusArrived || h.InboundStatus == InboundStatusReceiving
}

// InboundDetail represents a line item within an inbound shipment.
// Table: wms.wms_inbound_details
type InboundDetail struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null"`
	InboundHeaderID uuid.UUID  `gorm:"type:uuid;not null"`
	LineNo          int        `gorm:"type:int;not null"`
	ProductID       uuid.UUID  `gorm:"type:uuid;not null"`
	ExpectedQty     float64    `gorm:"type:numeric(18,4);not null"`
	ReceivedQty     float64    `gorm:"type:numeric(18,4);default:0"`
	BatchNo         string     `gorm:"type:varchar(50)"`
	SerialNo        string     `gorm:"type:varchar(100)"`
	ExpiryDate      *time.Time `gorm:"type:date"`
	ExtensionData   []byte     `gorm:"type:jsonb"`
}

func (InboundDetail) TableName() string { return "wms.wms_inbound_details" }

// Variance returns the difference between expected and received quantity.
func (d *InboundDetail) Variance() float64 { return d.ExpectedQty - d.ReceivedQty }
