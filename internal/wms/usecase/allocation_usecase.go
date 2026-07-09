package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	oms_domain "github.com/rifqyar/wms-backend/internal/oms/domain"
	oms_repo "github.com/rifqyar/wms-backend/internal/oms/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Allocation Preference Resolution ----

type AllocationStrategyResolution struct {
	Strategy         int16
	AllowPartial     bool
	ShortageBehavior domain.AllocationShortageBehavior
	RespectHold      bool
	RespectExpiry    bool
	MinShelfLifeDays int
	PriorityOrder    int
	Source           string // "product", "category", "tenant", "system"
}

type AllocationPreferenceRepository interface {
	FindPreference(ctx context.Context, tenantID, warehouseID, categoryID, productID uuid.UUID) (*domain.AllocationPreference, error)
	ListPreferencesByTenant(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.AllocationPreference, error)
	SavePreference(ctx context.Context, pref *domain.AllocationPreference) error
}

type allocationPreferenceRepo struct {
	defaultDB *gorm.DB
}

func NewAllocationPreferenceRepository(db *gorm.DB) AllocationPreferenceRepository {
	return &allocationPreferenceRepo{defaultDB: db}
}

func (r *allocationPreferenceRepo) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *allocationPreferenceRepo) FindPreference(ctx context.Context, tenantID, warehouseID, categoryID, productID uuid.UUID) (*domain.AllocationPreference, error) {
	var pref domain.AllocationPreference
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID)

	if productID != uuid.Nil {
		if err := q.Where("scope_level = 2 AND product_id = ?", productID).First(&pref).Error; err == nil {
			return &pref, nil
		}
	}
	if categoryID != uuid.Nil {
		if err := r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND warehouse_id = ? AND scope_level = 1 AND category_id = ? AND is_active = true", tenantID, warehouseID, categoryID).First(&pref).Error; err == nil {
			return &pref, nil
		}
	}
	if err := r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND warehouse_id = ? AND scope_level = 0 AND is_active = true", tenantID, warehouseID).First(&pref).Error; err == nil {
		return &pref, nil
	}

	return nil, nil
}

func (r *allocationPreferenceRepo) ListPreferencesByTenant(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.AllocationPreference, error) {
	var prefs []domain.AllocationPreference
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID).
		Order("scope_level ASC, priority_order ASC").
		Find(&prefs).Error
	return prefs, err
}

func (r *allocationPreferenceRepo) SavePreference(ctx context.Context, pref *domain.AllocationPreference) error {
	db := r.db(ctx).WithContext(ctx)
	var existing domain.AllocationPreference
	q := db.Where(
		"tenant_id = ? AND warehouse_id = ? AND scope_level = ?",
		pref.TenantID,
		pref.WarehouseID,
		pref.ScopeLevel,
	)
	if pref.CategoryID == nil {
		q = q.Where("category_id IS NULL")
	} else {
		q = q.Where("category_id = ?", *pref.CategoryID)
	}
	if pref.ProductID == nil {
		q = q.Where("product_id IS NULL")
	} else {
		q = q.Where("product_id = ?", *pref.ProductID)
	}

	err := q.First(&existing).Error
	if err == nil {
		pref.ID = existing.ID
		pref.CreatedAt = existing.CreatedAt
		return db.Save(pref).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return db.Create(pref).Error
}

// ---- Allocation Engine Base ----

type BaseAllocationUseCase struct {
	OutboundRepo       repository.OutboundRepository
	WaveRepo           repository.WaveRepository
	AllocationPrefRepo AllocationPreferenceRepository
	StockRepo          inv_repo.StockRepository
	ReservationRepo    inv_repo.ReservationRepository
	MovementRepo       inv_repo.MovementRepository
	OrderRepo          oms_repo.OrderRepository
	OutboxRepo         OutboxSaver
	Uow                transaction.UnitOfWork
	Log                *zap.Logger
}

func (uc *BaseAllocationUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
	payload, _ := json.Marshal(payloadData)
	outbox := &int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		EventPayload:  payload,
		PublishStatus: int_domain.PublishStatusPending,
	}
	return uc.OutboxRepo.Save(ctx, outbox)
}

func allocationStockEligible(balance *inv_domain.InventoryBalance, strategy AllocationStrategyResolution) bool {
	if strategy.RespectHold && !balance.InventoryStatus.IsAvailable() {
		return false
	}
	if strategy.RespectExpiry {
		if balance.IsExpired() {
			return false
		}
		if strategy.MinShelfLifeDays > 0 && balance.ExpiryDate != nil {
			minExpiry := time.Now().UTC().AddDate(0, 0, strategy.MinShelfLifeDays)
			if balance.ExpiryDate.Before(minExpiry) {
				return false
			}
		}
	}
	return balance.QtyAvailable > 0
}

func outboundStagingVirtualBinID(warehouseID uuid.UUID) uuid.UUID {
	return uuid.NewMD5(uuid.NameSpaceOID, []byte("virtual-outbound-staging-"+warehouseID.String()))
}

func prioritizeOutboundStagingBalances(balances []*inv_domain.InventoryBalance, warehouseID uuid.UUID, strategy inv_domain.InventoryStrategy) {
	stagingVirtualBinID := outboundStagingVirtualBinID(warehouseID)
	inv_domain.SortByStrategy(balances, strategy)
	sort.SliceStable(balances, func(i, j int) bool {
		return balances[i].BinLocationID == stagingVirtualBinID && balances[j].BinLocationID != stagingVirtualBinID
	})
}

