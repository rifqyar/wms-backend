// Package event defines inventory domain events.
package event

import "github.com/rifqyar/wms-backend/internal/shared/event"

// ---- Stock Reserved Event ----------------------------------------------

const EventTypeStockReserved = "inventory.stock_reserved"

// StockReservedPayload carries data about a stock reservation.
type StockReservedPayload struct {
	ReservationID string  `json:"reservation_id"`
	StockID       string  `json:"stock_id"`
	SKU           string  `json:"sku"`
	ProductID     string  `json:"product_id"`
	WarehouseID   string  `json:"warehouse_id"`
	LocationID    string  `json:"location_id"`
	LotNumber     string  `json:"lot_number,omitempty"`
	Quantity      float64 `json:"quantity"`
	UOM           string  `json:"uom"`
	ReferenceType string  `json:"reference_type"`
	ReferenceID   string  `json:"reference_id"`
}

// StockReserved is emitted when stock is successfully reserved.
type StockReserved struct {
	event.BaseEvent
	Payload StockReservedPayload
}

// NewStockReserved creates a new StockReserved domain event.
func NewStockReserved(
	reservationID, stockID, sku, productID, warehouseID, locationID, lotNumber string,
	qty float64, uom, referenceType, referenceID string,
	meta event.Metadata,
) *StockReserved {
	base := event.NewBaseEvent(EventTypeStockReserved, "Reservation", reservationID, meta)
	return &StockReserved{
		BaseEvent: base,
		Payload: StockReservedPayload{
			ReservationID: reservationID,
			StockID:       stockID,
			SKU:           sku,
			ProductID:     productID,
			WarehouseID:   warehouseID,
			LocationID:    locationID,
			LotNumber:     lotNumber,
			Quantity:      qty,
			UOM:           uom,
			ReferenceType: referenceType,
			ReferenceID:   referenceID,
		},
	}
}

// ---- Stock Moved Event -------------------------------------------------

const EventTypeStockMoved = "inventory.stock_moved"

// StockMovedPayload carries data about an inventory movement.
type StockMovedPayload struct {
	MovementID    string  `json:"movement_id"`
	StockID       string  `json:"stock_id"`
	SKU           string  `json:"sku"`
	WarehouseID   string  `json:"warehouse_id"`
	MovementType  string  `json:"movement_type"`
	Direction     string  `json:"direction"`
	Quantity      float64 `json:"quantity"`
	BalanceBefore float64 `json:"balance_before"`
	BalanceAfter  float64 `json:"balance_after"`
	ReferenceType string  `json:"reference_type"`
	ReferenceID   string  `json:"reference_id"`
}

// StockMoved is emitted for every inventory movement ledger entry.
type StockMoved struct {
	event.BaseEvent
	Payload StockMovedPayload
}

// NewStockMoved creates a new StockMoved domain event.
func NewStockMoved(
	movementID, stockID, sku, warehouseID, movType, direction string,
	qty, balBefore, balAfter float64,
	referenceType, referenceID string,
	meta event.Metadata,
) *StockMoved {
	base := event.NewBaseEvent(EventTypeStockMoved, "Movement", movementID, meta)
	return &StockMoved{
		BaseEvent: base,
		Payload: StockMovedPayload{
			MovementID:    movementID,
			StockID:       stockID,
			SKU:           sku,
			WarehouseID:   warehouseID,
			MovementType:  movType,
			Direction:     direction,
			Quantity:      qty,
			BalanceBefore: balBefore,
			BalanceAfter:  balAfter,
			ReferenceType: referenceType,
			ReferenceID:   referenceID,
		},
	}
}
