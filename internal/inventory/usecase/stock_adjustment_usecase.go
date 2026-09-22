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

type AdjustmentLineInput struct {
	ProductID           uuid.UUID
	BinLocationID       uuid.UUID
	BatchNo             string
	SerialNo            string
	QtyAdjustment       float64
	Remarks             string
	ProductionReference string
}

type CreateAdjustmentInput struct {
	TenantID            uuid.UUID
	WarehouseID         uuid.UUID
	UserID              uuid.UUID
	AdjustmentReason    string
	ProductionReference string
	Lines               []AdjustmentLineInput
}

type StockAdjustmentService struct {
	Uow        transaction.UnitOfWork
	StockRepo  repository.StockRepository
	MoveRepo   repository.MovementRepository
	AdjustRepo repository.AdjustmentRepository
	OutboxRepo *outbox.OutboxRepository
	Log        *zap.Logger
}

func NewStockAdjustmentService(uow transaction.UnitOfWork, stockRepo repository.StockRepository, moveRepo repository.MovementRepository, adjustRepo repository.AdjustmentRepository, outboxRepo *outbox.OutboxRepository, log *zap.Logger) *StockAdjustmentService {
	return &StockAdjustmentService{Uow: uow, StockRepo: stockRepo, MoveRepo: moveRepo, AdjustRepo: adjustRepo, OutboxRepo: outboxRepo, Log: log}
}

func (s *StockAdjustmentService) Create(ctx context.Context, input CreateAdjustmentInput) (*domain.InventoryAdjustment, error) {
	if len(input.Lines) == 0 {
		return nil, apperr.ErrValidation("at least one adjustment line is required")
	}
	reason := normalizeAdjustmentReason(input.AdjustmentReason)
	if reason == "" {
		return nil, apperr.ErrValidation("adjustment_reason is required")
	}
	adjustmentType, err := adjustmentTypeFromLines(input.Lines)
	if err != nil {
		return nil, err
	}
	if err := validateAdjustmentReasonForType(reason, adjustmentType); err != nil {
		return nil, err
	}

	var result *domain.InventoryAdjustment
	err = s.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		adj := &domain.InventoryAdjustment{
			ID: uuid.New(), TenantID: input.TenantID, WarehouseID: input.WarehouseID,
			AdjustmentNo:   fmt.Sprintf("ADJ-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000),
			AdjustmentType: adjustmentType, AdjustmentReason: reason, AdjustmentStatus: domain.AdjustmentStatusDraft,
			CreatedBy: &input.UserID, CreatedAt: now, UpdatedAt: now,
		}
		for _, line := range input.Lines {
			if strings.TrimSpace(line.ProductionReference) == "" {
				line.ProductionReference = input.ProductionReference
			}
			if line.ProductID == uuid.Nil || line.BinLocationID == uuid.Nil {
				return apperr.ErrValidation("product_id and bin_location_id are required for each adjustment line")
			}
			if line.QtyAdjustment == 0 {
				return apperr.ErrValidation("qty_adjustment must not be zero")
			}
			if err := validateAdjustmentLine(reason, line); err != nil {
				return err
			}
			before := s.snapshotQty(txCtx, input.TenantID, input.WarehouseID, line)
			adj.Details = append(adj.Details, domain.InventoryAdjustmentDetail{
				ID: uuid.New(), TenantID: input.TenantID, AdjustmentID: adj.ID,
				ProductID: line.ProductID, BinLocationID: line.BinLocationID,
				BatchNo: strings.TrimSpace(line.BatchNo), SerialNo: strings.TrimSpace(line.SerialNo),
				QtyBefore: before, QtyAfter: before + line.QtyAdjustment, QtyAdjustment: line.QtyAdjustment,
				Remarks: adjustmentRemarks(reason, line),
			})
		}
		if err := s.AdjustRepo.Save(txCtx, adj); err != nil {
			return fmt.Errorf("save stock adjustment: %w", err)
		}
		if err := s.emit(txCtx, adj, "StockAdjustmentDrafted", map[string]any{"line_count": len(adj.Details), "reason": adj.AdjustmentReason}); err != nil {
			return err
		}
		result = adj
		return nil
	})
	return result, err
}

func (s *StockAdjustmentService) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.InventoryAdjustment, error) {
	return s.AdjustRepo.List(ctx, tenantID, warehouseID)
}

func (s *StockAdjustmentService) Get(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.InventoryAdjustment, error) {
	adj, err := s.AdjustRepo.FindByID(ctx, tenantID, warehouseID, id)
	if err != nil {
		return nil, apperr.ErrNotFound("stock adjustment")
	}
	return adj, nil
}

