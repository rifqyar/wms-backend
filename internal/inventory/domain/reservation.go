package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// ReservationStatus tracks the lifecycle of a stock reservation.
type ReservationStatus string

const (
	ReservationPending   ReservationStatus = "pending"
	ReservationConfirmed ReservationStatus = "confirmed"
	ReservationAllocated ReservationStatus = "allocated"
	ReservationReleased  ReservationStatus = "released"
	ReservationExpired   ReservationStatus = "expired"
	ReservationCancelled ReservationStatus = "cancelled"
)

// Reservation represents a hold on stock for a specific order or task.
// Reservations are created BEFORE physical allocation to guarantee stock
// availability and prevent overselling (reservation-first strategy).
type Reservation struct {
	ID            string            `gorm:"type:uuid;primaryKey"`
	TenantID      shared.TenantID   `gorm:"type:uuid;not null;index"`
	WarehouseID   shared.WarehouseID `gorm:"type:uuid;not null;index"`
	StockID       string            `gorm:"type:uuid;not null;index"`
	SKU           string            `gorm:"type:varchar(100);not null"`
	ProductID     string            `gorm:"type:uuid;not null"`
	LocationID    string            `gorm:"type:uuid"`
	LotNumber     string            `gorm:"type:varchar(100)"`
	Quantity      float64           `gorm:"type:decimal(18,6);not null"`
	UOM           string            `gorm:"type:varchar(20);not null"`
	Status        ReservationStatus `gorm:"type:varchar(20);default:'pending';index"`
	ReferenceType string            `gorm:"type:varchar(50)"` // "order", "task"
	ReferenceID   string            `gorm:"type:uuid;index"`
	ExpiresAt     *time.Time        `gorm:"index"`
	ConfirmedAt   *time.Time
	AllocatedAt   *time.Time
	ReleasedAt    *time.Time
	CreatedBy     shared.UserID     `gorm:"type:uuid"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// TableName sets the GORM table name.
func (Reservation) TableName() string { return "inv_reservations" }

// NewReservation creates a new pending reservation.
func NewReservation(
	tenantID shared.TenantID,
	warehouseID shared.WarehouseID,
	stock *Stock,
	qty float64,
	referenceType, referenceID string,
	ttl time.Duration,
	createdBy shared.UserID,
) *Reservation {
	var expiresAt *time.Time
	if ttl > 0 {
		t := time.Now().UTC().Add(ttl)
		expiresAt = &t
	}
	return &Reservation{
		ID:            uuid.NewString(),
		TenantID:      tenantID,
		WarehouseID:   warehouseID,
		StockID:       stock.ID.String(),
		SKU:           stock.SKU,
		ProductID:     stock.ProductID,
		LocationID:    stock.LocationID,
		LotNumber:     stock.LotNumber,
		Quantity:      qty,
		UOM:           stock.UOM,
		Status:        ReservationPending,
		ReferenceType: referenceType,
		ReferenceID:   referenceID,
		ExpiresAt:     expiresAt,
		CreatedBy:     createdBy,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
}

// IsExpired returns true if the reservation has passed its TTL.
func (r *Reservation) IsExpired() bool {
	if r.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*r.ExpiresAt)
}

// IsActive returns true if the reservation can still be fulfilled.
func (r *Reservation) IsActive() bool {
	return (r.Status == ReservationPending || r.Status == ReservationConfirmed) && !r.IsExpired()
}

// BalanceProjection is the CQRS read model for inventory availability.
// Updated asynchronously by the projection worker.
type BalanceProjection struct {
	ID           string            `gorm:"type:uuid;primaryKey"`
	TenantID     shared.TenantID   `gorm:"type:uuid;not null;index"`
	WarehouseID  shared.WarehouseID `gorm:"type:uuid;not null;index"`
	SKU          string            `gorm:"type:varchar(100);not null;index"`
	ProductID    string            `gorm:"type:uuid;not null"`
	LocationID   string            `gorm:"type:uuid"`
	LotNumber    string            `gorm:"type:varchar(100)"`
	QtyOnHand    float64           `gorm:"type:decimal(18,6)"`
	QtyAvailable float64           `gorm:"type:decimal(18,6)"`
	QtyReserved  float64           `gorm:"type:decimal(18,6)"`
	QtyAllocated float64           `gorm:"type:decimal(18,6)"`
	UOM          string            `gorm:"type:varchar(20)"`
	LastMovementID string          `gorm:"type:uuid"`
	ProjectedAt  time.Time
	UpdatedAt    time.Time
}

// TableName sets the GORM table name.
func (BalanceProjection) TableName() string { return "inv_balance_projections" }
