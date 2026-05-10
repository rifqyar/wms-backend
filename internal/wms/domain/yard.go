package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Yard Slot Types ----

type YardSlotType int16

const (
	YardSlotTypeInbound  YardSlotType = 1
	YardSlotTypeOutbound YardSlotType = 2
	YardSlotTypeGeneral  YardSlotType = 3
)

// ---- Trailer Status ----

type TrailerStatus int16

const (
	TrailerStatusInYard   TrailerStatus = 0
	TrailerStatusAtDock   TrailerStatus = 1
	TrailerStatusLoading  TrailerStatus = 2
	TrailerStatusDeparted TrailerStatus = 3
)

// ---- Transport Status ----

type TransportStatus int16

const (
	TransportStatusInTransit TransportStatus = 0
	TransportStatusArrived   TransportStatus = 1
	TransportStatusCompleted TransportStatus = 2
)

// YardSlot represents a physical parking space in the warehouse yard.
// Table: wms.wms_yard_slots
type YardSlot struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID    `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID    `gorm:"type:uuid;not null"`
	SlotCode    string       `gorm:"type:varchar(50);not null"`
	SlotType    YardSlotType `gorm:"type:smallint;not null;default:1"`
	IsOccupied  bool         `gorm:"default:false"`
	IsActive    bool         `gorm:"default:true"`
	CreatedAt   time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (YardSlot) TableName() string { return "wms.wms_yard_slots" }

// TrailerTracking links trailers to yard slots and dock doors.
// Table: wms.wms_trailer_tracking
type TrailerTracking struct {
	ID          uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID     `gorm:"type:uuid;not null"`
	TrailerNo   string        `gorm:"type:varchar(50);not null"`
	CarrierName string        `gorm:"type:varchar(100)"`
	YardSlotID  *uuid.UUID    `gorm:"type:uuid"`
	DockID      *uuid.UUID    `gorm:"type:uuid"`
	CheckinID   *uuid.UUID    `gorm:"type:uuid"`
	Status      TrailerStatus `gorm:"type:smallint;not null;default:0"`
	ArrivedAt   time.Time     `gorm:"type:timestamptz;default:now()"`
	DockedAt    *time.Time    `gorm:"type:timestamptz"`
	DepartedAt  *time.Time    `gorm:"type:timestamptz"`
	CreatedAt   time.Time     `gorm:"type:timestamptz;default:now()"`
	UpdatedAt   time.Time     `gorm:"type:timestamptz;default:now()"`
}

func (TrailerTracking) TableName() string { return "wms.wms_trailer_tracking" }

// InboundTransport provides carrier-level transport visibility & ETA tracking.
// Table: wms.wms_inbound_transports
type InboundTransport struct {
	ID               uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID       `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID       `gorm:"type:uuid;not null"`
	AppointmentID    *uuid.UUID      `gorm:"type:uuid"`
	CarrierCode      string          `gorm:"type:varchar(50)"`
	CarrierName      string          `gorm:"type:varchar(100)"`
	TrackingNo       string          `gorm:"type:varchar(100)"`
	VehicleNo        string          `gorm:"type:varchar(50)"`
	ETA              *time.Time      `gorm:"type:timestamptz"`
	ActualArrival    *time.Time      `gorm:"type:timestamptz"`
	Status           TransportStatus `gorm:"type:smallint;not null;default:0"`
	LastLocationLat  *float64        `gorm:"type:float"`
	LastLocationLon  *float64        `gorm:"type:float"`
	CreatedAt        time.Time       `gorm:"type:timestamptz;default:now()"`
	UpdatedAt        time.Time       `gorm:"type:timestamptz;default:now()"`
}

func (InboundTransport) TableName() string { return "wms.wms_inbound_transports" }