func (s *StockAdjustmentService) Submit(ctx context.Context, tenantID, warehouseID, userID, id uuid.UUID) (*domain.InventoryAdjustment, error) {
	var result *domain.InventoryAdjustment
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		adj, err := s.AdjustRepo.FindByIDForUpdate(txCtx, tenantID, warehouseID, id)
		if err != nil {
			return apperr.ErrNotFound("stock adjustment")
		}
		if adj.AdjustmentStatus != domain.AdjustmentStatusDraft {
			return nilIfAlready(txCtx, adj, domain.AdjustmentStatusSubmitted, &result, "only DRAFT stock adjustments may be submitted")
		}
		now := time.Now().UTC()
		adj.AdjustmentStatus = domain.AdjustmentStatusSubmitted
		adj.SubmittedBy = &userID
		adj.SubmittedAt = &now
		adj.UpdatedAt = now
		if err := s.AdjustRepo.Update(txCtx, adj); err != nil {
			return fmt.Errorf("submit stock adjustment: %w", err)
		}
		if err := s.emit(txCtx, adj, "StockAdjustmentSubmitted", map[string]any{"submitted_by": userID}); err != nil {
			return err
		}
		result = adj
		return nil
	})
	return result, err
}

func (s *StockAdjustmentService) Approve(ctx context.Context, tenantID, warehouseID, userID, id uuid.UUID) (*domain.InventoryAdjustment, error) {
	var result *domain.InventoryAdjustment
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		adj, err := s.AdjustRepo.FindByIDForUpdate(txCtx, tenantID, warehouseID, id)
		if err != nil {
			return apperr.ErrNotFound("stock adjustment")
		}
		if adj.AdjustmentStatus == domain.AdjustmentStatusPosted {
			result = adj
			return nil
		}
		if adj.AdjustmentStatus != domain.AdjustmentStatusSubmitted {
			return apperr.ErrConflict("only SUBMITTED stock adjustments may be approved")
		}
		now := time.Now().UTC()
		adj.AdjustmentStatus = domain.AdjustmentStatusApproved
		adj.ApprovedBy = &userID
		adj.ApprovedAt = &now
		if err := s.emit(txCtx, adj, "StockAdjustmentApproved", map[string]any{"approved_by": userID}); err != nil {
			return err
		}
		for i := range adj.Details {
			line := &adj.Details[i]
			isNewStock := false
			stock, err := s.StockRepo.FindForUpdate(txCtx, tenantID, warehouseID, line.ProductID, line.BinLocationID, domain.InventoryStatusAvailable, line.BatchNo, line.SerialNo)
			if err != nil {
				if line.QtyAdjustment < 0 {
					return fmt.Errorf("lock stock for adjustment posting: %w", err)
				}
				isNewStock = true
				stock = &domain.InventoryBalance{
					TenantID: tenantID, WarehouseID: warehouseID, ProductID: line.ProductID,
					BinLocationID: line.BinLocationID, InventoryStatus: domain.InventoryStatusAvailable,
					BatchNo: line.BatchNo, SerialNo: line.SerialNo,
				}
			}
			line.QtyBefore = stock.QtyOnHand
			if err := stock.AdjustQty(line.QtyAdjustment); err != nil {
				return fmt.Errorf("post stock adjustment: %w", err)
			}
			line.QtyAfter = stock.QtyOnHand
			if isNewStock {
				if err := s.StockRepo.Upsert(txCtx, stock); err != nil {
					return fmt.Errorf("insert adjusted stock: %w", err)
				}
			} else if err := s.StockRepo.UpdateBalance(txCtx, stock); err != nil {
				return fmt.Errorf("update adjusted stock: %w", err)
			}
			movement := domain.NewInventoryMovement(
				tenantID, warehouseID, line.ProductID, adj.ID,
				fmt.Sprintf("ADJ-%s-%06d", now.Format("20060102"), time.Now().UnixNano()%1000000),
				domain.MovementTypeAdjustment, domain.ReferenceTypeAdjustment, nil, line.BinLocationID,
				domain.InventoryStatusAvailable, line.BatchNo, line.SerialNo, line.QtyAdjustment, "EA", now, &userID,
			)
			if err := s.MoveRepo.Append(txCtx, movement); err != nil {
				return fmt.Errorf("append stock adjustment movement: %w", err)
			}
			if err := s.emitMovement(txCtx, movement); err != nil {
				return err
			}
		}
		adj.AdjustmentStatus = domain.AdjustmentStatusPosted
		adj.PostedBy = &userID
		adj.PostedAt = &now
		adj.UpdatedAt = now
		if err := s.AdjustRepo.Update(txCtx, adj); err != nil {
			return fmt.Errorf("post stock adjustment: %w", err)
		}
		if err := s.emit(txCtx, adj, "StockAdjustmentPosted", map[string]any{"approved_by": userID, "posted_at": now}); err != nil {
			return err
		}
		result = adj
		return nil
	})
	return result, err
}

