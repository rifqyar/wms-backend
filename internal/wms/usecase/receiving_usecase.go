package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Create Receiving --------------------------------------------------

type CreateReceivingInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	CreatedBy       *uuid.UUID
}

type CreateReceivingOutput struct {
	ReceivingID uuid.UUID
	ReceivingNo string
}

type CreateReceivingUseCase struct {
	uow           transaction.UnitOfWork
	inboundRepo   repository.InboundRepository
	receivingRepo repository.ReceivingRepository
	log           *zap.Logger
}

func NewCreateReceivingUseCase(
	uow transaction.UnitOfWork,
	inboundRepo repository.InboundRepository,
	receivingRepo repository.ReceivingRepository,
	log *zap.Logger,
) *CreateReceivingUseCase {
	return &CreateReceivingUseCase{
		uow:           uow,
		inboundRepo:   inboundRepo,
		receivingRepo: receivingRepo,
		log:           log,
	}
}

func (uc *CreateReceivingUseCase) Execute(ctx context.Context, input CreateReceivingInput) (*CreateReceivingOutput, error) {
	inbound, err := uc.inboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
	if err != nil {
		return nil, err
	}

	// Validate state machine: can only receive if ARRIVED or RECEIVING (for partials)
	if inbound.InboundStatus != domain.InboundStatusArrived && inbound.InboundStatus != domain.InboundStatusReceiving {
		return nil, apperr.ErrConflict("Inbound must be in ARRIVED or RECEIVING status to create a receiving task. Current: " + inbound.InboundStatus.String())
	}

	now := time.Now().UTC()
	count, err := uc.receivingRepo.CountByTenantAndDate(ctx, input.TenantID, now)
	if err != nil {
		return nil, apperr.ErrInternal("failed to generate receiving number").WithCause(err)
	}

	rcvNo := domain.NewReceivingNo(count + 1)
	rcv := &domain.Receiving{
		ID:              uuid.New(),
		TenantID:        input.TenantID,
		WarehouseID:     input.WarehouseID,
		InboundHeaderID: input.InboundHeaderID,
		ReceivingNo:     rcvNo,
		ReceivingStatus: domain.ReceivingStatusPending,
		CreatedAt:       now,
		Details:         make([]domain.ReceivingDetail, 0, len(inbound.Details)),
	}

	// Generate receiving details matching outstanding inbound details
	for _, detail := range inbound.Details {
		outstanding := detail.ExpectedQty - detail.ReceivedQty
		if outstanding > 0 {
			rcv.Details = append(rcv.Details, domain.ReceivingDetail{
				ID:              uuid.New(),
				TenantID:        input.TenantID,
				ReceivingID:     rcv.ID,
				InboundDetailID: detail.ID,
				ProductID:       detail.ProductID,
				ReceivedQty:     0,
				DamagedQty:      0,
				RejectedQty:     0,
			})
		}
	}

	if len(rcv.Details) == 0 {
		return nil, apperr.ErrConflict("No outstanding items left to receive on this inbound shipment.")
	}

	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.receivingRepo.Save(txCtx, rcv); err != nil {
			return err
		}

		if inbound.InboundStatus == domain.InboundStatusArrived {
			if err := uc.inboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundHeaderID, domain.InboundStatusReceiving); err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create receiving task").WithCause(err)
	}

	return &CreateReceivingOutput{
		ReceivingID: rcv.ID,
		ReceivingNo: rcvNo,
	}, nil
}

// ---- Confirm Receiving -------------------------------------------------

type ConfirmReceivingItem struct {
	ReceivingDetailID uuid.UUID
	ReceivedQty       float64
	DamagedQty        float64
	RejectedQty       float64
	BatchNo           string
	SerialNo          string
	ExpiryDate        *time.Time
	DockBinID         uuid.UUID
}

type ConfirmReceivingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ReceivingID uuid.UUID
	Items       []ConfirmReceivingItem
	ConfirmedBy *uuid.UUID
}

type ConfirmReceivingUseCase struct {
	uow           transaction.UnitOfWork
	inboundRepo   repository.InboundRepository
	receivingRepo repository.ReceivingRepository
	stockRepo     inv_repo.StockRepository
	movementRepo  inv_repo.MovementRepository
	log           *zap.Logger
}

func NewConfirmReceivingUseCase(
	uow transaction.UnitOfWork,
	inboundRepo repository.InboundRepository,
	receivingRepo repository.ReceivingRepository,
	stockRepo inv_repo.StockRepository,
	movementRepo inv_repo.MovementRepository,
	log *zap.Logger,
) *ConfirmReceivingUseCase {
	return &ConfirmReceivingUseCase{
		uow:           uow,
		inboundRepo:   inboundRepo,
		receivingRepo: receivingRepo,
		stockRepo:     stockRepo,
		movementRepo:  movementRepo,
		log:           log,
	}
}

