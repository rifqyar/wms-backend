package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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

type CycleCountLineInput struct {
	ProductID     uuid.UUID
	BinLocationID uuid.UUID
	BatchNo       string
	SerialNo      string
}

type CreateCycleCountInput struct {
	TenantID          uuid.UUID
	WarehouseID       uuid.UUID
	UserID            uuid.UUID
	ScheduledDate     *time.Time
	ABCClass          string
	BlindCount        bool
	VarianceTolerance float64
	Lines             []CycleCountLineInput
}

type CountLineInput struct {
	DetailID       uuid.UUID
	CountedQty     float64
	VarianceReason string
}

type SubmitCycleCountInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	UserID      uuid.UUID
	ID          uuid.UUID
	Lines       []CountLineInput
}

type CycleCountService struct {
	Uow        transaction.UnitOfWork
	StockRepo  repository.StockRepository
	MoveRepo   repository.MovementRepository
	CountRepo  repository.CycleCountRepository
	OutboxRepo *outbox.OutboxRepository
	Log        *zap.Logger
}

func NewCycleCountService(uow transaction.UnitOfWork, stockRepo repository.StockRepository, moveRepo repository.MovementRepository, countRepo repository.CycleCountRepository, outboxRepo *outbox.OutboxRepository, log *zap.Logger) *CycleCountService {
	return &CycleCountService{Uow: uow, StockRepo: stockRepo, MoveRepo: moveRepo, CountRepo: countRepo, OutboxRepo: outboxRepo, Log: log}
}

func (s *CycleCountService) Create(ctx context.Context, input CreateCycleCountInput) (*domain.CycleCount, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrValidation("at least one count line is required")
	}
	abc := strings.ToUpper(strings.TrimSpace(input.ABCClass))
	if abc != "" && abc != "A" && abc != "B" && abc != "C" {
		return nil, apperr.ErrValidation("abc_class must be A, B, or C")
	}
	if input.VarianceTolerance < 0 {
		return nil, apperr.ErrValidation("variance_tolerance must not be negative")
	}
	var result *domain.CycleCount
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		scheduledDate := input.ScheduledDate
		if scheduledDate == nil {
			scheduledDate = &now
		}
		frequencyDays := abcFrequencyDays(abc)
		var nextCountDue *time.Time
		if frequencyDays > 0 {
			next := scheduledDate.AddDate(0, 0, frequencyDays)
			nextCountDue = &next
		}
		count := &domain.CycleCount{
			ID: uuid.New(), TenantID: input.TenantID, WarehouseID: input.WarehouseID,
			CycleCountNo: fmt.Sprintf("CC-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000),
			CountStatus:  domain.CycleCountStatusPlanned, CountType: "CYCLE", ABCClass: abc,
			FrequencyDays: frequencyDays, NextCountDue: nextCountDue, BlindCount: input.BlindCount, VarianceTolerance: input.VarianceTolerance,
			ScheduledDate: scheduledDate, CreatedBy: &input.UserID, CreatedAt: now, UpdatedAt: now,
		}
		for _, line := range input.Lines {
			if line.ProductID == uuid.Nil || line.BinLocationID == uuid.Nil {
				return apperr.ErrValidation("product_id and bin_location_id are required for each line")
			}
			expected, err := s.expectedQty(txCtx, input.TenantID, input.WarehouseID, line)
			if err != nil {
				return err
			}
			count.Details = append(count.Details, domain.CycleCountDetail{
				ID: uuid.New(), TenantID: input.TenantID, CycleCountID: count.ID,
				ProductID: line.ProductID, BinLocationID: line.BinLocationID,
				BatchNo: line.BatchNo, SerialNo: line.SerialNo, InventoryStatus: domain.InventoryStatusAvailable,
				ExpectedQty: expected, CountSequence: 1,
			})
		}
		if err := s.CountRepo.Save(txCtx, count); err != nil {
			return fmt.Errorf("save cycle count: %w", err)
		}
		if err := s.emit(txCtx, count, "CycleCountPlanned", map[string]any{"line_count": len(count.Details), "blind_count": count.BlindCount, "abc_class": count.ABCClass}); err != nil {
			return err
		}
		result = count
		return nil
	})
	return result, err
}

func (s *CycleCountService) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.CycleCount, error) {
	return s.CountRepo.List(ctx, tenantID, warehouseID)
}

func (s *CycleCountService) Get(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.CycleCount, error) {
	count, err := s.CountRepo.FindByID(ctx, tenantID, warehouseID, id)
	if err != nil {
		return nil, apperr.ErrNotFound("cycle count")
	}
	return count, nil
}

