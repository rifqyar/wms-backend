package domain

import (
	"time"

	"github.com/google/uuid"
)

// OmsShipment represents a shipment linked to a sales order.
// Table: oms.oms_shipments
type OmsShipment struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID      `gorm:"type:uuid;not null"`
	ShipmentNo      string         `gorm:"type:varchar(50);not null"`
	SalesOrderID    uuid.UUID      `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID      `gorm:"type:uuid;not null"`
	ShipmentStatus  ShipmentStatus `gorm:"type:smallint;not null;default:0"`
	PlannedShipDate *time.Time     `gorm:"type:timestamptz"`
	ActualShipDate  *time.Time     `gorm:"type:timestamptz"`
	CarrierID       *uuid.UUID     `gorm:"type:uuid"`
	TrackingNo      string         `gorm:"type:varchar(100)"`
	CreatedAt       time.Time      `gorm:"type:timestamptz;default:now()"`

	Details []OmsShipmentDetail `gorm:"foreignKey:ShipmentID"`
}

func (OmsShipment) TableName() string { return "oms.oms_shipments" }

// OmsShipmentDetail represents a line in an OMS shipment.
// Table: oms.oms_shipment_details
type OmsShipmentDetail struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID            uuid.UUID `gorm:"type:uuid;not null"`
	ShipmentID          uuid.UUID `gorm:"type:uuid;not null"`
	SalesOrderDetailID  uuid.UUID `gorm:"type:uuid;not null"`
	ShippedQty          float64   `gorm:"type:numeric(18,4);not null"`
}

func (OmsShipmentDetail) TableName() string { return "oms.oms_shipment_details" }
