package domain

import (
	"time"

	"github.com/google/uuid"
)

// VAS Status Enums
type VASStatus int16

const (
	VASStatusPending    VASStatus = 0
	VASStatusInProgress VASStatus = 1
	VASStatusQC         VASStatus = 2
	VASStatusCompleted  VASStatus = 3
	VASStatusCancelled  VASStatus = 4
)

func (s VASStatus) String() string {
	switch s {
	case VASStatusPending:
		return "PENDING"
	case VASStatusInProgress:
		return "IN_PROGRESS"
	case VASStatusQC:
		return "QC"
	case VASStatusCompleted:
		return "COMPLETED"
	case VASStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// VAS Activity Types
const (
	VASActivityRelabel  = "RELABEL"
	VASActivityRepack   = "REPACK"
	VASActivityKitting  = "KITTING"
	VASActivityAssembly = "ASSEMBLY"
	VASActivityBundle   = "BUNDLE"
)

// VASOrder is the central request document for Value Added Services.
// Table: wms.wms_vas_orders
type VASOrder struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID  `gorm:"type:uuid;not null"`
	VASNo            string     `gorm:"type:varchar(50);not null"`
	ReferenceType    *string    `gorm:"type:varchar(50)"`
	ReferenceID      *uuid.UUID `gorm:"type:uuid"`
	OutboundHeaderID *uuid.UUID `gorm:"type:uuid"`
	Status           VASStatus  `gorm:"type:smallint;not null;default:0"`
	CreatedBy        *uuid.UUID `gorm:"type:uuid"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`
	CompletedAt      *time.Time `gorm:"type:timestamptz"`

	Tasks []VASTask `gorm:"foreignKey:VASOrderID"`
}

func (VASOrder) TableName() string { return "wms.wms_vas_orders" }

// VASTask represents an individual execution activity within a VASOrder.
// Table: wms.wms_vas_tasks
type VASTask struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID  `gorm:"type:uuid;not null"`
	VASOrderID       uuid.UUID  `gorm:"type:uuid;not null"`
	TaskID           uuid.UUID  `gorm:"type:uuid;not null"` // Central orchestration task ID
	ActivityType     string     `gorm:"type:varchar(50);not null"`
	ProductID        uuid.UUID  `gorm:"type:uuid;not null"`
	Qty              float64    `gorm:"type:float;not null"`
	WorkstationBinID *uuid.UUID `gorm:"type:uuid"`
	Status           VASStatus  `gorm:"type:smallint;not null;default:0"`
	CreatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt        time.Time  `gorm:"type:timestamptz;default:now()"`

	Materials []VASMaterial `gorm:"foreignKey:VASTaskID"`
}

func (VASTask) TableName() string { return "wms.wms_vas_tasks" }

// VASMaterial tracks component consumption during a VASTask execution.
// Table: wms.wms_vas_materials
type VASMaterial struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	VASTaskID   uuid.UUID `gorm:"type:uuid;not null"`
	ProductID   uuid.UUID `gorm:"type:uuid;not null"`
	QtyConsumed float64   `gorm:"type:float;not null"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (VASMaterial) TableName() string { return "wms.wms_vas_materials" }