func (s *CycleCountService) Release(ctx context.Context, tenantID, warehouseID, userID, id uuid.UUID) (*domain.CycleCount, error) {
	var result *domain.CycleCount
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		count, err := s.Get(txCtx, tenantID, warehouseID, id)
		if err != nil {
			return err
		}
		if count.CountStatus != domain.CycleCountStatusPlanned {
			return apperr.ErrConflict("only PLANNED cycle counts may be released")
		}
		now := time.Now().UTC()
		count.CountStatus = domain.CycleCountStatusReleased
		count.ReleasedAt = &now
		count.UpdatedAt = now
		if err := s.CountRepo.Update(txCtx, count); err != nil {
			return fmt.Errorf("release cycle count: %w", err)
		}
		if err := s.emit(txCtx, count, "CycleCountReleased", map[string]any{"released_by": userID}); err != nil {
			return err
		}
		result = count
		return nil
	})
	return result, err
}

func (s *CycleCountService) Count(ctx context.Context, input SubmitCycleCountInput) (*domain.CycleCount, error) {
	var result *domain.CycleCount
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		count, err := s.Get(txCtx, input.TenantID, input.WarehouseID, input.ID)
		if err != nil {
			return err
		}
		if count.CountStatus != domain.CycleCountStatusReleased && count.CountStatus != domain.CycleCountStatusCounting && count.CountStatus != domain.CycleCountStatusRecount {
			return apperr.ErrConflict("cycle count is not released for execution")
		}
		if len(input.Lines) != len(count.Details) {
			return apperr.ErrValidation("all cycle count lines must be submitted")
		}
		submitted := make(map[uuid.UUID]CountLineInput, len(input.Lines))
		for _, line := range input.Lines {
			if line.CountedQty < 0 {
				return apperr.ErrValidation("counted_qty must not be negative")
			}
			submitted[line.DetailID] = line
		}
		now := time.Now().UTC()
		isRecount := count.CountStatus == domain.CycleCountStatusRecount
		requiresRecount := false
		for i := range count.Details {
			line, ok := submitted[count.Details[i].ID]
			if !ok {
				return apperr.ErrValidation("submitted count line does not match cycle count")
			}
			if !isRecount {
				first := line.CountedQty
				count.Details[i].FirstCountQty = &first
				count.Details[i].CountSequence = 1
			} else {
				count.Details[i].CountSequence = 2
			}
			count.Details[i].CountedQty = line.CountedQty
			count.Details[i].VarianceQty = line.CountedQty - count.Details[i].ExpectedQty
			count.Details[i].VarianceReason = strings.TrimSpace(line.VarianceReason)
			count.Details[i].CountedBy = &input.UserID
			count.Details[i].CountedAt = &now
			if !isRecount && math.Abs(count.Details[i].VarianceQty) > count.VarianceTolerance {
				requiresRecount = true
			}
		}
		count.CountedBy = &input.UserID
		count.UpdatedAt = now
		if requiresRecount {
			count.CountStatus = domain.CycleCountStatusRecount
		} else if !isRecount {
			count.CountStatus = domain.CycleCountStatusCounting
		}
		if err := s.CountRepo.Update(txCtx, count); err != nil {
			return fmt.Errorf("record cycle count: %w", err)
		}
		event := "CycleCountRecorded"
		if requiresRecount {
			event = "CycleCountRecountRequired"
		}
		if err := s.emit(txCtx, count, event, map[string]any{"counted_by": input.UserID, "recount": isRecount, "requires_recount": requiresRecount}); err != nil {
			return err
		}
		result = count
		return nil
	})
	return result, err
}

