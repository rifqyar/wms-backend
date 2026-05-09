// Package service contains the inventory domain service layer.
// The allocation service coordinates the reservation-first stock allocation engine.
package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// AllocationRequest is the input for a stock reservation request.
type AllocationRequest struct {
	WarehouseID   string
	SKU           string
	Quantity      float64
	Strategy      domain.AllocationStrategy
	ReferenceType string
	ReferenceID   string
	ReservationTTL int64 // seconds; 0 = no expiry
	CreatedBy     shared.UserID
}

// AllocationResult contains the reserved stock records.
type AllocationResult struct {
	Reservations []*domain.Reservation
	Movements    []*domain.Movement
}

// AllocationService implements the reservation-first inventory allocation engine.
// It is concurrency-safe: each stock row is locked with SELECT FOR UPDATE before mutation.
type AllocationService struct {
	stockRepo       repository.StockRepository
	reservationRepo repository.ReservationRepository
	movementRepo    repository.MovementRepository
	txManager       transaction.Manager
	log             *zap.Logger
}

// NewAllocationService creates a new AllocationService.
func NewAllocationService(
	stockRepo repository.StockRepository,
	reservationRepo repository.ReservationRepository,
	movementRepo repository.MovementRepository,
	txManager transaction.Manager,
	log *zap.Logger,
) *AllocationService {
	return &AllocationService{
		stockRepo:       stockRepo,
		reservationRepo: reservationRepo,
		movementRepo:    movementRepo,
		txManager:       txManager,
		log:             log,
	}
}

// Reserve executes a reservation-first stock allocation.
//
// Flow:
//  1. Find available stock records ordered by strategy (FEFO/FIFO).
//  2. Lock each record with SELECT FOR UPDATE.
//  3. Call stock.Reserve() to move qty from available → reserved.
//  4. Append an immutable movement ledger entry.
//  5. Create a Reservation record.
//  6. Commit everything atomically.
func (s *AllocationService) Reserve(ctx context.Context, req AllocationRequest) (*AllocationResult, error) {
	tenantID := shared.MustTenantID(ctx)
	warehouseID := shared.WarehouseID(req.WarehouseID)

	var result AllocationResult

	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// 1. Find available stock ordered by strategy.
		stocks, err := s.stockRepo.FindAvailableBySKU(txCtx, req.WarehouseID, req.SKU, req.Strategy)
		if err != nil {
			return err
		}

		remaining := req.Quantity
		for _, stock := range stocks {
			if remaining <= 0 {
				break
			}

			// 2. Lock the row exclusively.
			locked, err := s.stockRepo.FindForUpdateByID(txCtx, stock.ID.String())
			if err != nil {
				return fmt.Errorf("lock stock %s: %w", stock.ID, err)
			}

			// 3. Calculate qty to take from this stock record.
			allocQty := min(locked.QtyAvailable, remaining)

			// 4. Apply domain logic — moves qty available → reserved.
			balanceBefore := locked.QtyAvailable
			if err := locked.Reserve(allocQty); err != nil {
				return apperr.ErrInventoryConflict(err.Error())
			}

			// 5. Persist updated stock (optimistic lock version check).
			if err := s.stockRepo.Update(txCtx, locked); err != nil {
				return err
			}

			// 6. Append movement ledger entry.
			movement := domain.NewMovement(
				tenantID, warehouseID, locked,
				domain.MovementReservation, domain.DirectionOut,
				allocQty, balanceBefore, locked.QtyAvailable,
				req.ReferenceType, req.ReferenceID, "stock reservation", "",
				req.CreatedBy,
			)
			if err := s.movementRepo.Append(txCtx, movement); err != nil {
				return err
			}
			result.Movements = append(result.Movements, movement)

			// 7. Create reservation record.
			reservation := domain.NewReservation(
				tenantID, warehouseID, locked,
				allocQty, req.ReferenceType, req.ReferenceID,
				0, req.CreatedBy,
			)
			if err := s.reservationRepo.Save(txCtx, reservation); err != nil {
				return err
			}
			result.Reservations = append(result.Reservations, reservation)

			remaining -= allocQty
		}

		// 8. Validate that the full quantity was reserved.
		if remaining > 0 {
			return apperr.ErrInventoryConflict(
				fmt.Sprintf("insufficient stock: requested %.4f %s, unfulfilled %.4f",
					req.Quantity, req.SKU, remaining))
		}

		return nil
	})

	if err != nil {
		s.log.Error("stock reservation failed",
			zap.String("sku", req.SKU),
			zap.Float64("qty", req.Quantity),
			zap.Error(err),
		)
		return nil, err
	}

	s.log.Info("stock reserved",
		zap.String("sku", req.SKU),
		zap.Float64("qty", req.Quantity),
		zap.Int("reservations", len(result.Reservations)),
	)
	return &result, nil
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
