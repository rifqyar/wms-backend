package domain

import (
	"time"

	"github.com/google/uuid"
)

type WmsShipment struct {
	ID                    uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID              uuid.UUID         `gorm:"type:uuid;not null"`
	WarehouseID           uuid.UUID         `gorm:"type:uuid;not null"`
	ShipmentNo            string            `gorm:"type:varchar(50);not null"`
	OutboundHeaderID      uuid.UUID         `gorm:"type:uuid;not null"`
	ShipmentStatus        WmsShipmentStatus `gorm:"type:smallint;default:0"`
	CarrierID             *uuid.UUID        `gorm:"type:uuid"`
	VehicleNo             string            `gorm:"type:varchar(50)"`
	DriverName            string            `gorm:"type:varchar(100)"`
	DockDoorID            *uuid.UUID        `gorm:"type:uuid"`
	StagingArea           *string           `gorm:"type:varchar(50)"`
	LoadPlanID            *uuid.UUID        `gorm:"type:uuid"`
	TrackingURL           *string           `gorm:"type:varchar(500)"`
	LabelData             []byte            `gorm:"type:jsonb"`
	LabelGeneratedAt      *time.Time        `gorm:"type:timestamptz"`
	DispatchedBy          *uuid.UUID        `gorm:"type:uuid"`
	DepartureTime         *time.Time        `gorm:"type:timestamptz"`
	InTransitAt           *time.Time        `gorm:"type:timestamptz"`
	DeliveredAt           *time.Time        `gorm:"type:timestamptz"`
	ReceiverName          string            `gorm:"type:varchar(150)"`
	DeliveryNotes         string            `gorm:"type:text"`
	PODReference          string            `gorm:"type:varchar(100);column:pod_reference"`
	PODProofURL           string            `gorm:"type:text;column:pod_proof_url"`
	PODDriverName         string            `gorm:"type:varchar(150);column:pod_driver_name"`
	PODConfirmedVia       string            `gorm:"type:varchar(30);column:pod_confirmed_via"`
	PODConfirmedIP        string            `gorm:"type:varchar(80);column:pod_confirmed_ip"`
	DeliveryFailedAt      *time.Time        `gorm:"type:timestamptz"`
	DeliveryFailureReason string            `gorm:"type:text"`
	ReturnedAt            *time.Time        `gorm:"type:timestamptz"`
	CreatedAt             time.Time         `gorm:"type:timestamptz;default:now()"`

	Details []WmsShipmentDetail `gorm:"foreignKey:ShipmentID"`
}

func (WmsShipment) TableName() string { return "wms.wms_shipments" }

type WmsShipmentDetail struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null"`
	ShipmentID       uuid.UUID `gorm:"type:uuid;not null"`
	OutboundDetailID uuid.UUID `gorm:"type:uuid;not null"`
	ShippedQty       float64   `gorm:"type:numeric(18,4);not null"`
}

func (WmsShipmentDetail) TableName() string { return "wms.wms_shipment_details" }
