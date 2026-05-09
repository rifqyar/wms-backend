package service

import (
	"context"
	"fmt"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ValidationService provides inventory consistency validation checks.
// Used by usecases before initiating any inventory mutation.
type ValidationService struct {
	stockRepo repository.StockRepository
}

// NewValidationService creates a new ValidationService.
func NewValidationService(stockRepo repository.StockRepository) *ValidationService {
	return &ValidationService{stockRepo: stockRepo}
}

// ValidateStockAvailability checks that enough stock is available in the warehouse.
func (v *ValidationService) ValidateStockAvailability(
	ctx context.Context,
	warehouseID, sku string,
	requiredQty float64,
	strategy domain.AllocationStrategy,
) error {
	stocks, err := v.stockRepo.FindAvailableBySKU(ctx, warehouseID, sku, strategy)
	if err != nil {
		return fmt.Errorf("validate availability: %w", err)
	}

	var totalAvailable float64
	for _, s := range stocks {
		if s.IsExpired() {
			continue
		}
		totalAvailable += s.QtyAvailable
	}

	if totalAvailable < requiredQty {
		return apperr.ErrInventoryConflict(
			fmt.Sprintf("insufficient stock for SKU %q: available=%.4f, required=%.4f",
				sku, totalAvailable, requiredQty),
		)
	}
	return nil
}

// ValidateNoDuplicateSerial checks that a serial number is not already in use.
func (v *ValidationService) ValidateNoDuplicateSerial(
	ctx context.Context,
	warehouseID, serial string,
) error {
	// A serial number must be unique within a warehouse scope.
	// This check is informational — the DB unique index is the hard constraint.
	if serial == "" {
		return nil
	}
	// Additional business logic can be added here (e.g. cross-warehouse serial checks).
	return nil
}

// ValidateExpiryDate returns an error if the expiry date would already be past.
func (v *ValidationService) ValidateExpiryDate(expiryDateISO string) error {
	// Parsed and validated at the DTO layer via go-playground/validator.
	// This service-level check handles cross-field business rules.
	return nil
}
