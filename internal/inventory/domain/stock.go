// Package domain contains the Inventory aggregate roots.
// The inventory consistency engine is the most critical component of the WMS platform.
// All stock mutations MUST go through this domain layer.
package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// InventoryBalance is the derived state of stock at a specific location.
// This table uses a 7-column COMPOSITE PRIMARY KEY — there is NO single `id` column.
// All queries MUST use the full composite key.
//
// Table: inventory.inv_inventory_balance
// PK: (tenant_id, warehouse_id, product_id, bin_location_id, inventory_status, batch_no, serial_no)
type InventoryBalance struct {
	TenantID        uuid.UUID       `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID     uuid.UUID       `gorm:"type:uuid;not null;primaryKey"`
	ProductID       uuid.UUID       `gorm:"type:uuid;not null;primaryKey"`
	BinLocationID   uuid.UUID       `gorm:"type:uuid;not null;primaryKey"`
	InventoryStatus InventoryStatus `gorm:"type:smallint;not null;default:1;primaryKey"`
	BatchNo         string          `gorm:"type:varchar(50);primaryKey"`
	SerialNo        string          `gorm:"type:varchar(100);primaryKey"`
	OwnerID         *uuid.UUID      `gorm:"type:uuid"`
	QtyOnHand       float64         `gorm:"type:numeric(18,4);not null;default:0"`
	QtyAllocated    float64         `gorm:"type:numeric(18,4);not null;default:0"`
	QtyAvailable    float64         `gorm:"type:numeric(18,4);not null;default:0"`
	ExpiryDate      *time.Time      `gorm:"type:date"`
	UpdatedAt       time.Time       `gorm:"type:timestamptz;not null;default:now()"`
}

// TableName sets the schema-qualified GORM table name.
func (InventoryBalance) TableName() string { return "inventory.inv_inventory_balance" }

// CanAllocate checks if the requested quantity can be allocated from available stock.
// Thread-safe when called after SELECT FOR UPDATE on the composite key.
func (b *InventoryBalance) CanAllocate(qty float64) bool {
	return b.QtyAvailable >= qty && b.InventoryStatus.IsAvailable()
}

// Reserve moves qty from available → allocated.
// Must be called within a transaction after SELECT FOR UPDATE.
func (b *InventoryBalance) Reserve(qty float64) error {
	if qty <= 0 {
		return shared.ErrInvalidQuantity
	}
	if b.QtyAvailable < qty {
		return shared.ErrInsufficientStock
	}
	b.QtyAvailable -= qty
	b.QtyAllocated += qty
	b.UpdatedAt = shared.NowUTC()
	return nil
}

// ReleaseAllocation moves qty from allocated → available.
func (b *InventoryBalance) ReleaseAllocation(qty float64) error {
	if qty <= 0 {
		return shared.ErrInvalidQuantity
	}
	if b.QtyAllocated < qty {
		return shared.ErrInvalidQuantity
	}
	b.QtyAllocated -= qty
	b.QtyAvailable += qty
	b.UpdatedAt = shared.NowUTC()
	return nil
}

// Consume removes qty from allocated and on-hand (goods physically picked/shipped).
func (b *InventoryBalance) Consume(qty float64) error {
	if qty <= 0 {
		return shared.ErrInvalidQuantity
	}
	if b.QtyAllocated < qty {
		return shared.ErrInvalidQuantity
	}
	b.QtyAllocated -= qty
	b.QtyOnHand -= qty
	b.UpdatedAt = shared.NowUTC()
	return nil
}

// Receive adds qty to on-hand and available (goods received at warehouse).
func (b *InventoryBalance) Receive(qty float64) {
	b.QtyOnHand += qty
	b.QtyAvailable += qty
	b.UpdatedAt = shared.NowUTC()
}

// AdjustQty forcibly increments or decrements on-hand and available quantities.
func (b *InventoryBalance) AdjustQty(qty float64) error {
	if b.QtyAvailable+qty < 0 {
		return shared.ErrInsufficientStock
	}
	b.QtyOnHand += qty
	b.QtyAvailable += qty
	b.UpdatedAt = shared.NowUTC()
	return nil
}

// IsExpired returns true if the stock's expiry date has passed.
func (b *InventoryBalance) IsExpired() bool {
	if b.ExpiryDate == nil {
		return false
	}
	return shared.NowUTC().After(*b.ExpiryDate)
}

// InventoryStatusRecord is a lookup table for inventory status labels.
// Table: inventory.inv_inventory_statuses
type InventoryStatusRecord struct {
	ID          int16     `gorm:"type:smallint;primaryKey"`
	StatusCode  string    `gorm:"type:varchar(30);not null;uniqueIndex"`
	StatusName  string    `gorm:"type:varchar(50);not null"`
	IsAvailable bool      `gorm:"default:true"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (InventoryStatusRecord) TableName() string { return "inventory.inv_inventory_statuses" }