// ResolveAllocationStrategy determines the allocation strategy using the preference hierarchy:
// 1. Product-level, 2. Category-level, 3. Tenant-level, 4. System default (FIFO)
func (uc *BaseAllocationUseCase) resolveStrategy(ctx context.Context, tenantID, warehouseID, categoryID, productID uuid.UUID) AllocationStrategyResolution {
	defaultStrategy := AllocationStrategyResolution{
		Strategy:         int16(inv_domain.StrategyFIFO),
		AllowPartial:     true,
		ShortageBehavior: domain.AllocShortageBackorder,
		RespectHold:      true,
		RespectExpiry:    true,
		MinShelfLifeDays: 0,
		PriorityOrder:    0,
		Source:           "system",
	}

	pref, err := uc.AllocationPrefRepo.FindPreference(ctx, tenantID, warehouseID, categoryID, productID)
	if err != nil || pref == nil {
		return defaultStrategy
	}

	res := AllocationStrategyResolution{
		Strategy:         pref.AllocationStrategy,
		AllowPartial:     pref.AllowPartialAllocation,
		ShortageBehavior: pref.ShortageBehavior,
		RespectHold:      pref.RespectHold,
		RespectExpiry:    pref.RespectExpiry,
		MinShelfLifeDays: pref.MinShelfLifeDays,
		PriorityOrder:    pref.PriorityOrder,
	}

	switch pref.ScopeLevel {
	case domain.AllocPrefScopeProduct:
		res.Source = "product"
	case domain.AllocPrefScopeCategory:
		res.Source = "category"
	case domain.AllocPrefScopeTenant:
		res.Source = "tenant"
	default:
		res.Source = "tenant"
	}
	if !res.AllowPartial {
		res.ShortageBehavior = domain.AllocShortageBlock
	}
	if res.ShortageBehavior == 0 {
		res.ShortageBehavior = domain.AllocShortageBackorder
	}
	return res
}

func shortageBehaviorName(b domain.AllocationShortageBehavior) string {
	switch b {
	case domain.AllocShortagePartialAllocation:
		return "partial_allocation"
	case domain.AllocShortageBackorder:
		return "backorder"
	case domain.AllocShortageSplitLine:
		return "split_line_backorder"
	case domain.AllocShortageBlock:
		return "block"
	default:
		return "backorder"
	}
}

func shortageReason(backorderQty float64, behavior domain.AllocationShortageBehavior) string {
	if backorderQty <= 0 {
		return ""
	}
	if behavior == domain.AllocShortageBlock {
		return "insufficient_stock_blocked_by_preference"
	}
	return "insufficient_stock"
}

// ---- Evaluate Allocation (preview only, no reservations created) ----

