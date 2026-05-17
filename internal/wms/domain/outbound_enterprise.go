package domain

import (
	"time"

	"github.com/google/uuid"
)

// AllocationPreference defines allocation strategy at tenant, category, or product level.
// Table: wms.wms_allocation_preferences
type AllocationPreference struct {
	ID                     uuid.UUID                  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID               uuid.UUID                  `gorm:"type:uuid;not null"`
	WarehouseID            uuid.UUID                  `gorm:"type:uuid;not null"`
	ScopeLevel             AllocationPreferenceScope  `gorm:"type:smallint;not null;default:0"`
	CategoryID             *uuid.UUID                 `gorm:"type:uuid"`
	ProductID              *uuid.UUID                 `gorm:"type:uuid"`
	AllocationStrategy     int16                      `gorm:"type:smallint;not null;default:2"`
	AllowPartialAllocation bool                       `gorm:"default:true"`
	ShortageBehavior       AllocationShortageBehavior `gorm:"type:smallint;not null;default:2"`
	RespectHold            bool                       `gorm:"default:true"`
	RespectExpiry          bool                       `gorm:"default:true"`
	MinShelfLifeDays       int                        `gorm:"default:0"`
	PriorityOrder          int                        `gorm:"default:0"`
	IsActive               bool                       `gorm:"default:true"`
	CreatedAt              time.Time                  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt              time.Time                  `gorm:"type:timestamptz;default:now()"`
}

func (AllocationPreference) TableName() string { return "wms.wms_allocation_preferences" }

// LoadPlan groups outbounds for route/carrier/truck dispatch.
// Table: wms.wms_load_plans
type LoadPlan struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID      `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID      `gorm:"type:uuid;not null"`
	LoadPlanNo       string         `gorm:"type:varchar(50);not null"`
	WaveID           uuid.UUID      `gorm:"type:uuid;not null"`
	CarrierID        *uuid.UUID     `gorm:"type:uuid"`
	VehicleNo        *string        `gorm:"type:varchar(50)"`
	DockDoorID       *uuid.UUID     `gorm:"type:uuid"`
	StagingArea      *string        `gorm:"type:varchar(50)"`
	LoadSequence     int            `gorm:"default:0"`
	LoadStatus       LoadPlanStatus `gorm:"type:smallint;default:0"`
	PlannedDeparture *time.Time     `gorm:"type:timestamptz"`
	ActualDeparture  *time.Time     `gorm:"type:timestamptz"`
	ExtensionData    []byte         `gorm:"type:jsonb"`
	CreatedBy        *uuid.UUID     `gorm:"type:uuid"`
	CreatedAt        time.Time      `gorm:"type:timestamptz;default:now()"`
	UpdatedAt        time.Time      `gorm:"type:timestamptz;default:now()"`

	Details []LoadPlanDetail `gorm:"foreignKey:LoadPlanID"`
}

func (LoadPlan) TableName() string { return "wms.wms_load_plans" }

// LoadPlanDetail links an outbound header to a load plan.
// Table: wms.wms_load_plan_details
type LoadPlanDetail struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null"`
	LoadPlanID       uuid.UUID `gorm:"type:uuid;not null"`
	OutboundHeaderID uuid.UUID `gorm:"type:uuid;not null"`
	LoadSequence     int       `gorm:"default:0"`
}

func (LoadPlanDetail) TableName() string { return "wms.wms_load_plan_details" }

// OutboundApproval tracks approval requests for outbound operations.
// Table: wms.wms_outbound_approvals
type OutboundApproval struct {
	ID               uuid.UUID              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID              `gorm:"type:uuid;not null"`
	OutboundHeaderID uuid.UUID              `gorm:"type:uuid;not null"`
	ApprovalType     OutboundApprovalType   `gorm:"type:smallint;not null;default:1"`
	ApprovalStatus   OutboundApprovalStatus `gorm:"type:smallint;not null;default:0"`
	RequestedBy      *uuid.UUID             `gorm:"type:uuid"`
	RequestedAt      time.Time              `gorm:"type:timestamptz;default:now()"`
	ApprovedBy       *uuid.UUID             `gorm:"type:uuid"`
	ApprovedAt       *time.Time             `gorm:"type:timestamptz"`
	RejectedBy       *uuid.UUID             `gorm:"type:uuid"`
	RejectedAt       *time.Time             `gorm:"type:timestamptz"`
	Remarks          *string                `gorm:"type:text"`
	CreatedAt        time.Time              `gorm:"type:timestamptz;default:now()"`
}

func (OutboundApproval) TableName() string { return "wms.wms_outbound_approvals" }

// OutboundException tracks pick denials, shortages, and quality issues.
// Table: wms.wms_outbound_exceptions
type OutboundException struct {
	ID               uuid.UUID                   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID                   `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID                   `gorm:"type:uuid;not null"`
	ExceptionNo      string                      `gorm:"type:varchar(50);not null"`
	ExceptionType    OutboundExceptionType       `gorm:"type:smallint;not null"`
	SourceType       OutboundExceptionSourceType `gorm:"type:smallint;not null;default:1"`
	SourceID         uuid.UUID                   `gorm:"type:uuid;not null"`
	OutboundHeaderID *uuid.UUID                  `gorm:"type:uuid"`
	ProductID        *uuid.UUID                  `gorm:"type:uuid"`
	ProductCode      *string                     `gorm:"type:varchar(50)"`
	BinID            *uuid.UUID                  `gorm:"type:uuid"`
	ExpectedQty      *float64                    `gorm:"type:numeric(18,4)"`
	ActualQty        float64                     `gorm:"type:numeric(18,4);default:0"`
	ExceptionStatus  OutboundExceptionStatus     `gorm:"type:smallint;not null;default:0"`
	Resolution       *string                     `gorm:"type:varchar(50)"`
	ResolvedBy       *uuid.UUID                  `gorm:"type:uuid"`
	ResolvedAt       *time.Time                  `gorm:"type:timestamptz"`
	Remarks          *string                     `gorm:"type:text"`
	CreatedBy        *uuid.UUID                  `gorm:"type:uuid"`
	CreatedAt        time.Time                   `gorm:"type:timestamptz;default:now()"`
}

func (OutboundException) TableName() string { return "wms.wms_outbound_exceptions" }

// ShippingLabel tracks shipping label metadata.
// Table: wms.wms_shipping_labels
type ShippingLabel struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID  `gorm:"type:uuid;not null"`
	ShipmentID  uuid.UUID  `gorm:"type:uuid;not null"`
	LabelNo     string     `gorm:"type:varchar(50);not null"`
	LabelType   LabelType  `gorm:"type:smallint;not null;default:1"`
	CarrierCode *string    `gorm:"type:varchar(50)"`
	TrackingNo  *string    `gorm:"type:varchar(100)"`
	LabelFormat string     `gorm:"type:varchar(10);default:'PDF'"`
	LabelData   []byte     `gorm:"type:jsonb"`
	GeneratedBy *uuid.UUID `gorm:"type:uuid"`
	GeneratedAt time.Time  `gorm:"type:timestamptz;default:now()"`
	PrintedAt   *time.Time `gorm:"type:timestamptz"`
}

func (ShippingLabel) TableName() string { return "wms.wms_shipping_labels" }