func (s *CycleCountService) Approve(ctx context.Context, tenantID, warehouseID, userID, id uuid.UUID) (*domain.CycleCount, error) {
	var result *domain.CycleCount
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		count, err := s.Get(txCtx, tenantID, warehouseID, id)
		if err != nil {
			return err
		}
		if count.CountStatus != domain.CycleCountStatusCounting && count.CountStatus != domain.CycleCountStatusRecount {
			return apperr.ErrConflict("cycle count must be counted before approval")
		}
		if count.CountStatus == domain.CycleCountStatusRecount {
			for _, line := range count.Details {
				if line.CountSequence < 2 {
					return apperr.ErrConflict("recount must be submitted before approval")
				}
			}
		}
		now := time.Now().UTC()
		count.CountStatus = domain.CycleCountStatusApproved
		count.ApprovedBy = &userID
		count.ApprovedAt = &now
		if err := s.emit(txCtx, count, "CycleCountApproved", map[string]any{"approved_by": userID}); err != nil {
			return err
		}
		for _, line := range count.Details {
			if line.VarianceQty == 0 {
				continue
			}
			stock, err := s.StockRepo.FindForUpdate(txCtx, tenantID, warehouseID, line.ProductID, line.BinLocationID, line.InventoryStatus, line.BatchNo, line.SerialNo)
			if err != nil {
				if line.ExpectedQty != 0 || line.VarianceQty <= 0 {
					return fmt.Errorf("lock stock for cycle count posting: %w", err)
				}
				stock = &domain.InventoryBalance{
					TenantID: tenantID, WarehouseID: warehouseID, ProductID: line.ProductID,
					BinLocationID: line.BinLocationID, InventoryStatus: line.InventoryStatus,
					BatchNo: line.BatchNo, SerialNo: line.SerialNo,
				}
				stock.Receive(line.VarianceQty)
				if err := s.StockRepo.Upsert(txCtx, stock); err != nil {
					return fmt.Errorf("post found stock: %w", err)
				}
			} else {
				if err := stock.AdjustQty(line.VarianceQty); err != nil {
					return fmt.Errorf("post cycle count variance: %w", err)
				}
				if err := s.StockRepo.UpdateBalance(txCtx, stock); err != nil {
					return fmt.Errorf("update counted stock: %w", err)
				}
			}
			movement := domain.NewInventoryMovement(
				tenantID, warehouseID, line.ProductID, count.ID,
				fmt.Sprintf("CC-%s-%06d", now.Format("20060102"), time.Now().UnixNano()%1000000),
				domain.MovementTypeCycleCount, domain.ReferenceTypeCycleCount, nil, line.BinLocationID,
				line.InventoryStatus, line.BatchNo, line.SerialNo, line.VarianceQty, "EA", now, &userID,
			)
			if err := s.MoveRepo.Append(txCtx, movement); err != nil {
				return fmt.Errorf("append cycle count movement: %w", err)
			}
			if err := s.emitMovement(txCtx, movement); err != nil {
				return err
			}
		}
		count.CountStatus = domain.CycleCountStatusPosted
		count.PostedAt = &now
		count.UpdatedAt = now
		if err := s.CountRepo.Update(txCtx, count); err != nil {
			return fmt.Errorf("post cycle count: %w", err)
		}
		if err := s.emit(txCtx, count, "CycleCountPosted", map[string]any{"approved_by": userID, "posted_at": now}); err != nil {
			return err
		}
		result = count
		return nil
	})
	return result, err
}

func (s *CycleCountService) expectedQty(ctx context.Context, tenantID, warehouseID uuid.UUID, input CycleCountLineInput) (float64, error) {
	rows, err := s.StockRepo.ListProductBinBalances(ctx, tenantID, warehouseID, input.ProductID)
	if err != nil {
		return 0, fmt.Errorf("load count stock snapshot: %w", err)
	}
	var qty float64
	for _, row := range rows {
		if row.BinLocationID == input.BinLocationID && row.InventoryStatus == int16(domain.InventoryStatusAvailable) &&
			row.BatchNo == input.BatchNo && row.SerialNo == input.SerialNo {
			qty += row.QtyOnHand
		}
	}
	return qty, nil
}

func abcFrequencyDays(class string) int {
	switch class {
	case "A":
		return 30
	case "B":
		return 90
	case "C":
		return 180
	default:
		return 0
	}
}

func (s *CycleCountService) emit(ctx context.Context, count *domain.CycleCount, event string, payload map[string]any) error {
	if s.OutboxRepo == nil {
		return nil
	}
	data, _ := json.Marshal(payload)
	return s.OutboxRepo.Save(ctx, &int_domain.IntegrationOutbox{
		ID: uuid.New(), TenantID: count.TenantID, AggregateType: "CycleCount", AggregateID: count.ID,
		EventType: event, EventPayload: data, PublishStatus: int_domain.PublishStatusPending,
	})
}

func (s *CycleCountService) emitMovement(ctx context.Context, movement *domain.InventoryMovement) error {
	if s.OutboxRepo == nil {
		return nil
	}
	data, _ := json.Marshal(movement)
	return s.OutboxRepo.Save(ctx, &int_domain.IntegrationOutbox{
		ID: uuid.New(), TenantID: movement.TenantID, AggregateType: "InventoryMovement", AggregateID: movement.ID,
		EventType: "InventoryMovementCreated", EventPayload: data, PublishStatus: int_domain.PublishStatusPending,
	})
}
