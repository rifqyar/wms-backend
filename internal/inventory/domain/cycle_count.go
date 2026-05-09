package domain

import (
	"time"

	"github.com/google/uuid"
)

// CycleCount represents a physical inventory count header.
// Table: inventory.inv_cycle_counts
type CycleCount struct {
	ID            uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID        `gorm:"type:uuid;not null"`
	WarehouseID   uuid.UUID        `gorm:"type:uuid;not null"`
	CycleCountNo  string           `gorm:"type:varchar(50);not null"`
	CountStatus   CycleCountStatus `gorm:"type:smallint;not null;default:0"`
	ScheduledDate *time.Time       `gorm:"type:date"`
	CountedBy     *uuid.UUID       `gorm:"type:uuid"`
	ApprovedBy    *uuid.UUID       `gorm:"type:uuid"`
	CreatedAt     time.Time        `gorm:"type:timestamptz;default:now()"`

	Details []CycleCountDetail `gorm:"foreignKey:CycleCountID"`
}

func (CycleCount) TableName() string { return "inventory.inv_cycle_counts" }

// CycleCountDetail is a single line in a cycle count.
// Table: inventory.inv_cycle_count_details
type CycleCountDetail struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	CycleCountID  uuid.UUID `gorm:"type:uuid;not null"`
	ProductID     uuid.UUID `gorm:"type:uuid;not null"`
	BinLocationID uuid.UUID `gorm:"type:uuid;not null"`
	ExpectedQty   float64   `gorm:"type:numeric(18,4)"`
	CountedQty    float64   `gorm:"type:numeric(18,4)"`
	VarianceQty   float64   `gorm:"type:numeric(18,4)"`
}

func (CycleCountDetail) TableName() string { return "inventory.inv_cycle_count_details" }
