// Package domain contains the Inventory aggregate roots.
// The inventory consistency engine is the most critical component of the WMS platform.
// All stock mutations MUST go through this domain layer.
package domain

import (
	"time"

	"github.com/rifqyar/wms-backend/internal/shared"
)

// ---- Stock Strategy Enums ----------------------------------------------

type AllocationStrategy string
type TrackingType string
type StockStatus string
type MovementType string
type MovementDirection string

const (
	StrategyFEFO AllocationStrategy = "FEFO" // First Expired First Out
	StrategyFIFO AllocationStrategy = "FIFO" // First In First Out
	StrategyLIFO AllocationStrategy = "LIFO" // Last In First Out

	TrackingLot    TrackingType = "LOT"
	TrackingSerial TrackingType = "SERIAL"
	TrackingNone   TrackingType = "NONE"

	StockStatusAvailable  StockStatus = "available"
	StockStatusReserved   StockStatus = "reserved"
	StockStatusAllocated  StockStatus = "allocated"
	StockStatusOnHold     StockStatus = "on_hold"
	StockStatusDamaged    StockStatus = "damaged"
	StockStatusExpired    StockStatus = "expired"

	MovementInbound    MovementType = "inbound"
	MovementOutbound   MovementType = "outbound"
	MovementTransfer   MovementType = "transfer"
	MovementAdjustment MovementType = "adjustment"
	MovementReservation MovementType = "reservation"
	MovementRelease    MovementType = "release"
	MovementCount      MovementType = "cycle_count"

	DirectionIn  MovementDirection = "in"
	DirectionOut MovementDirection = "out"
)

// ---- Stock Aggregate ---------------------------------------------------

// Stock is the core inventory aggregate root.
// It represents a specific SKU in a specific location within a warehouse.
// All quantity mutations are concurrency-controlled at the database level.
type Stock struct {
	shared.BaseAggregate

	SKU             string             `gorm:"type:varchar(100);not null;index:idx_stock_lookup"`
	ProductID       string             `gorm:"type:uuid;not null;index"`
	LocationID      string             `gorm:"type:uuid;not null;index:idx_stock_lookup"`
	LotNumber       string             `gorm:"type:varchar(100);index"`
	SerialNumber    string             `gorm:"type:varchar(100);uniqueIndex,omitempty"`
	BatchNumber     string             `gorm:"type:varchar(100)"`
	TrackingType    TrackingType       `gorm:"type:varchar(20);default:'NONE'"`
	Status          StockStatus        `gorm:"type:varchar(20);default:'available';index"`
	Strategy        AllocationStrategy `gorm:"type:varchar(10);default:'FEFO'"`

	// Quantities — all stored as float64 to support partial units (e.g. 1.5 KG)
	QtyOnHand       float64 `gorm:"type:decimal(18,6);default:0"`
	QtyAvailable    float64 `gorm:"type:decimal(18,6);default:0"`
	QtyReserved     float64 `gorm:"type:decimal(18,6);default:0"`
	QtyAllocated    float64 `gorm:"type:decimal(18,6);default:0"`
	QtyDamaged      float64 `gorm:"type:decimal(18,6);default:0"`
	UOM             string  `gorm:"type:varchar(20);not null"`

	// Lot/Expiry tracking
	ExpiryDate      *time.Time
	ManufactureDate *time.Time
	ReceivedAt      time.Time

	// Supplier reference
	SupplierID  string `gorm:"type:uuid"`
	PurchaseRef string `gorm:"type:varchar(100)"`

	// Cost
	UnitCost float64 `gorm:"type:decimal(18,4)"`
	Currency string  `gorm:"type:varchar(3);default:'USD'"`
}

// TableName sets the GORM table name.
func (Stock) TableName() string { return "inv_stocks" }

// CanAllocate returns true if the requested quantity can be fulfilled
// from available stock. Thread-safe when called after SELECT FOR UPDATE.
func (s *Stock) CanAllocate(qty float64) bool {
	return s.QtyAvailable >= qty && s.Status == StockStatusAvailable
}

// Reserve moves qty from available → reserved.
// Returns an error if insufficient stock. Must be called within a transaction.
func (s *Stock) Reserve(qty float64) error {
	if qty <= 0 {
		return shared.ErrInvalidQuantity
	}
	if s.QtyAvailable < qty {
		return shared.ErrInsufficientStock
	}
	s.QtyAvailable -= qty
	s.QtyReserved += qty
	s.BumpVersion()
	return nil
}

// ReleaseReservation moves qty from reserved → available.
func (s *Stock) ReleaseReservation(qty float64) error {
	if s.QtyReserved < qty {
		return shared.ErrInvalidQuantity
	}
	s.QtyReserved -= qty
	s.QtyAvailable += qty
	s.BumpVersion()
	return nil
}

// Allocate moves qty from reserved → allocated (ready for picking).
func (s *Stock) Allocate(qty float64) error {
	if s.QtyReserved < qty {
		return shared.ErrInvalidQuantity
	}
	s.QtyReserved -= qty
	s.QtyAllocated += qty
	s.BumpVersion()
	return nil
}

// Consume removes qty from allocated (goods physically picked/shipped).
func (s *Stock) Consume(qty float64) error {
	if s.QtyAllocated < qty {
		return shared.ErrInvalidQuantity
	}
	s.QtyAllocated -= qty
	s.QtyOnHand -= qty
	s.BumpVersion()
	return nil
}

// Receive adds qty to on-hand and available (goods received at warehouse).
func (s *Stock) Receive(qty float64) {
	s.QtyOnHand += qty
	s.QtyAvailable += qty
	s.BumpVersion()
}

// IsExpired returns true if the stock's expiry date has passed.
func (s *Stock) IsExpired() bool {
	if s.ExpiryDate == nil {
		return false
	}
	return time.Now().UTC().After(*s.ExpiryDate)
}
