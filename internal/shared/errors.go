// Package shared domain errors (inventory-specific sentinel errors).
package shared

import "errors"

// Inventory consistency sentinel errors used by the stock aggregate.
var (
	ErrInsufficientStock = errors.New("insufficient stock for the requested operation")
	ErrInvalidQuantity   = errors.New("quantity is invalid for the requested operation")
	ErrStockLocked       = errors.New("stock record is locked by another transaction")
)
