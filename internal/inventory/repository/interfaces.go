// Package repository defines all inventory persistence interfaces.
package repository

import (
	"context"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

// StockRepository defines the persistence contract for Stock aggregates.
// All write operations MUST be called within a transaction.
type StockRepository interface {
	// FindByID retrieves a stock record by ID within the tenant scope.
	FindByID(ctx context.Context, stockID string) (*domain.Stock, error)
	// FindForUpdateByID acquires a pessimistic row lock (SELECT FOR UPDATE).
	// MUST be called within a database transaction.
	FindForUpdateByID(ctx context.Context, stockID string) (*domain.Stock, error)
	// FindAvailableBySKU returns available stock records for a SKU, ordered by strategy.
	// Uses FEFO (expiry_date ASC) or FIFO (received_at ASC).
	FindAvailableBySKU(ctx context.Context, warehouseID, sku string, strategy domain.AllocationStrategy) ([]*domain.Stock, error)
	// Save persists a new stock record.
	Save(ctx context.Context, stock *domain.Stock) error
	// Update persists changes to a stock record.
	// Uses optimistic locking — fails if version has changed since read.
	Update(ctx context.Context, stock *domain.Stock) error
	// GetBalance returns aggregated balance quantities for a SKU in a warehouse.
	GetBalance(ctx context.Context, warehouseID, sku string) (*domain.BalanceProjection, error)
}

// MovementRepository defines the persistence contract for the immutable movement ledger.
type MovementRepository interface {
	// Append inserts a new movement record. Never updates or deletes.
	Append(ctx context.Context, movement *domain.Movement) error
	// AppendBatch inserts multiple movement records atomically.
	AppendBatch(ctx context.Context, movements []*domain.Movement) error
	// FindBySKU retrieves movement history for a SKU with pagination.
	FindBySKU(ctx context.Context, warehouseID, sku string, limit, offset int) ([]*domain.Movement, int64, error)
	// FindByReference retrieves movements linked to a specific order or task.
	FindByReference(ctx context.Context, referenceType, referenceID string) ([]*domain.Movement, error)
}

// ReservationRepository defines the persistence contract for Reservations.
type ReservationRepository interface {
	// Save persists a new reservation.
	Save(ctx context.Context, reservation *domain.Reservation) error
	// FindByID retrieves a reservation by ID.
	FindByID(ctx context.Context, reservationID string) (*domain.Reservation, error)
	// FindByReference retrieves all reservations for a given order/task.
	FindByReference(ctx context.Context, referenceType, referenceID string) ([]*domain.Reservation, error)
	// Update persists state changes to a reservation.
	Update(ctx context.Context, reservation *domain.Reservation) error
	// FetchExpired returns active reservations past their expiry time (for cleanup worker).
	FetchExpired(ctx context.Context, limit int) ([]*domain.Reservation, error)
}
