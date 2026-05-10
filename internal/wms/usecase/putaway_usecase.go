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

// ---- Create Putaway ----------------------------------------------------

type CreatePutawayInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	InboundHeaderID uuid.UUID
	ReceivingID     uuid.UUID
	CreatedBy       *uuid.UUID
}

type CreatePutawayOutput struct {
	PutawayID uuid.UUID
	PutawayNo string
}

type CreatePutawayUseCase struct {
	uow           transaction.UnitOfWork
	inboundRepo   repository.InboundRepository
	receivingRepo repository.ReceivingRepository
	putawayRepo   repository.PutawayRepository
	log           *zap.Logger
}

func NewCreatePutawayUseCase(
	uow transaction.UnitOfWork,
	inboundRepo repository.InboundRepository,
	receivingRepo repository.ReceivingRepository,
	putawayRepo repository.PutawayRepository,
	log *zap.Logger,
) *CreatePutawayUseCase {
	return &CreatePutawayUseCase{
		uow:           uow,
		inboundRepo:   inboundRepo,
		receivingRepo: receivingRepo,
		putawayRepo:   putawayRepo,
		log:           log,
	}
}

func (uc *CreatePutawayUseCase) Execute(ctx context.Context, input CreatePutawayInput) (*CreatePutawayOutput, error) {
	// Validate receiving task is completed
	rcv, err := uc.receivingRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.ReceivingID)
	if err != nil {
		return nil, err
	}
	if rcv.ReceivingStatus != domain.ReceivingStatusCompleted {
		return nil, apperr.ErrConflict("Receiving task must be completed to create a putaway task")
	}

	inbound, err := uc.inboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundHeaderID)
	if err != nil {
		return nil, err
	}
	if inbound.InboundStatus != domain.InboundStatusPutaway && inbound.InboundStatus != domain.InboundStatusReceiving {
		return nil, apperr.ErrConflict("Inbound status is not valid for putaway: " + inbound.InboundStatus.String())
	}

	now := time.Now().UTC()
	count, err := uc.putawayRepo.CountByTenantAndDate(ctx, input.TenantID, now)
	if err != nil {
		return nil, apperr.ErrInternal("failed to generate putaway number").WithCause(err)
	}

	ptwNo := domain.NewPutawayNo(count + 1)
	ptw := &domain.Putaway{
		ID:            uuid.New(),
		TenantID:      input.TenantID,
		WarehouseID:   input.WarehouseID,
		PutawayNo:     ptwNo,
		PutawayStatus: domain.PutawayStatusPending,
		CreatedBy:     input.CreatedBy,
		CreatedAt:     now,
		Details:       make([]domain.PutawayDetail, 0),
	}

	for _, d := range rcv.Details {
		if d.ReceivedQty > 0 {
			// Create a putaway line for the accepted quantity
			ptw.Details = append(ptw.Details, domain.PutawayDetail{
				ID:            uuid.New(),
				TenantID:      input.TenantID,
				PutawayID:     ptw.ID,
				ProductID:     d.ProductID,
				SourceBinID:   *d.SourceBinID, // Items are currently in the dock/staging bin
				TargetBinID:   uuid.Nil,       // To be determined during confirmation or system assignment
				Qty:           d.ReceivedQty,
				BatchNo:       d.BatchNo,
				SerialNo:      d.SerialNo,
				PutawayStatus: domain.PutawayStatusPending,
			})
		}
	}

	if len(ptw.Details) == 0 {
		return nil, apperr.ErrConflict("No received quantities to putaway.")
	}

	err = uc.uow.Do(ctx, func(txCtx context.Context) error {
		if err := uc.putawayRepo.Save(txCtx, ptw); err != nil {
			return err
		}
		// Ensure Inbound is marked as Putaway
		if inbound.InboundStatus != domain.InboundStatusPutaway {
			if err := uc.inboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, inbound.ID, domain.InboundStatusPutaway); err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, apperr.ErrInternal("failed to create putaway task").WithCause(err)
	}

	return &CreatePutawayOutput{
		PutawayID: ptw.ID,
		PutawayNo: ptwNo,
	}, nil
}

// ---- Confirm Putaway ---------------------------------------------------

type ConfirmPutawayItem struct {
	PutawayDetailID uuid.UUID
	TargetBinID     uuid.UUID
	Qty             float64
}

type ConfirmPutawayInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PutawayID   uuid.UUID
	InboundID   uuid.UUID // Needed for reference
	Items       []ConfirmPutawayItem
	ConfirmedBy *uuid.UUID
}

