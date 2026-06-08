package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	outbox "github.com/rifqyar/wms-backend/internal/infrastructure/messaging/outbox"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type CreateHoldInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	UserID        uuid.UUID
	ProductID     uuid.UUID
	BinLocationID uuid.UUID
	BatchNo       string
	SerialNo      string
	Qty           float64
	HoldType      string
	HoldReason    string
	TargetStatus  domain.InventoryStatus
}

type ReleaseHoldInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	UserID        uuid.UUID
	ID            uuid.UUID
	ReleaseReason string
}

type InventoryHoldService struct {
	Uow        transaction.UnitOfWork
	StockRepo  repository.StockRepository
	MoveRepo   repository.MovementRepository
	HoldRepo   repository.HoldRepository
	OutboxRepo *outbox.OutboxRepository
	Log        *zap.Logger
}

func NewInventoryHoldService(uow transaction.UnitOfWork, stockRepo repository.StockRepository, moveRepo repository.MovementRepository, holdRepo repository.HoldRepository, outboxRepo *outbox.OutboxRepository, log *zap.Logger) *InventoryHoldService {
	return &InventoryHoldService{Uow: uow, StockRepo: stockRepo, MoveRepo: moveRepo, HoldRepo: holdRepo, OutboxRepo: outboxRepo, Log: log}
}

func (s *InventoryHoldService) Create(ctx context.Context, input CreateHoldInput) (*domain.InventoryHold, error) {
	if input.ProductID == uuid.Nil || input.BinLocationID == uuid.Nil {
		return nil, apperr.ErrValidation("product_id and bin_location_id are required")
	}
	if input.Qty <= 0 {
		return nil, apperr.ErrValidation("qty must be positive")
	}
	holdType := normalizeHoldType(input.HoldType)
	if holdType == "" {
		return nil, apperr.ErrValidation("hold_type must be quality, regulatory, customer, or manual")
	}
	targetStatus := input.TargetStatus
	if targetStatus == 0 {
		targetStatus = holdStatusForType(holdType)
	}
	if !isHoldTargetStatus(targetStatus) {
		return nil, apperr.ErrValidation("target_status must be QC_HOLD, QUARANTINE, BLOCKED, or DAMAGED")
	}

	var result *domain.InventoryHold
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		batchNo := strings.TrimSpace(input.BatchNo)
		serialNo := strings.TrimSpace(input.SerialNo)
		source, err := s.StockRepo.FindForUpdate(txCtx, input.TenantID, input.WarehouseID, input.ProductID, input.BinLocationID, domain.InventoryStatusAvailable, batchNo, serialNo)
		if err != nil {
			return fmt.Errorf("lock available stock for hold: %w", err)
		}
		if err := source.AdjustQty(-input.Qty); err != nil {
			return fmt.Errorf("reserve stock for hold: %w", err)
		}
		if err := s.StockRepo.UpdateBalance(txCtx, source); err != nil {
			return fmt.Errorf("update available stock for hold: %w", err)
		}

		held, err := s.StockRepo.FindForUpdate(txCtx, input.TenantID, input.WarehouseID, input.ProductID, input.BinLocationID, targetStatus, batchNo, serialNo)
		if err != nil {
			held = &domain.InventoryBalance{
				TenantID: input.TenantID, WarehouseID: input.WarehouseID, ProductID: input.ProductID,
				BinLocationID: input.BinLocationID, InventoryStatus: targetStatus, BatchNo: batchNo, SerialNo: serialNo,
				QtyOnHand: input.Qty, QtyAllocated: 0, QtyAvailable: 0, UpdatedAt: now,
			}
			if err := s.StockRepo.Upsert(txCtx, held); err != nil {
				return fmt.Errorf("create held stock balance: %w", err)
			}
		} else {
			held.QtyOnHand += input.Qty
			held.UpdatedAt = now
			if err := s.StockRepo.UpdateBalance(txCtx, held); err != nil {
				return fmt.Errorf("update held stock balance: %w", err)
			}
		}

		hold := &domain.InventoryHold{
			ID: uuid.New(), TenantID: input.TenantID, WarehouseID: input.WarehouseID, ProductID: input.ProductID,
			BinLocationID: input.BinLocationID, BatchNo: batchNo, SerialNo: serialNo, HoldType: holdType,
			HoldReason: strings.TrimSpace(input.HoldReason), HoldStatus: domain.InventoryHoldStatusActive,
			SourceStatus: domain.InventoryStatusAvailable, TargetStatus: targetStatus, Qty: input.Qty,
			CreatedBy: &input.UserID, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.HoldRepo.Save(txCtx, hold); err != nil {
			return fmt.Errorf("save inventory hold: %w", err)
		}
		if err := s.appendStatusTransfer(txCtx, hold, domain.InventoryStatusAvailable, targetStatus, -input.Qty, input.UserID, now); err != nil {
			return err
		}
		if err := s.appendStatusTransfer(txCtx, hold, targetStatus, targetStatus, input.Qty, input.UserID, now); err != nil {
			return err
		}
		if err := s.emit(txCtx, hold, "InventoryHoldPlaced", map[string]any{"hold_type": hold.HoldType, "target_status": int16(hold.TargetStatus), "qty": hold.Qty}); err != nil {
			return err
		}
		result = hold
		return nil
	})
	return result, err
}