func (s *StockAdjustmentService) snapshotQty(ctx context.Context, tenantID, warehouseID uuid.UUID, input AdjustmentLineInput) float64 {
	rows, err := s.StockRepo.ListProductBinBalances(ctx, tenantID, warehouseID, input.ProductID)
	if err != nil {
		return 0
	}
	for _, row := range rows {
		if row.BinLocationID == input.BinLocationID && row.InventoryStatus == int16(domain.InventoryStatusAvailable) &&
			row.BatchNo == strings.TrimSpace(input.BatchNo) && row.SerialNo == strings.TrimSpace(input.SerialNo) {
			return row.QtyOnHand
		}
	}
	return 0
}

func normalizeAdjustmentReason(reason string) string {
	value := strings.ToLower(strings.TrimSpace(reason))
	value = strings.ReplaceAll(value, " ", "_")
	switch value {
	case "damage", "loss", "found_stock", "shrinkage", "expiry", "production_receipt":
		return value
	default:
		return ""
	}
}

func validateAdjustmentReasonForType(reason string, adjustmentType domain.AdjustmentType) error {
	switch adjustmentType {
	case domain.AdjustmentTypeIncrease:
		if reason != "found_stock" && reason != "production_receipt" {
			return apperr.ErrValidation("positive stock adjustments require found_stock or production_receipt reason")
		}
	case domain.AdjustmentTypeDecrease:
		if reason == "found_stock" || reason == "production_receipt" {
			return apperr.ErrValidation("found_stock and production_receipt cannot be used for negative adjustments")
		}
	}
	return nil
}

func validateAdjustmentLine(reason string, line AdjustmentLineInput) error {
	if line.QtyAdjustment > 0 {
		if strings.TrimSpace(line.BatchNo) == "" {
			return apperr.ErrValidation("positive stock adjustments require batch_no for traceability")
		}
		if strings.TrimSpace(line.Remarks) == "" && strings.TrimSpace(line.ProductionReference) == "" {
			return apperr.ErrValidation("positive stock adjustments require remarks with evidence or production reference")
		}
	}
	if reason == "production_receipt" && strings.TrimSpace(line.ProductionReference) == "" {
		return apperr.ErrValidation("production_receipt requires production_reference")
	}
	return nil
}

func adjustmentRemarks(reason string, line AdjustmentLineInput) string {
	remarks := strings.TrimSpace(line.Remarks)
	productionRef := strings.TrimSpace(line.ProductionReference)
	if reason != "production_receipt" || productionRef == "" {
		return remarks
	}
	prefix := "Production reference: " + productionRef
	if remarks == "" {
		return prefix
	}
	return prefix + " | " + remarks
}

func adjustmentTypeFromLines(lines []AdjustmentLineInput) (domain.AdjustmentType, error) {
	hasIncrease, hasDecrease := false, false
	for _, line := range lines {
		if line.QtyAdjustment > 0 {
			hasIncrease = true
		}
		if line.QtyAdjustment < 0 {
			hasDecrease = true
		}
	}
	if hasIncrease && hasDecrease {
		return 0, apperr.ErrValidation("one stock adjustment document cannot mix positive and negative lines")
	}
	if hasIncrease {
		return domain.AdjustmentTypeIncrease, nil
	}
	return domain.AdjustmentTypeDecrease, nil
}

func nilIfAlready(ctx context.Context, adj *domain.InventoryAdjustment, wanted domain.AdjustmentStatus, out **domain.InventoryAdjustment, conflict string) error {
	_ = ctx
	if adj.AdjustmentStatus == wanted {
		*out = adj
		return nil
	}
	return apperr.ErrConflict(conflict)
}

func (s *StockAdjustmentService) emit(ctx context.Context, adj *domain.InventoryAdjustment, event string, payload map[string]any) error {
	if s.OutboxRepo == nil {
		return nil
	}
	data, _ := json.Marshal(payload)
	return s.OutboxRepo.Save(ctx, &int_domain.IntegrationOutbox{
		ID: uuid.New(), TenantID: adj.TenantID, AggregateType: "StockAdjustment", AggregateID: adj.ID,
		EventType: event, EventPayload: data, PublishStatus: int_domain.PublishStatusPending,
	})
}

func (s *StockAdjustmentService) emitMovement(ctx context.Context, movement *domain.InventoryMovement) error {
	if s.OutboxRepo == nil {
		return nil
	}
	data, _ := json.Marshal(movement)
	return s.OutboxRepo.Save(ctx, &int_domain.IntegrationOutbox{
		ID: uuid.New(), TenantID: movement.TenantID, AggregateType: "InventoryMovement", AggregateID: movement.ID,
		EventType: "InventoryMovementCreated", EventPayload: data, PublishStatus: int_domain.PublishStatusPending,
	})
}
