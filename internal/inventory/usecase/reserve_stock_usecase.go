package usecase

import (
	"context"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/service"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// ReserveStockInput is the command input for stock reservation.
type ReserveStockInput struct {
	WarehouseID   string
	SKU           string
	Quantity      float64
	Strategy      string // "FEFO", "FIFO", "LIFO"
	ReferenceType string
	ReferenceID   string
}

// ReserveStockOutput holds the result of a successful reservation.
type ReserveStockOutput struct {
	ReservationIDs []string
	MovementIDs    []string
	TotalReserved  float64
}

// ReserveStockUseCase orchestrates the reservation-first stock allocation flow.
type ReserveStockUseCase struct {
	allocationSvc  *service.AllocationService
	validationSvc  *service.ValidationService
}

// NewReserveStockUseCase creates a new ReserveStockUseCase.
func NewReserveStockUseCase(
	allocationSvc *service.AllocationService,
	validationSvc *service.ValidationService,
) *ReserveStockUseCase {
	return &ReserveStockUseCase{
		allocationSvc: allocationSvc,
		validationSvc: validationSvc,
	}
}

// Execute runs the reservation use case.
func (uc *ReserveStockUseCase) Execute(ctx context.Context, input ReserveStockInput) (*ReserveStockOutput, error) {
	strategy := domain.StrategyFEFO
	switch input.Strategy {
	case "FIFO":
		strategy = domain.StrategyFIFO
	case "LIFO":
		strategy = domain.StrategyLIFO
	}

	// Pre-check availability (non-locking read for fast failure).
	if err := uc.validationSvc.ValidateStockAvailability(
		ctx, input.WarehouseID, input.SKU, input.Quantity, strategy,
	); err != nil {
		return nil, err
	}

	result, err := uc.allocationSvc.Reserve(ctx, service.AllocationRequest{
		WarehouseID:   input.WarehouseID,
		SKU:           input.SKU,
		Quantity:      input.Quantity,
		Strategy:      strategy,
		ReferenceType: input.ReferenceType,
		ReferenceID:   input.ReferenceID,
		CreatedBy:     shared.UserIDFrom(ctx),
	})
	if err != nil {
		return nil, err
	}

	out := &ReserveStockOutput{TotalReserved: input.Quantity}
	for _, r := range result.Reservations {
		out.ReservationIDs = append(out.ReservationIDs, r.ID)
	}
	for _, m := range result.Movements {
		out.MovementIDs = append(out.MovementIDs, m.ID)
	}
	return out, nil
}