type AllocationLineInput struct {
	ProductID  uuid.UUID  `json:"product_id"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	Qty        float64    `json:"qty"`
}

type EvaluateAllocationInput struct {
	TenantID     uuid.UUID
	WarehouseID  uuid.UUID
	SalesOrderID uuid.UUID
	Lines        []AllocationLineInput
}

type AllocationLineResult struct {
	ProductID        uuid.UUID `json:"product_id"`
	RequestedQty     float64   `json:"requested_qty"`
	AllocatableQty   float64   `json:"allocatable_qty"`
	BackorderQty     float64   `json:"backorder_qty"`
	Strategy         string    `json:"strategy"`
	StrategySource   string    `json:"strategy_source"`
	ShortageBehavior string    `json:"shortage_behavior"`
	ShortageReason   string    `json:"shortage_reason,omitempty"`
}

type EvaluateAllocationOutput struct {
	Allocatable    bool                   `json:"allocatable"`
	Lines          []AllocationLineResult `json:"lines"`
	Strategy       string                 `json:"strategy"`
	StrategySource string                 `json:"strategy_source"`
	BlockedReason  string                 `json:"blocked_reason,omitempty"`
}

type EvaluateAllocationUseCase struct {
	BaseAllocationUseCase
}

func NewEvaluateAllocationUseCase(base BaseAllocationUseCase) *EvaluateAllocationUseCase {
	return &EvaluateAllocationUseCase{BaseAllocationUseCase: base}
}

func (uc *EvaluateAllocationUseCase) Execute(ctx context.Context, input EvaluateAllocationInput) (*EvaluateAllocationOutput, error) {
	// Check if the sales order is on hold
	order, err := uc.OrderRepo.FindByID(ctx, input.TenantID, input.SalesOrderID)
	if err != nil {
		return nil, apperr.ErrNotFound("sales order not found")
	}
	if order.OrderStatus == oms_domain.OrderStatusOnHold {
		return &EvaluateAllocationOutput{
			Allocatable:   false,
			BlockedReason: "order_is_on_hold",
			Lines:         nil,
		}, nil
	}
	if order.ApprovalStatus == oms_domain.ApprovalStatusPending {
		return &EvaluateAllocationOutput{
			Allocatable:   false,
			BlockedReason: "approval_pending",
			Lines:         nil,
		}, nil
	}

	output := &EvaluateAllocationOutput{Lines: make([]AllocationLineResult, 0, len(input.Lines))}
	allAllocatable := true

	for _, line := range input.Lines {
		var categoryID uuid.UUID
		if line.CategoryID != nil {
			categoryID = *line.CategoryID
		}

		strategyRes := uc.resolveStrategy(ctx, input.TenantID, input.WarehouseID, categoryID, line.ProductID)

		// Query available stock
		balances, err := uc.StockRepo.FindAvailableByProductAndWarehouse(ctx, input.TenantID, input.WarehouseID, line.ProductID)
		if err != nil {
			uc.Log.Warn("failed to query stock for allocation evaluation", zap.Error(err), zap.String("product_id", line.ProductID.String()))
			output.Lines = append(output.Lines, AllocationLineResult{
				ProductID:        line.ProductID,
				RequestedQty:     line.Qty,
				AllocatableQty:   0,
				BackorderQty:     line.Qty,
				Strategy:         strategyName(strategyRes.Strategy),
				StrategySource:   strategyRes.Source,
				ShortageBehavior: shortageBehaviorName(strategyRes.ShortageBehavior),
				ShortageReason:   "stock_query_failed",
			})
			allAllocatable = false
			continue
		}

		var totalAvailable float64
		for _, b := range balances {
			if !allocationStockEligible(b, strategyRes) {
				continue
			}
			totalAvailable += b.QtyAvailable
		}

		allocatable := totalAvailable
		backorder := float64(0)
		if allocatable > line.Qty {
			allocatable = line.Qty
		}
		if totalAvailable < line.Qty {
			backorder = line.Qty - totalAvailable
			if strategyRes.ShortageBehavior == domain.AllocShortageBlock {
				allocatable = 0
				backorder = line.Qty
			}
			allAllocatable = false
		}

		output.Lines = append(output.Lines, AllocationLineResult{
			ProductID:        line.ProductID,
			RequestedQty:     line.Qty,
			AllocatableQty:   allocatable,
			BackorderQty:     backorder,
			Strategy:         strategyName(strategyRes.Strategy),
			StrategySource:   strategyRes.Source,
			ShortageBehavior: shortageBehaviorName(strategyRes.ShortageBehavior),
			ShortageReason:   shortageReason(backorder, strategyRes.ShortageBehavior),
		})
	}

	output.Allocatable = allAllocatable
	eventType := "AllocationEvaluated"
	if !allAllocatable {
		eventType = "InventoryAllocationFailed"
	}
	_ = uc.emitOutboxEvent(ctx, input.TenantID, input.SalesOrderID, "SalesOrder", eventType, map[string]any{
		"sales_order_id": input.SalesOrderID.String(),
		"warehouse_id":   input.WarehouseID.String(),
		"allocatable":    allAllocatable,
		"line_count":     len(input.Lines),
	})
	return output, nil
}

// ---- Allocate (creates reservations, outbound header, and events) ----

type AllocateLineInput struct {
	ProductID          uuid.UUID  `json:"product_id"`
	CategoryID         *uuid.UUID `json:"category_id,omitempty"`
	SalesOrderDetailID *uuid.UUID `json:"sales_order_detail_id,omitempty"`
	OrderedQty         float64    `json:"ordered_qty"`
}

type AllocateInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	SalesOrderID     uuid.UUID
	OutboundHeaderID *uuid.UUID
	Strategy         *int16 `json:"strategy,omitempty"`
	Lines            []AllocateLineInput
	UserID           uuid.UUID
}

type AllocateLineResult struct {
	ProductID    uuid.UUID  `json:"product_id"`
	AllocatedQty float64    `json:"allocated_qty"`
	BackorderQty float64    `json:"backorder_qty"`
	AllocationID uuid.UUID  `json:"allocation_id"`
	SourceBinID  *uuid.UUID `json:"source_bin_id,omitempty"`
	BatchNo      string     `json:"batch_no,omitempty"`
}

type AllocateOutput struct {
	OutboundHeaderID  uuid.UUID            `json:"outbound_header_id"`
	OutboundNo        string               `json:"outbound_no"`
	Lines             []AllocateLineResult `json:"lines"`
	Allocated         bool                 `json:"allocated"`
	PartialAllocation bool                 `json:"partial_allocation"`
	ShortageBehavior  string               `json:"shortage_behavior,omitempty"`
	Existing          bool                 `json:"existing"`
}

type AllocateUseCase struct {
	BaseAllocationUseCase
}

func NewAllocateUseCase(base BaseAllocationUseCase) *AllocateUseCase {
	return &AllocateUseCase{BaseAllocationUseCase: base}
}

func (uc *AllocateUseCase) preflightBlockedShortages(ctx context.Context, input AllocateInput) error {
	for _, line := range input.Lines {
		var categoryID uuid.UUID
		if line.CategoryID != nil {
			categoryID = *line.CategoryID
		}
		strategyRes := uc.resolveStrategy(ctx, input.TenantID, input.WarehouseID, categoryID, line.ProductID)
		if strategyRes.ShortageBehavior != domain.AllocShortageBlock {
			continue
		}
		strategy := strategyRes.Strategy
		if input.Strategy != nil {
			strategy = *input.Strategy
		}
		balances, err := uc.StockRepo.FindAvailableByProduct(ctx, input.TenantID, input.WarehouseID, line.ProductID, inv_domain.InventoryStrategy(strategy))
		if err != nil {
			return fmt.Errorf("find available stock for product %s: %w", line.ProductID, err)
		}
		prioritizeOutboundStagingBalances(balances, input.WarehouseID, inv_domain.InventoryStrategy(strategy))
		var eligibleAvailable float64
		for _, b := range balances {
			if allocationStockEligible(b, strategyRes) {
				eligibleAvailable += b.QtyAvailable
			}
		}
		if eligibleAvailable < line.OrderedQty {
			_ = uc.emitOutboxEvent(ctx, input.TenantID, input.SalesOrderID, "SalesOrder", "InventoryAllocationFailed", map[string]any{
				"sales_order_id":    input.SalesOrderID.String(),
				"warehouse_id":      input.WarehouseID.String(),
				"product_id":        line.ProductID.String(),
				"requested_qty":     line.OrderedQty,
				"available_qty":     eligibleAvailable,
				"shortage_qty":      line.OrderedQty - eligibleAvailable,
				"shortage_behavior": shortageBehaviorName(strategyRes.ShortageBehavior),
				"failure_reason":    "insufficient_stock_blocked_by_preference",
				"strategy":          strategyName(strategy),
				"strategy_source":   strategyRes.Source,
			})
			return apperr.ErrConflict("cannot allocate: insufficient stock and tenant preference blocks allocation")
		}
	}
	return nil
}

func (uc *AllocateUseCase) Execute(ctx context.Context, input AllocateInput) (*AllocateOutput, error) {
	// Check order status
	order, err := uc.OrderRepo.FindByID(ctx, input.TenantID, input.SalesOrderID)
	if err != nil {
		return nil, apperr.ErrNotFound("sales order not found")
	}
	if order.OrderStatus == oms_domain.OrderStatusOnHold {
		return nil, apperr.ErrConflict("cannot allocate: order is on hold")
	}
	if order.ApprovalStatus == oms_domain.ApprovalStatusPending {
		return nil, apperr.ErrConflict("cannot allocate: order approval is pending")
	}
	if order.OrderStatus == oms_domain.OrderStatusCancelled {
		return nil, apperr.ErrConflict("cannot allocate: order is cancelled")
	}

	output := &AllocateOutput{Lines: make([]AllocateLineResult, 0, len(input.Lines))}

	if input.OutboundHeaderID == nil {
		existing, err := uc.OutboundRepo.FindHeaderBySalesOrderID(ctx, input.TenantID, input.SalesOrderID)
		if err == nil && existing != nil && existing.OutboundStatus != domain.OutboundStatusShipped {
			if existing.WarehouseID != input.WarehouseID {
				return nil, apperr.ErrConflict("sales order already has an outbound request in another warehouse")
			}
			output.OutboundHeaderID = existing.ID
			output.OutboundNo = existing.OutboundNo
			output.Existing = true
			output.Allocated = existing.OutboundStatus != domain.OutboundStatusDraft
			for _, detail := range existing.Details {
				output.Lines = append(output.Lines, AllocateLineResult{
					ProductID:    detail.ProductID,
					AllocatedQty: detail.OrderedQty,
					BackorderQty: 0,
					AllocationID: detail.ID,
					SourceBinID:  detail.SourceBinID,
					BatchNo:      detail.BatchNo,
				})
			}
			return output, nil
		}
	}

	if order.OrderStatus != oms_domain.OrderStatusApproved &&
		order.OrderStatus != oms_domain.OrderStatusPartiallyAllocated &&
		order.OrderStatus != oms_domain.OrderStatusPartiallyShipped &&
		order.OrderStatus != oms_domain.OrderStatusPartiallyDelivered &&
		order.OrderStatus != oms_domain.OrderStatusBackordered {
		return nil, apperr.ErrConflict("sales order is not eligible for outbound or backorder allocation")
	}

	if err := uc.preflightBlockedShortages(ctx, input); err != nil {
		return nil, err
	}

	err = uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		if order.OrderStatus == oms_domain.OrderStatusBackordered ||
			order.OrderStatus == oms_domain.OrderStatusPartiallyDelivered ||
			order.OrderStatus == oms_domain.OrderStatusPartiallyShipped {
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, input.SalesOrderID, "SalesOrder", "BackorderReallocationRequested", map[string]any{
				"sales_order_id": input.SalesOrderID.String(),
				"warehouse_id":   input.WarehouseID.String(),
			})
		}
		outboundHeader := &domain.OutboundHeader{}
		if input.OutboundHeaderID != nil {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, *input.OutboundHeaderID)
			if err != nil {
				return apperr.ErrNotFound("outbound header not found")
			}
			if header.TenantID != input.TenantID {
				return apperr.ErrForbidden("tenant mismatch")
			}
			if header.SalesOrderID == nil || *header.SalesOrderID != input.SalesOrderID {
				return apperr.ErrConflict("outbound is not linked to the selected sales order")
			}
			if header.OutboundStatus != domain.OutboundStatusDraft {
				return apperr.ErrConflict("only draft outbound orders can be allocated from this screen")
			}
			outboundHeader = header
			outboundHeader.ApprovalStatus = domain.OutboundApprovalNotRequired
			for i := range outboundHeader.Details {
				if outboundHeader.Details[i].LineStatus != domain.OutboundLineShipped {
					outboundHeader.Details[i].LineStatus = domain.OutboundLineCancelled
					if err := uc.OutboundRepo.UpdateDetail(txCtx, &outboundHeader.Details[i]); err != nil {
						return fmt.Errorf("cancel draft outbound detail: %w", err)
					}
				}
			}
		} else {
			outboundHeader = &domain.OutboundHeader{
				ID:             uuid.New(),
				TenantID:       input.TenantID,
				WarehouseID:    input.WarehouseID,
				OutboundNo:     GenerateOutboundNo(now),
				OutboundType:   domain.OutboundTypeSalesOrder,
				OutboundStatus: domain.OutboundStatusConfirmed,
				Priority:       int16(order.PriorityLevel),
				SalesOrderID:   &input.SalesOrderID,
				CustomerID:     &order.CustomerID,
				ApprovalStatus: domain.OutboundApprovalNotRequired,
				CreatedBy:      &input.UserID,
				CreatedAt:      now,
				UpdatedAt:      now,
			}
			if err := uc.OutboundRepo.SaveHeader(txCtx, outboundHeader); err != nil {
				return fmt.Errorf("save outbound header: %w", err)
			}
		}

		output.OutboundHeaderID = outboundHeader.ID
		output.OutboundNo = outboundHeader.OutboundNo

		allAllocated := true
		partialAllocation := false
		omsAllocations := make([]oms_domain.Allocation, 0, len(input.Lines))

		for i, line := range input.Lines {
			orderDetail := findOrderDetailForAllocation(order, line)
			if orderDetail != nil && order.OrderStatus != oms_domain.OrderStatusApproved {
				if orderDetail.BackorderQty <= 0 {
					return apperr.ErrConflict("sales order line has no open backorder quantity")
				}
				if line.OrderedQty > orderDetail.BackorderQty {
					return apperr.ErrConflict("reallocation quantity exceeds open backorder quantity")
				}
			}
			var categoryID uuid.UUID
			if line.CategoryID != nil {
				categoryID = *line.CategoryID
			}

			strategyRes := uc.resolveStrategy(txCtx, input.TenantID, input.WarehouseID, categoryID, line.ProductID)
			strategy := strategyRes.Strategy
			if input.Strategy != nil {
				strategy = *input.Strategy // Override from request
			}

			balances, err := uc.StockRepo.FindAvailableByProduct(txCtx, input.TenantID, input.WarehouseID, line.ProductID, inv_domain.InventoryStrategy(strategy))
			if err != nil {
				return fmt.Errorf("find available stock for product %s: %w", line.ProductID, err)
			}

			// Outbound staging (including cross-docked stock) must always be consumed before deep storage,
			// then each group follows the selected FEFO/FIFO/LIFO strategy.
			prioritizeOutboundStagingBalances(balances, input.WarehouseID, inv_domain.InventoryStrategy(strategy))

			var eligibleAvailable float64
			for _, b := range balances {
				if allocationStockEligible(b, strategyRes) {
					eligibleAvailable += b.QtyAvailable
				}
			}

			remainingQty := line.OrderedQty
			var totalAllocated float64
			var sourceBinID *uuid.UUID
			var batchNo string

			if strategyRes.ShortageBehavior == domain.AllocShortageBlock && eligibleAvailable < line.OrderedQty {
				return apperr.ErrConflict("cannot allocate: insufficient stock and tenant preference blocks allocation")
			}

			for _, b := range balances {
				if remainingQty <= 0 {
					break
				}
				if !allocationStockEligible(b, strategyRes) {
					continue
				}

				allocateFromBin := b.QtyAvailable
				if allocateFromBin > remainingQty {
					allocateFromBin = remainingQty
				}

				if err := b.Reserve(allocateFromBin); err != nil {
					continue
				}

				if err := uc.StockRepo.UpdateBalance(txCtx, b); err != nil {
					return fmt.Errorf("update stock balance: %w", err)
				}

				reservation := inv_domain.NewReservation(
					input.TenantID, input.WarehouseID, line.ProductID, outboundHeader.ID,
					inv_domain.SourceDocSalesOrder, allocateFromBin, b.BatchNo, b.SerialNo, b.ExpiryDate, &input.UserID,
				)
				binID := b.BinLocationID
				reservation.SourceBinID = &binID
				if err := uc.ReservationRepo.Save(txCtx, reservation); err != nil {
					return fmt.Errorf("save reservation: %w", err)
				}

				movement := inv_domain.NewInventoryMovement(
					input.TenantID,
					input.WarehouseID,
					line.ProductID,
					outboundHeader.ID,
					fmt.Sprintf("RSV-%s", reservation.ID.String()),
					inv_domain.MovementTypeReservation,
					inv_domain.ReferenceTypeOutbound,
					&binID,
					binID,
					b.InventoryStatus,
					b.BatchNo,
					b.SerialNo,
					allocateFromBin,
					"EA",
					now,
					&input.UserID,
				)
				if err := uc.MovementRepo.Append(txCtx, movement); err != nil {
					return fmt.Errorf("append reservation movement: %w", err)
				}

				if sourceBinID == nil {
					sourceBinID = &binID
					batchNo = b.BatchNo
				}

				totalAllocated += allocateFromBin
				remainingQty -= allocateFromBin
			}

			backorderQty := line.OrderedQty - totalAllocated
			if backorderQty > 0 {
				partialAllocation = true
				allAllocated = false
				if output.ShortageBehavior == "" {
					output.ShortageBehavior = shortageBehaviorName(strategyRes.ShortageBehavior)
				}
				_ = uc.emitOutboxEvent(txCtx, input.TenantID, input.SalesOrderID, "SalesOrder", "BackorderCreated", map[string]any{
					"sales_order_id": input.SalesOrderID.String(),
					"product_id":     line.ProductID.String(),
					"backorder_qty":  backorderQty,
				})
			}

			if orderDetail != nil {
				orderDetail.AllocatedQty += totalAllocated
				orderDetail.BackorderQty = backorderQty
				orderDetail.LineStatus = omsAllocationLineStatus(orderDetail.AllocatedQty, orderDetail.OrderedQty)
				if orderDetail.BackorderQty > 0 {
					orderDetail.LineStatus = oms_domain.LineStatusBackordered
				} else if orderDetail.DeliveredQty > 0 && orderDetail.DeliveredQty < orderDetail.OrderedQty-orderDetail.CancelledQty {
					orderDetail.LineStatus = oms_domain.LineStatusPartiallyDelivered
				}
				if err := uc.OrderRepo.UpdateSalesOrderDetailAllocation(txCtx, orderDetail); err != nil {
					return fmt.Errorf("update sales order detail allocation: %w", err)
				}
			}

			if totalAllocated <= 0 {
				output.Lines = append(output.Lines, AllocateLineResult{
					ProductID:    line.ProductID,
					AllocatedQty: 0,
					BackorderQty: backorderQty,
				})
				continue
			}

			lineNo := i + 1
			detailOrderedQty := totalAllocated
			allocationID := uuid.New()
			outboundDetail := &domain.OutboundDetail{
				ID:                 uuid.New(),
				TenantID:           input.TenantID,
				OutboundHeaderID:   outboundHeader.ID,
				LineNo:             lineNo,
				ProductID:          line.ProductID,
				SalesOrderDetailID: line.SalesOrderDetailID,
				OrderedQty:         detailOrderedQty,
				PickedQty:          0,
				ShippedQty:         0,
				SourceBinID:        sourceBinID,
				BatchNo:            batchNo,
				LineStatus:         domain.OutboundLineAllocated,
				AllocationStrategy: &strategy,
				AllocationID:       &allocationID,
			}
			if backorderQty == 0 {
				outboundDetail.LineStatus = domain.OutboundLineAllocated
			} else {
				outboundDetail.LineStatus = domain.OutboundLinePartial
			}
			if backorderQty > 0 {
				outboundDetail.ExtensionData, _ = json.Marshal(map[string]any{
					"shortage_behavior": shortageBehaviorName(strategyRes.ShortageBehavior),
					"shortage_qty":      backorderQty,
					"requested_qty":     line.OrderedQty,
					"allocated_qty":     totalAllocated,
					"reason":            "insufficient_stock",
				})
			}

			if err := uc.OutboundRepo.SaveDetail(txCtx, outboundDetail); err != nil {
				return fmt.Errorf("save outbound detail: %w", err)
			}
			omsStrategy := oms_domain.AllocationStrategy(strategy)
			omsAllocations = append(omsAllocations, oms_domain.Allocation{
				ID:                 allocationID,
				TenantID:           input.TenantID,
				SalesOrderID:       input.SalesOrderID,
				SalesOrderDetailID: line.SalesOrderDetailID,
				ProductID:          line.ProductID,
				WarehouseID:        input.WarehouseID,
				AllocatedQty:       totalAllocated,
				BackorderQty:       backorderQty,
				AllocationStatus:   oms_domain.AllocationStatusAllocated,
				AllocationStrategy: &omsStrategy,
				OutboundHeaderID:   &outboundHeader.ID,
				AllocatedAt:        now,
			})
			if totalAllocated > 0 && orderDetail != nil && orderDetail.BackorderQty == 0 && order.OrderStatus != oms_domain.OrderStatusApproved {
				_ = uc.emitOutboxEvent(txCtx, input.TenantID, input.SalesOrderID, "SalesOrder", "BackorderAllocated", map[string]any{
					"sales_order_id":        input.SalesOrderID.String(),
					"sales_order_detail_id": orderDetail.ID.String(),
					"product_id":            line.ProductID.String(),
					"allocated_qty":         totalAllocated,
					"outbound_header_id":    outboundHeader.ID.String(),
				})
			}

			if strategyRes.ShortageBehavior == domain.AllocShortageSplitLine && backorderQty > 0 {
				shortageDetail := &domain.OutboundDetail{
					ID:                 uuid.New(),
					TenantID:           input.TenantID,
					OutboundHeaderID:   outboundHeader.ID,
					LineNo:             (i + 1) * 1000,
					ProductID:          line.ProductID,
					SalesOrderDetailID: line.SalesOrderDetailID,
					OrderedQty:         backorderQty,
					PickedQty:          0,
					ShippedQty:         0,
					LineStatus:         domain.OutboundLineOpen,
					AllocationStrategy: &strategy,
				}
				shortageDetail.ExtensionData, _ = json.Marshal(map[string]any{
					"shortage_behavior": shortageBehaviorName(strategyRes.ShortageBehavior),
					"shortage_qty":      backorderQty,
					"parent_line_no":    lineNo,
					"reason":            "insufficient_stock",
				})
				if err := uc.OutboundRepo.SaveDetail(txCtx, shortageDetail); err != nil {
					return fmt.Errorf("save split shortage detail: %w", err)
				}
			}

			output.Lines = append(output.Lines, AllocateLineResult{
				ProductID:    line.ProductID,
				AllocatedQty: totalAllocated,
				BackorderQty: backorderQty,
				AllocationID: allocationID,
				SourceBinID:  sourceBinID,
				BatchNo:      batchNo,
			})
		}

		if len(omsAllocations) == 0 {
			return apperr.ErrConflict("cannot allocate: no stock available for outbound creation")
		}

		if err := uc.OrderRepo.SaveAllocations(txCtx, omsAllocations); err != nil {
			return fmt.Errorf("save oms allocations: %w", err)
		}

		outboundHeader.OutboundStatus = domain.OutboundStatusConfirmed
		if !allAllocated {
			outboundHeader.OutboundStatus = domain.OutboundStatusConfirmed // partial still confirmed
		}
		if err := uc.OutboundRepo.UpdateHeader(txCtx, outboundHeader); err != nil {
			return fmt.Errorf("update outbound header: %w", err)
		}

		output.Allocated = allAllocated
		output.PartialAllocation = partialAllocation
		newOrderStatus := oms_domain.OrderStatusAllocated
		if partialAllocation {
			newOrderStatus = oms_domain.OrderStatusPartiallyAllocated
		} else {
			for _, detail := range order.Details {
				if detail.DeliveredQty > 0 && detail.DeliveredQty < detail.OrderedQty-detail.CancelledQty {
					newOrderStatus = oms_domain.OrderStatusPartiallyDelivered
					break
				}
				if detail.ShippedQty > 0 && detail.ShippedQty < detail.OrderedQty-detail.CancelledQty {
					newOrderStatus = oms_domain.OrderStatusPartiallyShipped
				}
			}
		}
		if err := uc.OrderRepo.UpdateSalesOrderStatus(txCtx, input.TenantID, input.SalesOrderID, newOrderStatus); err != nil {
			return fmt.Errorf("update sales order allocation status: %w", err)
		}

		// Emit Allocation Event
		eventType := "InventoryAllocated"
		if !allAllocated {
			eventType = "InventoryAllocationFailed"
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, outboundHeader.ID, "OutboundHeader", eventType, map[string]any{
			"outbound_header_id": outboundHeader.ID,
			"outbound_no":        outboundHeader.OutboundNo,
			"sales_order_id":     input.SalesOrderID.String(),
			"fully_allocated":    allAllocated,
			"partial":            partialAllocation,
			"shortage_behavior":  output.ShortageBehavior,
		})

		return nil
	})

	if err != nil {
		log := uc.Log
		if log == nil {
			log = zap.L()
		}
		log.Error("allocation use case failed",
			zap.Error(err),
			zap.String("tenant_id", input.TenantID.String()),
			zap.String("warehouse_id", input.WarehouseID.String()),
			zap.String("sales_order_id", input.SalesOrderID.String()),
			zap.Int("line_count", len(input.Lines)),
		)
	}
	return output, err
}

func GenerateOutboundNo(now time.Time) string {
	return fmt.Sprintf("OB-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000)
}

func findOrderDetailForAllocation(order *oms_domain.SalesOrder, line AllocateLineInput) *oms_domain.SalesOrderDetail {
	for i := range order.Details {
		detail := &order.Details[i]
		if line.SalesOrderDetailID != nil && detail.ID == *line.SalesOrderDetailID {
			return detail
		}
		if line.SalesOrderDetailID == nil && detail.ProductID == line.ProductID {
			return detail
		}
	}
	return nil
}

func omsAllocationLineStatus(allocated, ordered float64) oms_domain.LineStatus {
	if allocated <= 0 {
		return oms_domain.LineStatusBackordered
	}
	if allocated >= ordered {
		return oms_domain.LineStatusAllocated
	}
	return oms_domain.LineStatusPartiallyAllocated
}

// ---- Release Allocation ----

type ReleaseAllocationInput struct {
	TenantID         uuid.UUID
	WarehouseID      uuid.UUID
	OutboundHeaderID uuid.UUID
	UserID           uuid.UUID
}

type ReleaseAllocationOutput struct {
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
	Status           string    `json:"status"`
}

type ReleaseAllocationUseCase struct {
	BaseAllocationUseCase
}

func NewReleaseAllocationUseCase(base BaseAllocationUseCase) *ReleaseAllocationUseCase {
	return &ReleaseAllocationUseCase{BaseAllocationUseCase: base}
}

func (uc *ReleaseAllocationUseCase) Execute(ctx context.Context, input ReleaseAllocationInput) (*ReleaseAllocationOutput, error) {
	var output ReleaseAllocationOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		header, err := uc.OutboundRepo.FindHeaderByID(txCtx, input.OutboundHeaderID)
		if err != nil {
			return apperr.ErrNotFound("outbound header not found")
		}
		if header.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}

		if header.OutboundStatus != domain.OutboundStatusConfirmed {
			return apperr.ErrConflict("can only release allocation for confirmed outbound")
		}

		header.OutboundStatus = domain.OutboundStatusCancelled
		now := time.Now().UTC()
		header.CancelledAt = &now
		header.CancelledBy = &input.UserID
		cancelReason := "allocation released"
		header.CancelReason = &cancelReason

		if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
			return fmt.Errorf("update outbound header: %w", err)
		}

		// Release all reservations for this outbound
		reservations, err := uc.ReservationRepo.FindBySourceDocument(txCtx, input.TenantID, input.WarehouseID, header.ID)
		if err != nil {
			return fmt.Errorf("find reservations: %w", err)
		}

		for _, res := range reservations {
			if res.SourceBinID == nil {
				uc.Log.Warn("reservation has no source bin; skipping exact release", zap.String("reservation_id", res.ID.String()))
				continue
			}
			b, err := uc.StockRepo.FindForUpdate(txCtx, res.TenantID, res.WarehouseID, res.ProductID, *res.SourceBinID, inv_domain.InventoryStatusAvailable, res.BatchNo, res.SerialNo)
			if err != nil {
				return fmt.Errorf("find reserved stock for release: %w", err)
			}
			if err := b.ReleaseAllocation(res.QtyReserved); err != nil {
				return fmt.Errorf("release allocation: %w", err)
			}
			if err := uc.StockRepo.UpdateBalance(txCtx, b); err != nil {
				return fmt.Errorf("update stock balance on release: %w", err)
			}
			movement := inv_domain.NewInventoryMovement(
				input.TenantID,
				input.WarehouseID,
				res.ProductID,
				header.ID,
				fmt.Sprintf("REL-%s-%d", now.Format("20060102"), time.Now().UnixNano()%100000),
				inv_domain.MovementTypeRelease,
				inv_domain.ReferenceTypeOutbound,
				res.SourceBinID,
				*res.SourceBinID,
				b.InventoryStatus,
				res.BatchNo,
				res.SerialNo,
				res.QtyReserved,
				"EA",
				now,
				&input.UserID,
			)
			if err := uc.MovementRepo.Append(txCtx, movement); err != nil {
				return fmt.Errorf("append release movement: %w", err)
			}
		}

		if err := uc.ReservationRepo.ReleaseBySourceDocument(txCtx, input.TenantID, input.WarehouseID, header.ID); err != nil {
			return fmt.Errorf("release reservations: %w", err)
		}

		output.OutboundHeaderID = header.ID
		output.Status = "released"

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, header.ID, "OutboundHeader", "AllocationReleased", map[string]any{
			"outbound_header_id": header.ID,
			"outbound_no":        header.OutboundNo,
		})

		return nil
	})

	return &output, err
}

// ---- Get Allocation by Order ----

type GetAllocationOutput struct {
	OutboundHeader *domain.OutboundHeader `json:"outbound_header"`
}

type GetAllocationByOrderUseCase struct {
	BaseAllocationUseCase
}

func NewGetAllocationByOrderUseCase(base BaseAllocationUseCase) *GetAllocationByOrderUseCase {
	return &GetAllocationByOrderUseCase{BaseAllocationUseCase: base}
}

func (uc *GetAllocationByOrderUseCase) Execute(ctx context.Context, tenantID, warehouseID, salesOrderID uuid.UUID) (*GetAllocationOutput, error) {
	header, err := uc.OutboundRepo.FindHeaderBySalesOrderID(ctx, tenantID, salesOrderID)
	if err != nil {
		return &GetAllocationOutput{}, nil
	}

	result := &GetAllocationOutput{
		OutboundHeader: header,
	}

	return result, nil
}

// ---- Get Outbound by ID ----

type GetOutboundByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetOutboundByIDOutput struct {
	Outbound *domain.OutboundHeader `json:"outbound"`
}

type GetOutboundByIDUseCase struct {
	BaseAllocationUseCase
}

func NewGetOutboundByIDUseCase(base BaseAllocationUseCase) *GetOutboundByIDUseCase {
	return &GetOutboundByIDUseCase{BaseAllocationUseCase: base}
}

func (uc *GetOutboundByIDUseCase) Execute(ctx context.Context, input GetOutboundByIDInput) (*GetOutboundByIDOutput, error) {
	header, err := uc.OutboundRepo.FindHeaderByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("outbound not found")
	}
	if header.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	return &GetOutboundByIDOutput{Outbound: header}, nil
}

// ---- List Outbounds ----

type ListOutboundsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.OutboundStatus
}

type ListOutboundsOutput struct {
	Outbounds []*domain.OutboundHeader `json:"outbounds"`
	Total     int64                    `json:"total"`
}

type ListOutboundsUseCase struct {
	BaseAllocationUseCase
}

func NewListOutboundsUseCase(base BaseAllocationUseCase) *ListOutboundsUseCase {
	return &ListOutboundsUseCase{BaseAllocationUseCase: base}
}

func (uc *ListOutboundsUseCase) Execute(ctx context.Context, input ListOutboundsInput) (*ListOutboundsOutput, error) {
	rows, total, err := uc.OutboundRepo.ListHeaders(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListOutboundsOutput{Outbounds: rows, Total: total}, nil
}

// ---- Upsert Allocation Preference ----

type UpsertAllocationPreferenceInput struct {
	TenantID               uuid.UUID  `json:"tenant_id"`
	WarehouseID            uuid.UUID  `json:"warehouse_id"`
	ScopeLevel             int16      `json:"scope_level"`
	CategoryID             *uuid.UUID `json:"category_id,omitempty"`
	ProductID              *uuid.UUID `json:"product_id,omitempty"`
	AllocationStrategy     int16      `json:"allocation_strategy"`
	AllowPartialAllocation bool       `json:"allow_partial_allocation"`
	ShortageBehavior       int16      `json:"shortage_behavior"`
	RespectHold            bool       `json:"respect_hold"`
	RespectExpiry          bool       `json:"respect_expiry"`
	MinShelfLifeDays       int        `json:"min_shelf_life_days"`
	PriorityOrder          int        `json:"priority_order"`
}

type UpsertAllocationPreferenceOutput struct {
	Preference *domain.AllocationPreference `json:"preference"`
}

type UpsertAllocationPreferenceUseCase struct {
	BaseAllocationUseCase
}

func NewUpsertAllocationPreferenceUseCase(base BaseAllocationUseCase) *UpsertAllocationPreferenceUseCase {
	return &UpsertAllocationPreferenceUseCase{BaseAllocationUseCase: base}
}

func (uc *UpsertAllocationPreferenceUseCase) Execute(ctx context.Context, input UpsertAllocationPreferenceInput) (*UpsertAllocationPreferenceOutput, error) {
	shortageBehavior := domain.AllocationShortageBehavior(input.ShortageBehavior)
	if shortageBehavior == 0 {
		shortageBehavior = domain.AllocShortageBackorder
	}
	if !input.AllowPartialAllocation {
		shortageBehavior = domain.AllocShortageBlock
	}
	pref := &domain.AllocationPreference{
		ID:                     uuid.New(),
		TenantID:               input.TenantID,
		WarehouseID:            input.WarehouseID,
		ScopeLevel:             domain.AllocationPreferenceScope(input.ScopeLevel),
		CategoryID:             input.CategoryID,
		ProductID:              input.ProductID,
		AllocationStrategy:     input.AllocationStrategy,
		AllowPartialAllocation: input.AllowPartialAllocation,
		ShortageBehavior:       shortageBehavior,
		RespectHold:            input.RespectHold,
		RespectExpiry:          input.RespectExpiry,
		MinShelfLifeDays:       input.MinShelfLifeDays,
		PriorityOrder:          input.PriorityOrder,
		IsActive:               true,
		CreatedAt:              time.Now().UTC(),
		UpdatedAt:              time.Now().UTC(),
	}

	if err := uc.AllocationPrefRepo.SavePreference(ctx, pref); err != nil {
		return nil, err
	}

	return &UpsertAllocationPreferenceOutput{Preference: pref}, nil
}

// ---- List Allocation Preferences ----

type ListAllocationPreferencesOutput struct {
	Preferences []domain.AllocationPreference `json:"preferences"`
}

type ListAllocationPreferencesUseCase struct {
	BaseAllocationUseCase
}

func NewListAllocationPreferencesUseCase(base BaseAllocationUseCase) *ListAllocationPreferencesUseCase {
	return &ListAllocationPreferencesUseCase{BaseAllocationUseCase: base}
}

func (uc *ListAllocationPreferencesUseCase) Execute(ctx context.Context, tenantID, warehouseID uuid.UUID) (*ListAllocationPreferencesOutput, error) {
	prefs, err := uc.AllocationPrefRepo.ListPreferencesByTenant(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	return &ListAllocationPreferencesOutput{Preferences: prefs}, nil
}

func strategyName(s int16) string {
	switch s {
	case int16(inv_domain.StrategyFEFO):
		return "FEFO"
	case int16(inv_domain.StrategyFIFO):
		return "FIFO"
	case int16(inv_domain.StrategyLIFO):
		return "LIFO"
	default:
		return "FIFO"
	}
}
