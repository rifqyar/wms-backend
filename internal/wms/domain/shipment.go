package domain

import (
	"time"

	"github.com/google/uuid"
)

// WmsShipment represents a physical shipment from the warehouse.
// Table: wms.wms_shipments
type WmsShipment struct {
	ID               uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID         `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID         `gorm:"type:uuid;not null"`
	ShipmentNo       string            `gorm:"type:varchar(50);not null"`
	OutboundHeaderID uuid.UUID         `gorm:"type:uuid;not null"`
	ShipmentStatus   WmsShipmentStatus `gorm:"type:smallint;default:0"`
	CarrierID        *uuid.UUID        `gorm:"type:uuid"`
	VehicleNo        string            `gorm:"type:varchar(50)"`
	DriverName       string            `gorm:"type:varchar(100)"`
	DepartureTime    *time.Time        `gorm:"type:timestamptz"`
	CreatedAt        time.Time         `gorm:"type:timestamptz;default:now()"`

	Details []WmsShipmentDetail `gorm:"foreignKey:ShipmentID"`
}

func (WmsShipment) TableName() string { return "wms.wms_shipments" }

// WmsShipmentDetail represents a line in a WMS shipment.
// Table: wms.wms_shipment_details
type WmsShipmentDetail struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null"`
	ShipmentID       uuid.UUID `gorm:"type:uuid;not null"`
	OutboundDetailID uuid.UUID `gorm:"type:uuid;not null"`
	ShippedQty       float64   `gorm:"type:numeric(18,4);not null"`
}

func (WmsShipmentDetail) TableName() string { return "wms.wms_shipment_details" }