func (s *InventoryHoldService) Release(ctx context.Context, input ReleaseHoldInput) (*domain.InventoryHold, error) {
	var result *domain.InventoryHold
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		hold, err := s.HoldRepo.FindByIDForUpdate(txCtx, input.TenantID, input.WarehouseID, input.ID)
		if err != nil {
			return apperr.ErrNotFound("inventory hold")
		}
		if hold.HoldStatus == domain.InventoryHoldStatusReleased {
			result = hold
			return nil
		}
		if hold.HoldStatus != domain.InventoryHoldStatusActive {
			return apperr.ErrConflict("only active inventory holds may be released")
		}
		now := time.Now().UTC()
		held, err := s.StockRepo.FindForUpdate(txCtx, input.TenantID, input.WarehouseID, hold.ProductID, hold.BinLocationID, hold.TargetStatus, hold.BatchNo, hold.SerialNo)
		if err != nil {
			return fmt.Errorf("lock held stock for release: %w", err)
		}
		if held.QtyOnHand < hold.Qty {
			return apperr.ErrInventoryConflict("held stock quantity is lower than the hold quantity")
		}
		held.QtyOnHand -= hold.Qty
		held.UpdatedAt = now
		if err := s.StockRepo.UpdateBalance(txCtx, held); err != nil {
			return fmt.Errorf("update held stock after release: %w", err)
		}

		available, err := s.StockRepo.FindForUpdate(txCtx, input.TenantID, input.WarehouseID, hold.ProductID, hold.BinLocationID, domain.InventoryStatusAvailable, hold.BatchNo, hold.SerialNo)
		if err != nil {
			available = &domain.InventoryBalance{
				TenantID: input.TenantID, WarehouseID: input.WarehouseID, ProductID: hold.ProductID,
				BinLocationID: hold.BinLocationID, InventoryStatus: domain.InventoryStatusAvailable,
				BatchNo: hold.BatchNo, SerialNo: hold.SerialNo, QtyOnHand: hold.Qty, QtyAvailable: hold.Qty, UpdatedAt: now,
			}
			if err := s.StockRepo.Upsert(txCtx, available); err != nil {
				return fmt.Errorf("restore available stock: %w", err)
			}
		} else {
			available.Receive(hold.Qty)
			if err := s.StockRepo.UpdateBalance(txCtx, available); err != nil {
				return fmt.Errorf("update available stock after release: %w", err)
			}
		}

		hold.HoldStatus = domain.InventoryHoldStatusReleased
		hold.ReleasedBy = &input.UserID
		hold.ReleasedAt = &now
		hold.ReleaseReason = strings.TrimSpace(input.ReleaseReason)
		hold.UpdatedAt = now
		if err := s.HoldRepo.Update(txCtx, hold); err != nil {
			return fmt.Errorf("release inventory hold: %w", err)
		}
		if err := s.appendStatusTransfer(txCtx, hold, hold.TargetStatus, hold.TargetStatus, -hold.Qty, input.UserID, now); err != nil {
			return err
		}
		if err := s.appendStatusTransfer(txCtx, hold, domain.InventoryStatusAvailable, domain.InventoryStatusAvailable, hold.Qty, input.UserID, now); err != nil {
			return err
		}
		if err := s.emit(txCtx, hold, "InventoryHoldReleased", map[string]any{"released_by": input.UserID, "release_reason": hold.ReleaseReason}); err != nil {
			return err
		}
		result = hold
		return nil
	})
	return result, err
}

