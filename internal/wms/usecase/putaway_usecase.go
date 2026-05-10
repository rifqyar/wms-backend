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

type PutawayInput struct {
	TenantID    uuid.UUID          `json:"-"`
	WarehouseID uuid.UUID          `json:"warehouse_id" binding:"required"`
	InboundID   uuid.UUID          `json:"inbound_id" binding:"required"`
	Items       []PutawayItemInput `json:"items" binding:"required,gt=0"`
	ExecutedBy  string             `json:"-"`
}

type PutawayItemInput struct {
	ProductID       uuid.UUID `json:"product_id" binding:"required"`
	BinLocationID   uuid.UUID `json:"bin_location_id" binding:"required"`
	Qty             float64   `json:"qty" binding:"required,gt=0"`
	InventoryStatus int16     `json:"inventory_status" binding:"required"`
	BatchNo         string    `json:"batch_no"`
	SerialNo        string    `json:"serial_no"`
}

type PutawayUseCase struct {
	inboundRepo  repository.InboundRepository
	stockRepo    inv_repo.StockRepository
	movementRepo inv_repo.MovementRepository
	uow          transaction.UnitOfWork
	log          *zap.Logger
}

func NewPutawayUseCase(
	inboundRepo repository.InboundRepository,
	stockRepo inv_repo.StockRepository,
	movementRepo inv_repo.MovementRepository,
	uow transaction.UnitOfWork,
	log *zap.Logger,
) *PutawayUseCase {
	return &PutawayUseCase{
		inboundRepo:  inboundRepo,
		stockRepo:    stockRepo,
		movementRepo: movementRepo,
		uow:          uow,
		log:          log,
	}
}

func (uc *PutawayUseCase) Execute(ctx context.Context, input PutawayInput) error {
	// 1. Validasi Header Inbound
	inbound, err := uc.inboundRepo.FindByID(ctx, input.TenantID, input.WarehouseID, input.InboundID)
	if err != nil {
		return err
	}
	if inbound.InboundStatus == domain.InboundStatusCompleted {
		return apperr.ErrConflict("inbound shipment is already completed")
	}

	// Parsing ExecutedBy dari string ke pointer UUID untuk Ledger
	var execByPtr *uuid.UUID
	if input.ExecutedBy != "" {
		if id, err := uuid.Parse(input.ExecutedBy); err == nil {
			execByPtr = &id
		}
	}

	// 2. Jalankan Transaksi
	return uc.uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()

		for i, item := range input.Items {
			// A. Update Inventory Balance sesuai item di JSON
			balance := &inv_domain.InventoryBalance{
				TenantID:        input.TenantID,
				WarehouseID:     input.WarehouseID,
				ProductID:       item.ProductID,
				BinLocationID:   item.BinLocationID,
				InventoryStatus: inv_domain.InventoryStatus(item.InventoryStatus),
				BatchNo:         item.BatchNo,
				SerialNo:        item.SerialNo,
				QtyOnHand:       item.Qty,
				QtyAvailable:    item.Qty,
				UpdatedAt:       now,
			}

			if err := uc.stockRepo.Upsert(txCtx, balance); err != nil {
				return err
			}

			// B. Record Movement pakai Ledger
			movNo := fmt.Sprintf("MOV-PUT-%d-%d", now.Unix(), i)
			movement := inv_domain.NewInventoryMovement(
				input.TenantID,
				input.WarehouseID,
				item.ProductID,
				inbound.ID,
				movNo,
				inv_domain.MovementTypeInbound,
				inv_domain.ReferenceTypePutaway,
				nil,                // Source bin kosong karena barang datang dari luar (pintu masuk)
				item.BinLocationID, // Target
				inv_domain.InventoryStatus(item.InventoryStatus),
				item.BatchNo,
				item.SerialNo,
				item.Qty,
				"PCS",
				now,
				execByPtr,
			)

			if err := uc.movementRepo.Append(txCtx, movement); err != nil {
				return err
			}
		}

		// 3. Update Status Inbound jadi Completed
		inbound.InboundStatus = domain.InboundStatusCompleted
		return uc.inboundRepo.Update(txCtx, inbound)
	})
}