type ConfirmPutawayUseCase struct {
	uow          transaction.UnitOfWork
	inboundRepo  repository.InboundRepository
	putawayRepo  repository.PutawayRepository
	stockRepo    inv_repo.StockRepository
	movementRepo inv_repo.MovementRepository
	log          *zap.Logger
}

func NewConfirmPutawayUseCase(
	uow transaction.UnitOfWork,
	inboundRepo repository.InboundRepository,
	putawayRepo repository.PutawayRepository,
	stockRepo inv_repo.StockRepository,
	movementRepo inv_repo.MovementRepository,
	log *zap.Logger,
) *ConfirmPutawayUseCase {
	return &ConfirmPutawayUseCase{
		uow:          uow,
		inboundRepo:  inboundRepo,
		putawayRepo:  putawayRepo,
		stockRepo:    stockRepo,
		movementRepo: movementRepo,
		log:          log,
	}
}

func (uc *ConfirmPutawayUseCase) Execute(ctx context.Context, input ConfirmPutawayInput) error {
	ptw, err := uc.putawayRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.PutawayID)
	if err != nil {
		return err
	}

	if ptw.PutawayStatus == domain.PutawayStatusCompleted {
		return apperr.ErrConflict("Putaway task is already completed")
	}

	itemMap := make(map[uuid.UUID]ConfirmPutawayItem)
	for _, item := range input.Items {
		itemMap[item.PutawayDetailID] = item
	}

	return uc.uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		for i, detail := range ptw.Details {
			inputItem, exists := itemMap[detail.ID]
			if !exists || inputItem.Qty <= 0 {
				continue
			}

			// 1. Decrease source bin (Dock/Staging)
			sourceBalance := &inv_domain.InventoryBalance{
				TenantID:        input.TenantID,
				WarehouseID:     input.WarehouseID,
				ProductID:       detail.ProductID,
				BinLocationID:   detail.SourceBinID,
				InventoryStatus: inv_domain.InventoryStatusAvailable,
				BatchNo:         detail.BatchNo,
				SerialNo:        detail.SerialNo,
				QtyOnHand:       -inputItem.Qty,
				QtyAvailable:    -inputItem.Qty,
				UpdatedAt:       now,
			}
			if err := uc.stockRepo.Upsert(txCtx, sourceBalance); err != nil {
				return err
			}

			// 2. Increase target bin (Storage)
			targetBalance := &inv_domain.InventoryBalance{
				TenantID:        input.TenantID,
				WarehouseID:     input.WarehouseID,
				ProductID:       detail.ProductID,
				BinLocationID:   inputItem.TargetBinID,
				InventoryStatus: inv_domain.InventoryStatusAvailable,
				BatchNo:         detail.BatchNo,
				SerialNo:        detail.SerialNo,
				QtyOnHand:       inputItem.Qty,
				QtyAvailable:    inputItem.Qty,
				UpdatedAt:       now,
			}
			if err := uc.stockRepo.Upsert(txCtx, targetBalance); err != nil {
				return err
			}

			// 3. Record Movement (Transfer from Source -> Target)
			movNo := fmt.Sprintf("MOV-PTW-%d-%d", now.Unix(), i)
			movement := inv_domain.NewInventoryMovement(
				input.TenantID,
				input.WarehouseID,
				detail.ProductID,
				input.InboundID,
				movNo,
				inv_domain.MovementTypeTransfer,
				inv_domain.ReferenceTypePutaway,
				&detail.SourceBinID,
				inputItem.TargetBinID,
				inv_domain.InventoryStatusAvailable,
				detail.BatchNo,
				detail.SerialNo,
				inputItem.Qty,
				"PCS",
				now,
				input.ConfirmedBy,
			)
			if err := uc.movementRepo.Append(txCtx, movement); err != nil {
				return err
			}

			// Update putaway line status
			if err := uc.putawayRepo.UpdateDetailStatus(txCtx, input.TenantID, detail.ID, domain.PutawayStatusCompleted); err != nil {
				return err
			}
		}

		// Update putaway header status
		if err := uc.putawayRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, ptw.ID, domain.PutawayStatusCompleted); err != nil {
			return err
		}

		// Transition Inbound to COMPLETED
		if err := uc.inboundRepo.UpdateStatus(txCtx, input.TenantID, input.WarehouseID, input.InboundID, domain.InboundStatusCompleted); err != nil {
			return err
		}

		return nil
	})
}