func (uc *ConfirmReceivingUseCase) Execute(ctx context.Context, input ConfirmReceivingInput) error {
	rcv, err := uc.receivingRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.ReceivingID)
	if err != nil {
		return err
	}

	if rcv.ReceivingStatus == domain.ReceivingStatusCompleted {
		return apperr.ErrConflict("Receiving task is already completed")
	}

	inbound, err := uc.inboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, rcv.InboundHeaderID)
	if err != nil {
		return err
	}

	// Map input items by detail ID
	itemMap := make(map[uuid.UUID]ConfirmReceivingItem)
	for _, item := range input.Items {
		itemMap[item.ReceivingDetailID] = item
	}

	return uc.uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		// 1. Process each receiving line
		for i, detail := range rcv.Details {
			inputItem, exists := itemMap[detail.ID]
			if !exists {
				continue // Optional: we could require all lines or allow partial confirmation
			}

			if inputItem.ReceivedQty <= 0 && inputItem.DamagedQty <= 0 && inputItem.RejectedQty <= 0 {
				continue
			}

			// Update ReceivingDetail
			if err := uc.receivingRepo.UpdateDetailReceivedQty(txCtx, input.TenantID, detail.ID, inputItem.ReceivedQty, inputItem.DamagedQty, inputItem.RejectedQty); err != nil {
				return err
			}

			// Update InboundDetail
			if err := uc.inboundRepo.UpdateDetailReceivedQty(txCtx, input.TenantID, detail.InboundDetailID, inputItem.ReceivedQty); err != nil {
				return err
			}

			// Add to Inventory Ledger (only for accepted received_qty)
			if inputItem.ReceivedQty > 0 {
				balance := &inv_domain.InventoryBalance{
					TenantID:        input.TenantID,
					WarehouseID:     input.WarehouseID,
					ProductID:       detail.ProductID,
					BinLocationID:   inputItem.DockBinID, // Items land in the dock/staging bin first
					InventoryStatus: inv_domain.InventoryStatusAvailable,
					BatchNo:         inputItem.BatchNo,
					SerialNo:        inputItem.SerialNo,
					QtyOnHand:       inputItem.ReceivedQty,
					QtyAvailable:    inputItem.ReceivedQty,
					UpdatedAt:       now,
				}
				if err := uc.stockRepo.Upsert(txCtx, balance); err != nil {
					return err
				}

				movNo := fmt.Sprintf("MOV-RCV-%d-%d", now.Unix(), i)
				movement := inv_domain.NewInventoryMovement(
					input.TenantID,
					input.WarehouseID,
					detail.ProductID,
					inbound.ID,
					movNo,
					inv_domain.MovementTypeInbound,
					inv_domain.ReferenceTypeInbound,
					nil,
					inputItem.DockBinID,
					inv_domain.InventoryStatusAvailable,
					inputItem.BatchNo,
					inputItem.SerialNo,
					inputItem.ReceivedQty,
					"PCS", // TODO: Fetch correct UOM from product
					now,
					input.ConfirmedBy,
				)
				if err := uc.movementRepo.Append(txCtx, movement); err != nil {
					return err
				}
			}

			// Add Damaged to Inventory Ledger
			if inputItem.DamagedQty > 0 {
				damagedBalance := &inv_domain.InventoryBalance{
					TenantID:        input.TenantID,
					WarehouseID:     input.WarehouseID,
					ProductID:       detail.ProductID,
					BinLocationID:   inputItem.DockBinID,
					InventoryStatus: inv_domain.InventoryStatusDamaged,
					BatchNo:         inputItem.BatchNo,
					SerialNo:        inputItem.SerialNo,
					QtyOnHand:       inputItem.DamagedQty,
					QtyAvailable:    0,
					UpdatedAt:       now,
				}
				if err := uc.stockRepo.Upsert(txCtx, damagedBalance); err != nil {
					return err
				}

				movNo := fmt.Sprintf("MOV-DMG-%d-%d", now.Unix(), i)
				movement := inv_domain.NewInventoryMovement(
					input.TenantID,
					input.WarehouseID,
					detail.ProductID,
					inbound.ID,
					movNo,
					inv_domain.MovementTypeInbound,
					inv_domain.ReferenceTypeInbound,
					nil,
					inputItem.DockBinID,
					inv_domain.InventoryStatusDamaged,
					inputItem.BatchNo,
					inputItem.SerialNo,
					inputItem.DamagedQty,
					"PCS",
					now,
					input.ConfirmedBy,
				)
				if err := uc.movementRepo.Append(txCtx, movement); err != nil {
					return err
				}
			}
		}

		// 2. Mark Receiving Task as Completed
		if err := uc.receivingRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.ReceivingID, domain.ReceivingStatusCompleted); err != nil {
			return err
		}

		// 3. Re-fetch inbound to check if fully received
		updatedInbound, err := uc.inboundRepo.FindByID(txCtx, input.TenantID, input.WarehouseID, inbound.ID)
		if err != nil {
			return err
		}

		isFullyReceived := true
		for _, d := range updatedInbound.Details {
			if d.ReceivedQty < d.ExpectedQty {
				isFullyReceived = false
				break
			}
		}

		// Transition state
		if isFullyReceived {
			if err := uc.inboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, inbound.ID, domain.InboundStatusPutaway); err != nil {
				return err
			}
		}

		return nil
	})
}
