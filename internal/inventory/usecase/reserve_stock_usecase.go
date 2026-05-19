// Package usecase implements the core inventory business logic.
package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	outbox "github.com/rifqyar/wms-backend/internal/infrastructure/messaging/outbox"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ReserveStockInput represents the request to reserve inventory.
type ReserveStockInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	ProductID     uuid.UUID
	Quantity      float64
	Strategy      inv_domain.InventoryStrategy
	ReferenceType inv_domain.ReferenceType
	ReferenceID   uuid.UUID
	UserID        *uuid.UUID
}

// ReserveStockOutput represents the result of the reservation.
type ReserveStockOutput struct {
	ReservationIDs []uuid.UUID
	TotalReserved  float64
}

type ReserveStockUseCase struct {
	uow             transaction.UnitOfWork
	stockRepo       repository.StockRepository
	resvRepo        repository.ReservationRepository
	moveRepo        repository.MovementRepository
	outboxRepo      *outbox.OutboxRepository
	productResolver ProductResolver
	log             *zap.Logger
}

type ProductResolver interface {
	FindProductByID(ctx context.Context, tenantID, productID uuid.UUID) (*master_domain.Product, error)
}

func NewReserveStockUseCase(
	uow transaction.UnitOfWork,
	stockRepo repository.StockRepository,
	resvRepo repository.ReservationRepository,
	moveRepo repository.MovementRepository,
	outboxRepo *outbox.OutboxRepository,
	productResolver ProductResolver,
	log *zap.Logger,
) *ReserveStockUseCase {
	return &ReserveStockUseCase{
		uow:             uow,
		stockRepo:       stockRepo,
		resvRepo:        resvRepo,
		moveRepo:        moveRepo,
		outboxRepo:      outboxRepo,
		productResolver: productResolver,
		log:             log,
	}
}

// Execute performs the stock reservation with pessimistic locking and event publishing.
func (uc *ReserveStockUseCase) Execute(ctx context.Context, input ReserveStockInput) (*ReserveStockOutput, error) {
	if input.Quantity <= 0 {
		return nil, apperr.ErrValidation("quantity must be greater than zero")
	}

	uom := uc.resolveProductUOM(ctx, input.TenantID, input.ProductID)
	var out ReserveStockOutput
	var reservedQty float64 = 0

	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		// 1. Find available stock using SKIP LOCKED to avoid blocking
		availableStocks, err := uc.stockRepo.FindAvailableByProduct(
			txCtx, input.TenantID, input.WarehouseID, input.ProductID, input.Strategy)
		if err != nil {
			return err
		}

		for _, stock := range availableStocks {
			if reservedQty >= input.Quantity {
				break
			}

			// 2. Acquire strict pessimistic lock on the specific stock line
			lockedStock, err := uc.stockRepo.FindForUpdate(
				txCtx, stock.TenantID, stock.WarehouseID, stock.ProductID, stock.BinLocationID,
				stock.InventoryStatus, stock.BatchNo, stock.SerialNo)
			if err != nil {
				continue // someone else grabbed it or it's gone
			}

			if !lockedStock.CanAllocate(0.0001) { // checking > 0
				continue
			}

			qtyToReserve := input.Quantity - reservedQty
			if lockedStock.QtyAvailable < qtyToReserve {
				qtyToReserve = lockedStock.QtyAvailable
			}

			// 3. Mutate Domain Model
			if err := lockedStock.Reserve(qtyToReserve); err != nil {
				return err
			}

			// 4. Update Balance
			if err := uc.stockRepo.Update(txCtx, lockedStock); err != nil {
				return err
			}

			// 5. Create Reservation Record
			reservation := &inv_domain.InventoryReservation{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				WarehouseID:        input.WarehouseID,
				ProductID:          input.ProductID,
				SourceBinID:        &lockedStock.BinLocationID,
				QtyReserved:        qtyToReserve,
				SourceDocumentType: inv_domain.SourceDocumentType(input.ReferenceType),
				SourceDocumentID:   input.ReferenceID,
				BatchNo:            lockedStock.BatchNo,
				SerialNo:           lockedStock.SerialNo,
				ExpiryDate:         lockedStock.ExpiryDate,
				CreatedBy:          input.UserID,
			}
			if err := uc.resvRepo.Save(txCtx, reservation); err != nil {
				return err
			}

			// 6. Create Ledger Movement
			movement := &inv_domain.InventoryMovement{
				ID:              uuid.New(),
				TenantID:        input.TenantID,
				WarehouseID:     input.WarehouseID,
				MovementNo:      "RSV-" + time.Now().UTC().Format("20060102150405") + "-" + uuid.NewString()[:8],
				MovementType:    inv_domain.MovementTypeReservation,
				Qty:             qtyToReserve,
				UOM:             uom,
				MovementDate:    time.Now(),
				ReferenceType:   input.ReferenceType,
				ReferenceID:     input.ReferenceID,
				ProductID:       input.ProductID,
				SourceBinID:     &lockedStock.BinLocationID,
				TargetBinID:     lockedStock.BinLocationID,
				InventoryStatus: lockedStock.InventoryStatus,
				BatchNo:         lockedStock.BatchNo,
				SerialNo:        lockedStock.SerialNo,
				CreatedBy:       input.UserID,
			}
			if err := uc.moveRepo.Append(txCtx, movement); err != nil {
				return err
			}

			reservedQty += qtyToReserve
			out.ReservationIDs = append(out.ReservationIDs, reservation.ID)
		}

		if reservedQty < input.Quantity {
			return apperr.ErrInsufficientStock // transaction rolls back here
		}

		// 7. Publish Domain Event (Outbox Pattern)
		eventPayload, _ := json.Marshal(map[string]any{
			"tenant_id":      input.TenantID,
			"warehouse_id":   input.WarehouseID,
			"product_id":     input.ProductID,
			"reserved_qty":   reservedQty,
			"reference_type": input.ReferenceType,
			"reference_id":   input.ReferenceID,
		})

		outboxEvent := &int_domain.IntegrationOutbox{
			ID:            uuid.New(),
			TenantID:      input.TenantID,
			AggregateType: "InventoryReservation",
			AggregateID:   input.ReferenceID, // usually the document causing reservation
			EventType:     "StockReservedEvent",
			EventPayload:  eventPayload,
		}
		if uc.outboxRepo == nil {
			return fmt.Errorf("inventory reservation outbox repository is not configured")
		}
		if err := uc.outboxRepo.Save(txCtx, outboxEvent); err != nil {
			return fmt.Errorf("create inventory reservation outbox event: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	out.TotalReserved = reservedQty
	return &out, nil
}

func (uc *ReserveStockUseCase) resolveProductUOM(ctx context.Context, tenantID, productID uuid.UUID) string {
	const fallbackUOM = "PCS"
	if uc.productResolver == nil {
		return fallbackUOM
	}
	product, err := uc.productResolver.FindProductByID(ctx, tenantID, productID)
	if err != nil || product.UOM == "" {
		if err != nil && uc.log != nil {
			uc.log.Warn("failed to resolve product UOM for reservation", zap.Error(err), zap.String("product_id", productID.String()))
		}
		return fallbackUOM
	}
	return product.UOM
}
