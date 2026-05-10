package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
)

// CompensatingMovementInput defines the parameters for reverting a movement.
type CompensatingMovementInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	ReferenceType domain.ReferenceType
	ReferenceID   uuid.UUID
	Reason        string
	UserID        *uuid.UUID
}

type CompensateMovementUseCase struct {
	Uow          transaction.UnitOfWork
	StockRepo    repository.StockRepository
	MovementRepo repository.MovementRepository
	Log          *zap.Logger
}

func NewCompensateMovementUseCase(
	uow transaction.UnitOfWork,
	stockRepo repository.StockRepository,
	movementRepo repository.MovementRepository,
	log *zap.Logger,
) *CompensateMovementUseCase {
	return &CompensateMovementUseCase{
		Uow:          uow,
		StockRepo:    stockRepo,
		MovementRepo: movementRepo,
		Log:          log,
	}
}

func (uc *CompensateMovementUseCase) Execute(ctx context.Context, input CompensatingMovementInput) error {
	uc.Log.Info("Starting compensation for reference",
		zap.String("reference_id", input.ReferenceID.String()),
		zap.Int16("reference_type", int16(input.ReferenceType)),
	)

	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		// 1. Fetch all original movements for this reference
		movements, err := uc.MovementRepo.FindByReference(txCtx, input.TenantID, input.WarehouseID, input.ReferenceType, input.ReferenceID)
		if err != nil {
			return err
		}

		if len(movements) == 0 {
			uc.Log.Warn("No movements found for compensation")
			return nil // Nothing to compensate
		}

		// To prevent infinite loops or double compensation, we should check if compensation was already applied.
		// A simple check is if any of these movements is already a compensation type, or we sum the quantities.
		// For simplicity, we assume we revert all positive/negative flows exactly once.
		// We use MovementType = Adjustment (Compensation) for the reverse entries.

		var compensatingMovements []*domain.InventoryMovement

		for _, original := range movements {
			// Skip if this movement is already a compensation (to avoid cascading loops)
			if original.MovementNo == "COMPENSATION" {
				continue
			}

			// We need to reverse the stock impact.
			// The original movement had a `Qty`. If it was an Inbound (+), we must do a (-).
			// But the stock table needs to be updated appropriately.
			// Let's acquire a row lock on the specific stock balance.

			// Note: Movement logic typically determines (+) or (-) based on MovementType.
			// For compensating, we'll invert the Qty (make it negative if it was positive, etc.)
			// Actually, inventory_movements records Qty. Wait, `InventoryMovement` has just `Qty`.
			// If it was receiving, we added to stock.
			reverseQty := -original.Qty

			// Lock the stock row
			stock, err := uc.StockRepo.FindForUpdate(
				txCtx,
				input.TenantID,
				input.WarehouseID,
				original.ProductID,
				original.TargetBinID,
				original.InventoryStatus,
				original.BatchNo,
				original.SerialNo,
			)

			if err != nil {
				return fmt.Errorf("failed to lock stock for compensation: %w", err)
			}

			if stock == nil {
				return fmt.Errorf("stock not found for compensation: product %s, bin %s", original.ProductID, original.TargetBinID)
			}

			// Apply reversal
			err = stock.AdjustQty(reverseQty)
			if err != nil {
				return fmt.Errorf("failed to apply compensation qty: %w", err)
			}

			if err := uc.StockRepo.Update(txCtx, stock); err != nil {
				return err
			}

			// Create compensation ledger entry
			compMov := domain.NewInventoryMovement(
				input.TenantID,
				input.WarehouseID,
				original.ProductID,
				input.ReferenceID,
				"COMPENSATION",
				domain.MovementTypeAdjustment, // Use Adjustment to represent manual/system compensation
				input.ReferenceType,
				original.SourceBinID,
				original.TargetBinID,
				original.InventoryStatus,
				original.BatchNo,
				original.SerialNo,
				reverseQty, // Store the inverted quantity
				original.UOM,
				time.Now().UTC(),
				input.UserID,
			)

			compensatingMovements = append(compensatingMovements, compMov)
		}

		if len(compensatingMovements) > 0 {
			if err := uc.MovementRepo.AppendBatch(txCtx, compensatingMovements); err != nil {
				return err
			}
		}

		uc.Log.Info("Compensation completed successfully", zap.Int("movements_compensated", len(compensatingMovements)))
		return nil
	})
}