func (s *InventoryHoldService) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.InventoryHold, error) {
	return s.HoldRepo.List(ctx, tenantID, warehouseID)
}

func (s *InventoryHoldService) Get(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryHold, error) {
	hold, err := s.HoldRepo.FindByID(ctx, tenantID, warehouseID, id)
	if err != nil {
		return nil, apperr.ErrNotFound("inventory hold")
	}
	return hold, nil
}

func (s *InventoryHoldService) appendStatusTransfer(ctx context.Context, hold *domain.InventoryHold, movementStatus, statusForNo domain.InventoryStatus, qty float64, userID uuid.UUID, now time.Time) error {
	movement := domain.NewInventoryMovement(
		hold.TenantID, hold.WarehouseID, hold.ProductID, hold.ID,
		fmt.Sprintf("HLD-%s-%02d-%06d", now.Format("20060102"), statusForNo, time.Now().UnixNano()%1000000),
		domain.MovementTypeTransfer, domain.ReferenceTypeInventoryHold, nil, hold.BinLocationID,
		movementStatus, hold.BatchNo, hold.SerialNo, qty, "EA", now, &userID,
	)
	if err := s.MoveRepo.Append(ctx, movement); err != nil {
		return fmt.Errorf("append inventory hold movement: %w", err)
	}
	return s.emitMovement(ctx, movement)
}

func normalizeHoldType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "quality", "regulatory", "customer", "manual":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return ""
	}
}

func holdStatusForType(holdType string) domain.InventoryStatus {
	switch holdType {
	case "quality":
		return domain.InventoryStatusQCHold
	case "regulatory":
		return domain.InventoryStatusQuarantine
	case "customer":
		return domain.InventoryStatusBlocked
	default:
		return domain.InventoryStatusOnHold
	}
}

func isHoldTargetStatus(status domain.InventoryStatus) bool {
	switch status {
	case domain.InventoryStatusOnHold, domain.InventoryStatusQCHold, domain.InventoryStatusQuarantine, domain.InventoryStatusBlocked, domain.InventoryStatusDamaged:
		return true
	default:
		return false
	}
}

func (s *InventoryHoldService) emit(ctx context.Context, hold *domain.InventoryHold, event string, payload map[string]any) error {
	if s.OutboxRepo == nil {
		return nil
	}
	data, _ := json.Marshal(payload)
	return s.OutboxRepo.Save(ctx, &int_domain.IntegrationOutbox{
		ID: uuid.New(), TenantID: hold.TenantID, AggregateType: "InventoryHold", AggregateID: hold.ID,
		EventType: event, EventPayload: data, PublishStatus: int_domain.PublishStatusPending,
	})
}

func (s *InventoryHoldService) emitMovement(ctx context.Context, movement *domain.InventoryMovement) error {
	if s.OutboxRepo == nil {
		return nil
	}
	data, _ := json.Marshal(movement)
	return s.OutboxRepo.Save(ctx, &int_domain.IntegrationOutbox{
		ID: uuid.New(), TenantID: movement.TenantID, AggregateType: "InventoryMovement", AggregateID: movement.ID,
		EventType: "InventoryMovementCreated", EventPayload: data, PublishStatus: int_domain.PublishStatusPending,
	})
}
