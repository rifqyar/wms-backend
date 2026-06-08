package domain

import (
	"time"

	"github.com/google/uuid"
)

// InventoryAdjustment represents a header for stock adjustments.
// Table: inventory.inv_inventory_adjustments
type InventoryAdjustment struct {
	ID               uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         uuid.UUID        `gorm:"type:uuid;not null"`
	WarehouseID      uuid.UUID        `gorm:"type:uuid;not null"`
	AdjustmentNo     string           `gorm:"type:varchar(50);not null"`
	AdjustmentType   AdjustmentType   `gorm:"type:smallint;not null"`
	AdjustmentReason string           `gorm:"type:text"`
	AdjustmentStatus AdjustmentStatus `gorm:"type:smallint;not null;default:0"`
	CreatedBy        *uuid.UUID       `gorm:"type:uuid"`
	SubmittedBy      *uuid.UUID       `gorm:"type:uuid"`
	SubmittedAt      *time.Time       `gorm:"type:timestamptz"`
	ApprovedBy       *uuid.UUID       `gorm:"type:uuid"`
	ApprovedAt       *time.Time       `gorm:"type:timestamptz"`
	PostedBy         *uuid.UUID       `gorm:"type:uuid"`
	PostedAt         *time.Time       `gorm:"type:timestamptz"`
	CreatedAt        time.Time        `gorm:"type:timestamptz;default:now()"`
	UpdatedAt        time.Time        `gorm:"type:timestamptz;default:now()"`

	// Association
	Details []InventoryAdjustmentDetail `gorm:"foreignKey:AdjustmentID"`
}

func (InventoryAdjustment) TableName() string { return "inventory.inv_inventory_adjustments" }

// IsPending returns true if the adjustment is awaiting approval.
func (a *InventoryAdjustment) IsPending() bool {
	return a.AdjustmentStatus == AdjustmentStatusSubmitted
}

// Approve marks the adjustment as approved.
func (a *InventoryAdjustment) Approve(approverID uuid.UUID) {
	a.AdjustmentStatus = AdjustmentStatusApproved
	a.ApprovedBy = &approverID
	now := time.Now().UTC()
	a.ApprovedAt = &now
	a.UpdatedAt = now
}

// InventoryAdjustmentDetail is a single line in an adjustment.
// Table: inventory.inv_inventory_adjustment_details
type InventoryAdjustmentDetail struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null"`
	AdjustmentID  uuid.UUID  `gorm:"type:uuid;not null"`
	ProductID     uuid.UUID  `gorm:"type:uuid;not null"`
	BinLocationID uuid.UUID  `gorm:"type:uuid;not null"`
	BatchNo       string     `gorm:"type:varchar(50);default:''"`
	SerialNo      string     `gorm:"type:varchar(100);default:''"`
	QtyBefore     float64    `gorm:"type:numeric(18,4)"`
	QtyAfter      float64    `gorm:"type:numeric(18,4)"`
	QtyAdjustment float64    `gorm:"type:numeric(18,4)"`
	Remarks       string     `gorm:"type:text"`
}

func (InventoryAdjustmentDetail) TableName() string {
	return "inventory.inv_inventory_adjustment_details"
}
