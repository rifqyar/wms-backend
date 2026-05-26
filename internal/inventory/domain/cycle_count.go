package domain

import (
	"time"

	"github.com/google/uuid"
)

// CycleCount represents a physical inventory count header.
// Table: inventory.inv_cycle_counts
type CycleCount struct {
	ID                uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID          uuid.UUID        `gorm:"type:uuid;not null"`
	WarehouseID       uuid.UUID        `gorm:"type:uuid;not null"`
	CycleCountNo      string           `gorm:"type:varchar(50);not null"`
	CountStatus       CycleCountStatus `gorm:"type:smallint;not null;default:0"`
	CountType         string           `gorm:"type:varchar(20);not null;default:'CYCLE'" json:"count_type"`
	ABCClass          string           `gorm:"type:varchar(1)" json:"abc_class,omitempty"`
	FrequencyDays     int              `gorm:"type:int" json:"frequency_days,omitempty"`
	NextCountDue      *time.Time       `gorm:"type:date" json:"next_count_due,omitempty"`
	BlindCount        bool             `gorm:"not null;default:true" json:"blind_count"`
	VarianceTolerance float64          `gorm:"type:numeric(18,4);not null;default:0" json:"variance_tolerance"`
	ScheduledDate     *time.Time       `gorm:"type:date"`
	CountedBy         *uuid.UUID       `gorm:"type:uuid"`
	ApprovedBy        *uuid.UUID       `gorm:"type:uuid"`
	ReleasedAt        *time.Time       `gorm:"type:timestamptz" json:"released_at,omitempty"`
	ApprovedAt        *time.Time       `gorm:"type:timestamptz" json:"approved_at,omitempty"`
	PostedAt          *time.Time       `gorm:"type:timestamptz" json:"posted_at,omitempty"`
	CreatedBy         *uuid.UUID       `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt         time.Time        `gorm:"type:timestamptz;default:now()"`
	UpdatedAt         time.Time        `gorm:"type:timestamptz;default:now()" json:"updated_at"`

	Details []CycleCountDetail `gorm:"foreignKey:CycleCountID"`
}

func (CycleCount) TableName() string { return "inventory.inv_cycle_counts" }

// CycleCountDetail is a single line in a cycle count.
// Table: inventory.inv_cycle_count_details
type CycleCountDetail struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID       `gorm:"type:uuid;not null"`
	CycleCountID    uuid.UUID       `gorm:"type:uuid;not null"`
	ProductID       uuid.UUID       `gorm:"type:uuid;not null"`
	BinLocationID   uuid.UUID       `gorm:"type:uuid;not null"`
	BatchNo         string          `gorm:"type:varchar(50);not null;default:''" json:"batch_no"`
	SerialNo        string          `gorm:"type:varchar(100);not null;default:''" json:"serial_no"`
	InventoryStatus InventoryStatus `gorm:"type:smallint;not null;default:1" json:"inventory_status"`
	ExpectedQty     float64         `gorm:"type:numeric(18,4)"`
	CountedQty      float64         `gorm:"type:numeric(18,4)"`
	VarianceQty     float64         `gorm:"type:numeric(18,4)"`
	CountSequence   int             `gorm:"not null;default:1" json:"count_sequence"`
	FirstCountQty   *float64        `gorm:"type:numeric(18,4)" json:"first_count_qty,omitempty"`
	VarianceReason  string          `gorm:"type:text" json:"variance_reason,omitempty"`
	CountedBy       *uuid.UUID      `gorm:"type:uuid" json:"counted_by,omitempty"`
	CountedAt       *time.Time      `gorm:"type:timestamptz" json:"counted_at,omitempty"`
}

func (CycleCountDetail) TableName() string { return "inventory.inv_cycle_count_details" }
