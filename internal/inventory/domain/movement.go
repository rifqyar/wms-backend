package domain

import (
	"time"

	"github.com/google/uuid"
)

// InventoryMovement is an append-only, immutable ledger record of every inventory mutation.
// NEVER update or delete movements — they are the immutable audit trail.
//
// Table: inventory.inv_inventory_movements
// PK: (id, created_at) — PARTITIONED BY RANGE(created_at)
// This table is time-partitioned. GORM must include created_at in the composite PK.
type InventoryMovement struct {
	ID              uuid.UUID       `gorm:"type:uuid;not null;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID       `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID       `gorm:"type:uuid;not null"`
	MovementNo      string          `gorm:"type:varchar(50);not null"`
	MovementType    MovementType    `gorm:"type:smallint;not null"`
	ReferenceType   ReferenceType   `gorm:"type:smallint;not null"`
	ReferenceID     uuid.UUID       `gorm:"type:uuid;not null"`
	ProductID       uuid.UUID       `gorm:"type:uuid;not null"`
	SourceBinID     *uuid.UUID      `gorm:"type:uuid"`
	TargetBinID     uuid.UUID       `gorm:"type:uuid"`
	InventoryStatus InventoryStatus `gorm:"type:smallint;not null;default:1"`
	BatchNo         string          `gorm:"type:varchar(50)"`
	SerialNo        string          `gorm:"type:varchar(100)"`
	Qty             float64         `gorm:"type:numeric(18,4);not null"`
	UOM             string          `gorm:"type:varchar(20);not null"`
	MovementDate    time.Time       `gorm:"type:timestamptz;not null"`
	CreatedBy       *uuid.UUID      `gorm:"type:uuid"`
	CreatedAt       time.Time       `gorm:"type:timestamptz;not null;primaryKey;default:now()"`
	// NO UpdatedAt — append-only, immutable ledger
}

// TableName sets the schema-qualified GORM table name.
func (InventoryMovement) TableName() string { return "inventory.inv_inventory_movements" }

// NewInventoryMovement constructs a new immutable movement ledger entry.
func NewInventoryMovement(
	tenantID, warehouseID, productID, referenceID uuid.UUID,
	movementNo string,
	movType MovementType,
	refType ReferenceType,
	sourceBinID *uuid.UUID,
	targetBinID uuid.UUID,
	status InventoryStatus,
	batchNo, serialNo string,
	qty float64,
	uom string,
	movementDate time.Time,
	createdBy *uuid.UUID,
) *InventoryMovement {
	now := time.Now().UTC()
	return &InventoryMovement{
		ID:              uuid.New(),
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		MovementNo:      movementNo,
		MovementType:    movType,
		ReferenceType:   refType,
		ReferenceID:     referenceID,
		ProductID:       productID,
		SourceBinID:     sourceBinID,
		TargetBinID:     targetBinID,
		InventoryStatus: status,
		BatchNo:         batchNo,
		SerialNo:        serialNo,
		Qty:             qty,
		UOM:             uom,
		MovementDate:    movementDate,
		CreatedBy:       createdBy,
		CreatedAt:       now,
	}
}
