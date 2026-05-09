// Package shared provides common domain types used across all WMS modules.
// These types enforce tenant and warehouse isolation at the type system level.
package shared

import (
	"time"

	"github.com/google/uuid"
)

// ---- Value Objects -----------------------------------------------------

// TenantID is a strongly-typed tenant identifier.
type TenantID string

func (t TenantID) String() string  { return string(t) }
func (t TenantID) IsZero() bool    { return t == "" }

// WarehouseID is a strongly-typed warehouse identifier.
type WarehouseID string

func (w WarehouseID) String() string { return string(w) }
func (w WarehouseID) IsZero() bool   { return w == "" }

// UserID is a strongly-typed user identifier.
type UserID string

func (u UserID) String() string { return string(u) }

// AggregateID is a strongly-typed aggregate root identifier.
type AggregateID string

func NewAggregateID() AggregateID {
	return AggregateID(uuid.NewString())
}

func (a AggregateID) String() string { return string(a) }
func (a AggregateID) IsZero() bool   { return a == "" }

// ---- Base Aggregate ----------------------------------------------------

// BaseAggregate provides common fields for all aggregate roots.
// Embeds this in every domain aggregate to get automatic tenant scoping,
// versioning for optimistic locking, and audit timestamps.
type BaseAggregate struct {
	ID          AggregateID `gorm:"type:uuid;primaryKey"`
	TenantID    TenantID    `gorm:"type:uuid;not null;index"`
	WarehouseID WarehouseID `gorm:"type:uuid;index"`
	Version     int64       `gorm:"default:1"` // Optimistic locking version
	CreatedBy   UserID      `gorm:"type:uuid"`
	UpdatedBy   UserID      `gorm:"type:uuid"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index"` // Soft delete support
}

// NewBaseAggregate creates a BaseAggregate with a new UUID and the given tenant scope.
func NewBaseAggregate(tenantID TenantID, warehouseID WarehouseID, createdBy UserID) BaseAggregate {
	return BaseAggregate{
		ID:          NewAggregateID(),
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		Version:     1,
		CreatedBy:   createdBy,
		UpdatedBy:   createdBy,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

// BumpVersion increments the optimistic lock version.
func (b *BaseAggregate) BumpVersion() {
	b.Version++
	b.UpdatedAt = time.Now().UTC()
}

// ---- Money Value Object ------------------------------------------------

// Money represents a monetary amount with currency.
type Money struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"` // ISO 4217, e.g. "USD", "IDR"
}

// ---- Quantity Value Object ---------------------------------------------

// Quantity represents a measurable amount with a unit of measure.
type Quantity struct {
	Value float64 `json:"value"`
	UOM   string  `json:"uom"` // e.g. "PCS", "KG", "LITER", "M2"
}

// Add returns the sum of two quantities (same UOM required).
func (q Quantity) Add(other Quantity) Quantity {
	return Quantity{Value: q.Value + other.Value, UOM: q.UOM}
}

// Sub returns the difference. Caller must validate non-negative results.
func (q Quantity) Sub(other Quantity) Quantity {
	return Quantity{Value: q.Value - other.Value, UOM: q.UOM}
}

func (q Quantity) IsZero() bool     { return q.Value == 0 }
func (q Quantity) IsNegative() bool { return q.Value < 0 }

// ---- Address Value Object ----------------------------------------------

// Address represents a physical address used in shipments and warehouse locations.
type Address struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"` // ISO 3166-1 alpha-2
}
