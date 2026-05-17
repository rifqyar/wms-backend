package domain

import (
	"time"

	"github.com/google/uuid"
)

type OutboundHeader struct {
	ID             uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID           `gorm:"type:uuid;not null"`
	WarehouseID    uuid.UUID           `gorm:"type:uuid;not null"`
	OutboundNo     string              `gorm:"type:varchar(50);not null"`
	OutboundType   OutboundType        `gorm:"type:smallint;default:1"`
	OutboundStatus OutboundStatus      `gorm:"type:smallint;not null;default:0"`
	Priority       int16               `gorm:"type:smallint;default:3"`
	CustomerID     *uuid.UUID          `gorm:"type:uuid"`
	SalesOrderID   *uuid.UUID          `gorm:"type:uuid"`
	ApprovalStatus OutboundApprovalStatus `gorm:"type:smallint;default:0"`
	WaveID         *uuid.UUID          `gorm:"type:uuid"`
	CarrierID      *uuid.UUID          `gorm:"type:uuid"`
	DockDoorID     *uuid.UUID          `gorm:"type:uuid"`
	StagingArea    *string             `gorm:"type:varchar(50)"`
	ReferenceNo    *string             `gorm:"type:varchar(50)"`
	Notes          *string             `gorm:"type:text"`
	ShipmentDate   *time.Time          `gorm:"type:timestamptz"`
	ConfirmedAt    *time.Time          `gorm:"type:timestamptz"`
	ConfirmedBy    *uuid.UUID          `gorm:"type:uuid"`
	ApprovedAt     *time.Time          `gorm:"type:timestamptz"`
	ApprovedBy     *uuid.UUID          `gorm:"type:uuid"`
	CancelledAt    *time.Time          `gorm:"type:timestamptz"`
	CancelledBy    *uuid.UUID          `gorm:"type:uuid"`
	CancelReason   *string             `gorm:"type:text"`
	ExtensionData  []byte              `gorm:"type:jsonb"`
	CreatedBy      *uuid.UUID          `gorm:"type:uuid"`
	CreatedAt      time.Time           `gorm:"type:timestamptz;default:now()"`
	UpdatedAt      time.Time           `gorm:"type:timestamptz;default:now()"`

	Details []OutboundDetail `gorm:"foreignKey:OutboundHeaderID"`
}

func (OutboundHeader) TableName() string { return "wms.wms_outbound_headers" }

type OutboundDetail struct {
	ID                 uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID          `gorm:"type:uuid;not null"`
	OutboundHeaderID   uuid.UUID          `gorm:"type:uuid;not null"`
	LineNo             int                `gorm:"type:int;not null"`
	ProductID          uuid.UUID          `gorm:"type:uuid;not null"`
	SalesOrderDetailID *uuid.UUID         `gorm:"type:uuid"`
	OrderedQty         float64            `gorm:"type:numeric(18,4);not null"`
	PickedQty          float64            `gorm:"type:numeric(18,4);default:0"`
	ShippedQty         float64            `gorm:"type:numeric(18,4);default:0"`
	BatchNo            string             `gorm:"type:varchar(50);default:''"`
	SerialNo           string             `gorm:"type:varchar(100);default:''"`
	ExpiryDate         *time.Time         `gorm:"type:date"`
	SourceBinID        *uuid.UUID         `gorm:"type:uuid"`
	LineStatus         OutboundLineStatus `gorm:"type:smallint;default:0"`
	AllocationStrategy *int16             `gorm:"type:smallint"`
	AllocationID       *uuid.UUID         `gorm:"type:uuid"`
	ExtensionData      []byte             `gorm:"type:jsonb"`
}

func (OutboundDetail) TableName() string { return "wms.wms_outbound_details" }
