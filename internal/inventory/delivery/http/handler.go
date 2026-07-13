// Package http contains Inventory HTTP handlers and route registration.
package http

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all Inventory HTTP handlers.
type Handler struct {
	getBalanceUC        *usecase.GetBalanceUseCase
	reserveStockUC      *usecase.ReserveStockUseCase
	availabilityQueryUC *usecase.AvailabilityQueryUseCase
	compensateUC        *usecase.CompensateMovementUseCase
	listMovementsUC     *usecase.ListMovementsUseCase
	cycleCountService   *usecase.CycleCountService
	adjustmentService   *usecase.StockAdjustmentService
	holdService         *usecase.InventoryHoldService
	db                  *gorm.DB
}

// NewHandler creates a new Inventory Handler.
func NewHandler(
	getUC *usecase.GetBalanceUseCase,
	reserveUC *usecase.ReserveStockUseCase,
	availabilityQueryUC *usecase.AvailabilityQueryUseCase,
	compensateUC *usecase.CompensateMovementUseCase,
	listMovementsUC *usecase.ListMovementsUseCase,
	cycleCountService *usecase.CycleCountService,
	adjustmentService *usecase.StockAdjustmentService,
	holdService *usecase.InventoryHoldService,
	db *gorm.DB,
) *Handler {
	return &Handler{
		getBalanceUC:        getUC,
		reserveStockUC:      reserveUC,
		availabilityQueryUC: availabilityQueryUC,
		compensateUC:        compensateUC,
		listMovementsUC:     listMovementsUC,
		cycleCountService:   cycleCountService,
		adjustmentService:   adjustmentService,
		holdService:         holdService,
		db:                  db,
	}
}

// ---- Response DTOs --------------------------------------------------------

type StockSummaryResponse struct {
	TenantID     uuid.UUID `json:"tenant_id"`
	WarehouseID  uuid.UUID `json:"warehouse_id"`
	ProductID    uuid.UUID `json:"product_id"`
	QtyOnHand    float64   `json:"qty_on_hand"`
	QtyAllocated float64   `json:"qty_allocated"`
	QtyAvailable float64   `json:"qty_available"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type StockBinBalanceResponse struct {
	TenantID            uuid.UUID `json:"tenant_id"`
	WarehouseID         uuid.UUID `json:"warehouse_id"`
	ProductID           uuid.UUID `json:"product_id"`
	BinLocationID       uuid.UUID `json:"bin_location_id"`
	BinCode             string    `json:"bin_code"`
	ZoneCode            string    `json:"zone_code"`
	Aisle               string    `json:"aisle"`
	Rack                string    `json:"rack"`
	LevelNo             string    `json:"level_no"`
	PositionNo          string    `json:"position_no"`
	InventoryStatus     int16     `json:"inventory_status"`
	InventoryStatusName string    `json:"inventory_status_name"`
	BatchNo             string    `json:"batch_no"`
	SerialNo            string    `json:"serial_no"`
	QtyOnHand           float64   `json:"qty_on_hand"`
	QtyAllocated        float64   `json:"qty_allocated"`
	QtyAvailable        float64   `json:"qty_available"`
}

type WarehouseBinLocationResponse struct {
	ID                    uuid.UUID `json:"id"`
	TenantID              uuid.UUID `json:"tenant_id"`
	WarehouseID           uuid.UUID `json:"warehouse_id"`
	BinCode               string    `json:"bin_code"`
	Aisle                 string    `json:"aisle"`
	Rack                  string    `json:"rack"`
	LevelNo               string    `json:"level_no"`
	PositionNo            string    `json:"position_no"`
	BinType               int16     `json:"bin_type"`
	CapacityVolume        float64   `json:"capacity_volume"`
	CapacityWeight        float64   `json:"capacity_weight"`
	IsPickable            bool      `json:"is_pickable"`
	IsActive              bool      `json:"is_active"`
	PickSequence          *int      `json:"pick_sequence,omitempty"`
	PutawayPriority       *int      `json:"putaway_priority,omitempty"`
	ReplenishmentPriority *int      `json:"replenishment_priority,omitempty"`
}

type BinLocationRequest struct {
	BinCode               string  `json:"bin_code" validate:"required,min=1,max=50"`
	Aisle                 string  `json:"aisle" validate:"max=20"`
	Rack                  string  `json:"rack" validate:"max=20"`
	LevelNo               string  `json:"level_no" validate:"max=20"`
	PositionNo            string  `json:"position_no" validate:"max=20"`
	BinType               int16   `json:"bin_type"`
	CapacityVolume        float64 `json:"capacity_volume"`
	CapacityWeight        float64 `json:"capacity_weight"`
	IsPickable            *bool   `json:"is_pickable"`
	IsActive              *bool   `json:"is_active"`
	PickSequence          *int    `json:"pick_sequence"`
	PutawayPriority       *int    `json:"putaway_priority"`
	ReplenishmentPriority *int    `json:"replenishment_priority"`
}

type AvailabilityResponse struct {
	TenantID          uuid.UUID `json:"tenant_id"`
	WarehouseID       uuid.UUID `json:"warehouse_id"`
	ProductID         uuid.UUID `json:"product_id"`
	TotalQtyOnHand    float64   `json:"total_qty_on_hand"`
	TotalQtyAllocated float64   `json:"total_qty_allocated"`
	AllocatableQty    float64   `json:"allocatable_qty"`
	LastCalculatedAt  time.Time `json:"last_calculated_at"`
}

type MovementResponse struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	WarehouseID     uuid.UUID  `json:"warehouse_id"`
	MovementNo      string     `json:"movement_no"`
	MovementType    int16      `json:"movement_type"`
	ReferenceType   int16      `json:"reference_type"`
	ReferenceID     uuid.UUID  `json:"reference_id"`
	ProductID       uuid.UUID  `json:"product_id"`
	SourceBinID     *uuid.UUID `json:"source_bin_id"`
	TargetBinID     uuid.UUID  `json:"target_bin_id"`
	InventoryStatus int16      `json:"inventory_status"`
	BatchNo         string     `json:"batch_no"`
	SerialNo        string     `json:"serial_no"`
	Qty             float64    `json:"qty"`
	UOM             string     `json:"uom"`
	MovementDate    time.Time  `json:"movement_date"`
	CreatedBy       *uuid.UUID `json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
}

type CycleCountDetailResponse struct {
	ID              uuid.UUID  `json:"id"`
	ProductID       uuid.UUID  `json:"product_id"`
	BinLocationID   uuid.UUID  `json:"bin_location_id"`
	BatchNo         string     `json:"batch_no"`
	SerialNo        string     `json:"serial_no"`
	InventoryStatus int16      `json:"inventory_status"`
	ExpectedQty     *float64   `json:"expected_qty,omitempty"`
	CountedQty      *float64   `json:"counted_qty,omitempty"`
	VarianceQty     *float64   `json:"variance_qty,omitempty"`
	CountSequence   int        `json:"count_sequence"`
	FirstCountQty   *float64   `json:"first_count_qty,omitempty"`
	VarianceReason  string     `json:"variance_reason,omitempty"`
	CountedAt       *time.Time `json:"counted_at,omitempty"`
}

type CycleCountResponse struct {
	ID                uuid.UUID                  `json:"id"`
	CycleCountNo      string                     `json:"cycle_count_no"`
	CountStatus       int16                      `json:"count_status"`
	CountType         string                     `json:"count_type"`
	ABCClass          string                     `json:"abc_class,omitempty"`
	FrequencyDays     int                        `json:"frequency_days,omitempty"`
	NextCountDue      *time.Time                 `json:"next_count_due,omitempty"`
	BlindCount        bool                       `json:"blind_count"`
	VarianceTolerance float64                    `json:"variance_tolerance"`
	ScheduledDate     *time.Time                 `json:"scheduled_date,omitempty"`
	CountedBy         *uuid.UUID                 `json:"counted_by,omitempty"`
	ApprovedBy        *uuid.UUID                 `json:"approved_by,omitempty"`
	ReleasedAt        *time.Time                 `json:"released_at,omitempty"`
	ApprovedAt        *time.Time                 `json:"approved_at,omitempty"`
	PostedAt          *time.Time                 `json:"posted_at,omitempty"`
	CreatedAt         time.Time                  `json:"created_at"`
	Details           []CycleCountDetailResponse `json:"details"`
}

type AdjustmentDetailResponse struct {
	ID            uuid.UUID `json:"id"`
	ProductID     uuid.UUID `json:"product_id"`
	BinLocationID uuid.UUID `json:"bin_location_id"`
	BatchNo       string    `json:"batch_no"`
	SerialNo      string    `json:"serial_no"`
	QtyBefore     float64   `json:"qty_before"`
	QtyAfter      float64   `json:"qty_after"`
	QtyAdjustment float64   `json:"qty_adjustment"`
	Remarks       string    `json:"remarks"`
}

type AdjustmentResponse struct {
	ID               uuid.UUID                  `json:"id"`
	AdjustmentNo     string                     `json:"adjustment_no"`
	AdjustmentType   int16                      `json:"adjustment_type"`
	AdjustmentReason string                     `json:"adjustment_reason"`
	AdjustmentStatus int16                      `json:"adjustment_status"`
	CreatedBy        *uuid.UUID                 `json:"created_by,omitempty"`
	SubmittedBy      *uuid.UUID                 `json:"submitted_by,omitempty"`
	SubmittedAt      *time.Time                 `json:"submitted_at,omitempty"`
	ApprovedBy       *uuid.UUID                 `json:"approved_by,omitempty"`
	ApprovedAt       *time.Time                 `json:"approved_at,omitempty"`
	PostedBy         *uuid.UUID                 `json:"posted_by,omitempty"`
	PostedAt         *time.Time                 `json:"posted_at,omitempty"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
	Details          []AdjustmentDetailResponse `json:"details"`
}

type InventoryHoldResponse struct {
	ID            uuid.UUID  `json:"id"`
	ProductID     uuid.UUID  `json:"product_id"`
	BinLocationID uuid.UUID  `json:"bin_location_id"`
	BatchNo       string     `json:"batch_no"`
	SerialNo      string     `json:"serial_no"`
	HoldType      string     `json:"hold_type"`
	HoldReason    string     `json:"hold_reason"`
	HoldStatus    int16      `json:"hold_status"`
	SourceStatus  int16      `json:"source_status"`
	TargetStatus  int16      `json:"target_status"`
	Qty           float64    `json:"qty"`
	CreatedBy     *uuid.UUID `json:"created_by,omitempty"`
	ReleasedBy    *uuid.UUID `json:"released_by,omitempty"`
	ReleasedAt    *time.Time `json:"released_at,omitempty"`
	ReleaseReason string     `json:"release_reason,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// GetBalance handles GET /api/v1/inventory/balance/:product_id
// @Summary      Get Stock Balance
// @Description  Get aggregated stock balance for a product in the current warehouse.
// @Tags         Inventory
// @Accept       json
// @Produce      json
// @Param        product_id  path      string  true  "Product ID (UUID)"
// @Success      200         {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/inventory/balance/{product_id} [get]
func (h *Handler) GetBalance(c *gin.Context) {
	productID := c.Param("product_id")
	if productID == "" {
		response.ValidationError(c, map[string]string{"product_id": "product_id path parameter is required"})
		return
	}

	prodUUID, err := uuid.Parse(productID)
	if err != nil {
		response.ValidationError(c, map[string]string{"product_id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.getBalanceUC.Execute(ctx, usecase.GetBalanceInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ProductID:   prodUUID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	dto := StockSummaryResponse{
		TenantID:     out.Summary.TenantID,
		WarehouseID:  out.Summary.WarehouseID,
		ProductID:    out.Summary.ProductID,
		QtyOnHand:    out.Summary.QtyOnHand,
		QtyAllocated: out.Summary.QtyAllocated,
		QtyAvailable: out.Summary.QtyAvailable,
		UpdatedAt:    out.Summary.UpdatedAt,
	}

	response.OK(c, "stock balance retrieved", dto)
}

func (h *Handler) ListProductBinBalances(c *gin.Context) {
	productID := c.Param("product_id")
	if productID == "" {
		response.ValidationError(c, map[string]string{"product_id": "product_id path parameter is required"})
		return
	}

	prodUUID, err := uuid.Parse(productID)
	if err != nil {
		response.ValidationError(c, map[string]string{"product_id": "invalid uuid"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.getBalanceUC.ListProductBinBalances(ctx, usecase.ListProductBinBalancesInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ProductID:   prodUUID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]StockBinBalanceResponse, 0, len(out.Rows))
	for _, row := range out.Rows {
		dtos = append(dtos, StockBinBalanceResponse{
			TenantID:            row.TenantID,
			WarehouseID:         row.WarehouseID,
			ProductID:           row.ProductID,
			BinLocationID:       row.BinLocationID,
			BinCode:             row.BinCode,
			ZoneCode:            row.ZoneCode,
			Aisle:               row.Aisle,
			Rack:                row.Rack,
			LevelNo:             row.LevelNo,
			PositionNo:          row.PositionNo,
			InventoryStatus:     row.InventoryStatus,
			InventoryStatusName: row.InventoryStatusName,
			BatchNo:             row.BatchNo,
			SerialNo:            row.SerialNo,
			QtyOnHand:           row.QtyOnHand,
			QtyAllocated:        row.QtyAllocated,
			QtyAvailable:        row.QtyAvailable,
		})
	}

	response.OK(c, "stock bin balances retrieved", dtos)
}

// ReserveStockRequest is the POST /inventory/reserve request body.
type ReserveStockRequest struct {
	ProductID     string  `json:"product_id"     validate:"required,uuid"`
	Quantity      float64 `json:"quantity"       validate:"required,positive_qty"`
	Strategy      int16   `json:"strategy"       validate:"required"`
	ReferenceType int16   `json:"reference_type" validate:"required"`
	ReferenceID   string  `json:"reference_id"   validate:"required,uuid"`
}

// ReserveStock handles POST /api/v1/inventory/reserve
// @Summary      Reserve Stock
// @Description  Reserves physical stock for a specific reference document.
// @Tags         Inventory
// @Accept       json
// @Produce      json
// @Param        body  body      ReserveStockRequest  true  "Reservation payload"
// @Success      200   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/inventory/reserve [post]
func (h *Handler) ReserveStock(c *gin.Context) {
	var req ReserveStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	prodUUID, _ := uuid.Parse(req.ProductID)
	refUUID, _ := uuid.Parse(req.ReferenceID)

	out, err := h.reserveStockUC.Execute(ctx, usecase.ReserveStockInput{
		TenantID:      tenantID,
		WarehouseID:   warehouseID,
		ProductID:     prodUUID,
		Quantity:      req.Quantity,
		Strategy:      inv_domain.InventoryStrategy(req.Strategy),
		ReferenceType: inv_domain.ReferenceType(req.ReferenceType),
		ReferenceID:   refUUID,
		UserID:        &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "stock reserved", gin.H{
		"reservation_ids": out.ReservationIDs,
		"total_reserved":  out.TotalReserved,
	})
}

type CompensateRequest struct {
	ReferenceType int16  `json:"reference_type" validate:"required"`
	ReferenceID   string `json:"reference_id"   validate:"required,uuid"`
	Reason        string `json:"reason"         validate:"required"`
}

func (h *Handler) CompensateMovement(c *gin.Context) {
	var req CompensateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	refUUID, _ := uuid.Parse(req.ReferenceID)

	err := h.compensateUC.Execute(ctx, usecase.CompensatingMovementInput{
		TenantID:      tenantID,
		WarehouseID:   warehouseID,
		ReferenceType: inv_domain.ReferenceType(req.ReferenceType),
		ReferenceID:   refUUID,
		Reason:        req.Reason,
		UserID:        &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inventory movement compensated", nil)
}

// ListMovements handles GET /api/v1/inventory/movements
// @Summary      List Inventory Movements
// @Description  Returns paginated immutable inventory movement ledger rows with server-side filtering and sorting.
// @Tags         Inventory
// @Accept       json
// @Produce      json
// @Param        product_id      query     string  false  "Product ID (UUID)"
// @Param        movement_type   query     int     false  "Movement type"
// @Param        reference_type  query     int     false  "Reference type"
// @Param        from_date       query     string  false  "RFC3339 timestamp"
// @Param        to_date         query     string  false  "RFC3339 timestamp"
// @Param        search          query     string  false  "Search movement no/reference/product/batch/serial"
// @Param        page            query     int     false  "Page number (1-based)"
// @Param        limit           query     int     false  "Page size"
// @Param        sort_by         query     string  false  "Sort field"
// @Param        sort_order      query     string  false  "asc|desc"
// @Success      200             {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/inventory/movements [get]
func (h *Handler) ListMovements(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	limit := 100
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	page := 1
	if raw := c.Query("page"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			page = parsed
		}
	}
	offset := (page - 1) * limit
	if raw := c.Query("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			offset = parsed
			if limit > 0 {
				page = offset/limit + 1
			}
		}
	}

	var (
		productIDPtr     *uuid.UUID
		movementTypePtr  *inv_domain.MovementType
		referenceTypePtr *inv_domain.ReferenceType
		fromDatePtr      *time.Time
		toDatePtr        *time.Time
	)

	if raw := c.Query("product_id"); raw != "" {
		productID, err := uuid.Parse(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"product_id": "invalid uuid"})
			return
		}
		productIDPtr = &productID
	}

	if raw := c.Query("movement_type"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"movement_type": "must be an integer"})
			return
		}
		mt := inv_domain.MovementType(parsed)
		movementTypePtr = &mt
	}

	if raw := c.Query("reference_type"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"reference_type": "must be an integer"})
			return
		}
		rt := inv_domain.ReferenceType(parsed)
		referenceTypePtr = &rt
	}

	if raw := c.Query("from_date"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"from_date": "must be RFC3339"})
			return
		}
		fromDatePtr = &parsed
	}

	if raw := c.Query("to_date"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"to_date": "must be RFC3339"})
			return
		}
		toDatePtr = &parsed
	}

	out, err := h.listMovementsUC.Execute(ctx, usecase.ListMovementsInput{
		TenantID:      tenantID,
		WarehouseID:   warehouseID,
		ProductID:     productIDPtr,
		MovementType:  movementTypePtr,
		ReferenceType: referenceTypePtr,
		FromDate:      fromDatePtr,
		ToDate:        toDatePtr,
		Search:        c.Query("search"),
		SortBy:        c.DefaultQuery("sort_by", "movement_date"),
		SortOrder:     c.DefaultQuery("sort_order", "desc"),
		Limit:         limit,
		Offset:        offset,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]MovementResponse, 0, len(out.Movements))
	for _, m := range out.Movements {
		dtos = append(dtos, MovementResponse{
			ID:              m.ID,
			TenantID:        m.TenantID,
			WarehouseID:     m.WarehouseID,
			MovementNo:      m.MovementNo,
			MovementType:    int16(m.MovementType),
			ReferenceType:   int16(m.ReferenceType),
			ReferenceID:     m.ReferenceID,
			ProductID:       m.ProductID,
			SourceBinID:     m.SourceBinID,
			TargetBinID:     m.TargetBinID,
			InventoryStatus: int16(m.InventoryStatus),
			BatchNo:         m.BatchNo,
			SerialNo:        m.SerialNo,
			Qty:             m.Qty,
			UOM:             m.UOM,
			MovementDate:    m.MovementDate,
			CreatedBy:       m.CreatedBy,
			CreatedAt:       m.CreatedAt,
		})
	}

	meta := pagination.NewMeta(pagination.Request{Page: page, Limit: limit}, out.Total)
	response.Paginated(c, "inventory movements retrieved", dtos, meta)
}

type CreateCycleCountRequest struct {
	ScheduledDate     *time.Time                    `json:"scheduled_date,omitempty"`
	ABCClass          string                        `json:"abc_class,omitempty"`
	BlindCount        *bool                         `json:"blind_count,omitempty"`
	VarianceTolerance float64                       `json:"variance_tolerance,omitempty"`
	Lines             []CreateCycleCountLineRequest `json:"lines" validate:"required"`
}

type CreateCycleCountLineRequest struct {
	ProductID     string `json:"product_id" validate:"required,uuid"`
	BinLocationID string `json:"bin_location_id" validate:"required,uuid"`
	BatchNo       string `json:"batch_no,omitempty"`
	SerialNo      string `json:"serial_no,omitempty"`
}

func (h *Handler) CreateCycleCount(c *gin.Context) {
	var req CreateCycleCountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if len(req.Lines) == 0 {
		response.ValidationError(c, map[string]string{"lines": "at least one line is required"})
		return
	}
	lines := make([]usecase.CycleCountLineInput, 0, len(req.Lines))
	for _, line := range req.Lines {
		if errs := validator.ValidateStruct(line); errs != nil {
			response.ValidationError(c, errs)
			return
		}
		productID, _ := uuid.Parse(line.ProductID)
		binID, _ := uuid.Parse(line.BinLocationID)
		lines = append(lines, usecase.CycleCountLineInput{ProductID: productID, BinLocationID: binID, BatchNo: line.BatchNo, SerialNo: line.SerialNo})
	}
	ctx := shared.ContextFromGin(c)
	blind := true
	if req.BlindCount != nil {
		blind = *req.BlindCount
	}
	count, err := h.cycleCountService.Create(ctx, usecase.CreateCycleCountInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), UserID: uuid.UUID(shared.UserIDFrom(ctx)),
		ScheduledDate: req.ScheduledDate, ABCClass: req.ABCClass, BlindCount: blind, VarianceTolerance: req.VarianceTolerance, Lines: lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "cycle count planned", toCycleCountResponse(count))
}

func (h *Handler) ListCycleCounts(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	rows, err := h.cycleCountService.List(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]CycleCountResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toCycleCountResponse(&rows[i]))
	}
	response.OK(c, "cycle counts retrieved", out)
}

func (h *Handler) GetCycleCount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	count, err := h.cycleCountService.Get(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "cycle count retrieved", toCycleCountResponse(count))
}

func (h *Handler) ReleaseCycleCount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	count, err := h.cycleCountService.Release(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), uuid.UUID(shared.UserIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "cycle count released", toCycleCountResponse(count))
}

type SubmitCycleCountRequest struct {
	Lines []SubmitCycleCountLineRequest `json:"lines" validate:"required"`
}

type SubmitCycleCountLineRequest struct {
	DetailID       string  `json:"detail_id" validate:"required,uuid"`
	CountedQty     float64 `json:"counted_qty"`
	VarianceReason string  `json:"variance_reason,omitempty"`
}

func (h *Handler) CountCycleCount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req SubmitCycleCountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	lines := make([]usecase.CountLineInput, 0, len(req.Lines))
	for _, line := range req.Lines {
		detailID, err := uuid.Parse(line.DetailID)
		if err != nil {
			response.ValidationError(c, map[string]string{"detail_id": "invalid uuid"})
			return
		}
		lines = append(lines, usecase.CountLineInput{DetailID: detailID, CountedQty: line.CountedQty, VarianceReason: line.VarianceReason})
	}
	ctx := shared.ContextFromGin(c)
	count, err := h.cycleCountService.Count(ctx, usecase.SubmitCycleCountInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), UserID: uuid.UUID(shared.UserIDFrom(ctx)), ID: id, Lines: lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "cycle count submitted", toCycleCountResponse(count))
}

func (h *Handler) ApproveCycleCount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	count, err := h.cycleCountService.Approve(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), uuid.UUID(shared.UserIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "cycle count approved and posted", toCycleCountResponse(count))
}

func toCycleCountResponse(count *inv_domain.CycleCount) CycleCountResponse {
	hideExpected := count.BlindCount && count.CountStatus < inv_domain.CycleCountStatusApproved
	out := CycleCountResponse{
		ID: count.ID, CycleCountNo: count.CycleCountNo, CountStatus: int16(count.CountStatus), CountType: count.CountType, ABCClass: count.ABCClass,
		FrequencyDays: count.FrequencyDays, NextCountDue: count.NextCountDue, BlindCount: count.BlindCount, VarianceTolerance: count.VarianceTolerance, ScheduledDate: count.ScheduledDate, CountedBy: count.CountedBy,
		ApprovedBy: count.ApprovedBy, ReleasedAt: count.ReleasedAt, ApprovedAt: count.ApprovedAt, PostedAt: count.PostedAt, CreatedAt: count.CreatedAt,
		Details: make([]CycleCountDetailResponse, 0, len(count.Details)),
	}
	for _, line := range count.Details {
		row := CycleCountDetailResponse{
			ID: line.ID, ProductID: line.ProductID, BinLocationID: line.BinLocationID, BatchNo: line.BatchNo, SerialNo: line.SerialNo,
			InventoryStatus: int16(line.InventoryStatus), CountSequence: line.CountSequence, VarianceReason: line.VarianceReason, CountedAt: line.CountedAt,
		}
		if line.CountedAt != nil {
			counted := line.CountedQty
			row.CountedQty = &counted
		}
		if !hideExpected {
			expected, variance := line.ExpectedQty, line.VarianceQty
			row.ExpectedQty, row.VarianceQty = &expected, &variance
			row.FirstCountQty = line.FirstCountQty
		}
		out.Details = append(out.Details, row)
	}
	return out
}

type CreateAdjustmentRequest struct {
	AdjustmentReason    string                        `json:"adjustment_reason" validate:"required"`
	ProductionReference string                        `json:"production_reference,omitempty"`
	Lines               []CreateAdjustmentLineRequest `json:"lines" validate:"required"`
}

type CreateAdjustmentLineRequest struct {
	ProductID           string  `json:"product_id" validate:"required,uuid"`
	BinLocationID       string  `json:"bin_location_id" validate:"required,uuid"`
	BatchNo             string  `json:"batch_no,omitempty"`
	SerialNo            string  `json:"serial_no,omitempty"`
	QtyAdjustment       float64 `json:"qty_adjustment"`
	Remarks             string  `json:"remarks,omitempty"`
	ProductionReference string  `json:"production_reference,omitempty"`
}

func (h *Handler) CreateAdjustment(c *gin.Context) {
	var req CreateAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	if len(req.Lines) == 0 {
		response.ValidationError(c, map[string]string{"lines": "at least one line is required"})
		return
	}
	lines := make([]usecase.AdjustmentLineInput, 0, len(req.Lines))
	for _, line := range req.Lines {
		if errs := validator.ValidateStruct(line); errs != nil {
			response.ValidationError(c, errs)
			return
		}
		productID, _ := uuid.Parse(line.ProductID)
		binID, _ := uuid.Parse(line.BinLocationID)
		lines = append(lines, usecase.AdjustmentLineInput{
			ProductID: productID, BinLocationID: binID, BatchNo: line.BatchNo, SerialNo: line.SerialNo,
			QtyAdjustment: line.QtyAdjustment, Remarks: line.Remarks, ProductionReference: line.ProductionReference,
		})
	}

	ctx := shared.ContextFromGin(c)
	adj, err := h.adjustmentService.Create(ctx, usecase.CreateAdjustmentInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		UserID: uuid.UUID(shared.UserIDFrom(ctx)), AdjustmentReason: req.AdjustmentReason, ProductionReference: req.ProductionReference, Lines: lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "stock adjustment drafted", toAdjustmentResponse(adj))
}

func (h *Handler) ListAdjustments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	rows, err := h.adjustmentService.List(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]AdjustmentResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toAdjustmentResponse(&rows[i]))
	}
	response.OK(c, "stock adjustments retrieved", out)
}

func (h *Handler) GetAdjustment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	adj, err := h.adjustmentService.Get(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "stock adjustment retrieved", toAdjustmentResponse(adj))
}

func (h *Handler) SubmitAdjustment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	adj, err := h.adjustmentService.Submit(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), uuid.UUID(shared.UserIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "stock adjustment submitted", toAdjustmentResponse(adj))
}

func (h *Handler) ApproveAdjustment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	adj, err := h.adjustmentService.Approve(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), uuid.UUID(shared.UserIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "stock adjustment approved and posted", toAdjustmentResponse(adj))
}

func toAdjustmentResponse(adj *inv_domain.InventoryAdjustment) AdjustmentResponse {
	out := AdjustmentResponse{
		ID: adj.ID, AdjustmentNo: adj.AdjustmentNo, AdjustmentType: int16(adj.AdjustmentType), AdjustmentReason: adj.AdjustmentReason,
		AdjustmentStatus: int16(adj.AdjustmentStatus), CreatedBy: adj.CreatedBy, SubmittedBy: adj.SubmittedBy, SubmittedAt: adj.SubmittedAt,
		ApprovedBy: adj.ApprovedBy, ApprovedAt: adj.ApprovedAt, PostedBy: adj.PostedBy, PostedAt: adj.PostedAt,
		CreatedAt: adj.CreatedAt, UpdatedAt: adj.UpdatedAt, Details: make([]AdjustmentDetailResponse, 0, len(adj.Details)),
	}
	for _, line := range adj.Details {
		out.Details = append(out.Details, AdjustmentDetailResponse{
			ID: line.ID, ProductID: line.ProductID, BinLocationID: line.BinLocationID, BatchNo: line.BatchNo, SerialNo: line.SerialNo,
			QtyBefore: line.QtyBefore, QtyAfter: line.QtyAfter, QtyAdjustment: line.QtyAdjustment, Remarks: line.Remarks,
		})
	}
	return out
}

type CreateHoldRequest struct {
	ProductID     string  `json:"product_id" validate:"required,uuid"`
	BinLocationID string  `json:"bin_location_id" validate:"required,uuid"`
	BatchNo       string  `json:"batch_no,omitempty"`
	SerialNo      string  `json:"serial_no,omitempty"`
	Qty           float64 `json:"qty" validate:"required,positive_qty"`
	HoldType      string  `json:"hold_type" validate:"required"`
	HoldReason    string  `json:"hold_reason" validate:"required"`
	TargetStatus  int16   `json:"target_status,omitempty"`
}

type ReleaseHoldRequest struct {
	Reason string `json:"reason,omitempty"`
}

func (h *Handler) CreateHold(c *gin.Context) {
	var req CreateHoldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	productID, _ := uuid.Parse(req.ProductID)
	binID, _ := uuid.Parse(req.BinLocationID)
	ctx := shared.ContextFromGin(c)
	hold, err := h.holdService.Create(ctx, usecase.CreateHoldInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), UserID: uuid.UUID(shared.UserIDFrom(ctx)),
		ProductID: productID, BinLocationID: binID, BatchNo: req.BatchNo, SerialNo: req.SerialNo, Qty: req.Qty,
		HoldType: req.HoldType, HoldReason: req.HoldReason, TargetStatus: inv_domain.InventoryStatus(req.TargetStatus),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "inventory hold placed", toInventoryHoldResponse(hold))
}

func (h *Handler) ListHolds(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	rows, err := h.holdService.List(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]InventoryHoldResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toInventoryHoldResponse(&rows[i]))
	}
	response.OK(c, "inventory holds retrieved", out)
}

func (h *Handler) GetHold(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	hold, err := h.holdService.Get(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inventory hold retrieved", toInventoryHoldResponse(hold))
}

func (h *Handler) ReleaseHold(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req ReleaseHoldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	hold, err := h.holdService.Release(ctx, usecase.ReleaseHoldInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), UserID: uuid.UUID(shared.UserIDFrom(ctx)),
		ID: id, ReleaseReason: req.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inventory hold released", toInventoryHoldResponse(hold))
}

func toInventoryHoldResponse(hold *inv_domain.InventoryHold) InventoryHoldResponse {
	return InventoryHoldResponse{
		ID: hold.ID, ProductID: hold.ProductID, BinLocationID: hold.BinLocationID, BatchNo: hold.BatchNo, SerialNo: hold.SerialNo,
		HoldType: hold.HoldType, HoldReason: hold.HoldReason, HoldStatus: int16(hold.HoldStatus), SourceStatus: int16(hold.SourceStatus),
		TargetStatus: int16(hold.TargetStatus), Qty: hold.Qty, CreatedBy: hold.CreatedBy, ReleasedBy: hold.ReleasedBy,
		ReleasedAt: hold.ReleasedAt, ReleaseReason: hold.ReleaseReason, CreatedAt: hold.CreatedAt, UpdatedAt: hold.UpdatedAt,
	}
}

// ListBinLocations handles GET /api/v1/inventory/bin-locations.
func (h *Handler) ListBinLocations(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	search := strings.TrimSpace(c.Query("search"))
	binType := strings.TrimSpace(c.Query("bin_type"))
	activeOnly := strings.TrimSpace(c.Query("active_only"))
	likeSearch := "%" + search + "%"

	var rows []WarehouseBinLocationResponse
	query := h.db.WithContext(ctx).
		Table("shared.shared_bin_locations").
		Select(`
			id,
			tenant_id,
			warehouse_id,
			bin_code,
			COALESCE(aisle, '') AS aisle,
			COALESCE(rack, '') AS rack,
			COALESCE(level_no, '') AS level_no,
			COALESCE(position_no, '') AS position_no,
			bin_type,
			COALESCE(capacity_volume, 0) AS capacity_volume,
			COALESCE(capacity_weight, 0) AS capacity_weight,
			is_pickable,
			is_active,
			pick_sequence,
			putaway_priority,
			replenishment_priority`).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if activeOnly == "" || activeOnly == "true" || activeOnly == "1" {
		query = query.Where("is_active = TRUE")
	}
	if search != "" {
		query = query.Where(
			"bin_code ILIKE ? OR aisle ILIKE ? OR rack ILIKE ? OR level_no ILIKE ? OR position_no ILIKE ?",
			likeSearch, likeSearch, likeSearch, likeSearch, likeSearch,
		)
	}
	if binType != "" {
		query = query.Where("bin_type = ?", binType)
	}
	if err := query.Order("bin_code ASC").Limit(500).Scan(&rows).Error; err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "warehouse bin locations retrieved", rows)
}

func (h *Handler) CreateBinLocation(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	req, ok := bindBinLocationRequest(c)
	if !ok {
		return
	}

	id := uuid.New()
	if err := h.db.WithContext(ctx).Table("shared.shared_bin_locations").Create(map[string]any{
		"id":                     id,
		"tenant_id":              tenantID,
		"warehouse_id":           warehouseID,
		"bin_code":               req.BinCode,
		"aisle":                  req.Aisle,
		"rack":                   req.Rack,
		"level_no":               req.LevelNo,
		"position_no":            req.PositionNo,
		"bin_type":               req.BinType,
		"capacity_volume":        req.CapacityVolume,
		"capacity_weight":        req.CapacityWeight,
		"is_pickable":            *req.IsPickable,
		"is_active":              *req.IsActive,
		"pick_sequence":          req.PickSequence,
		"putaway_priority":       req.PutawayPriority,
		"replenishment_priority": req.ReplenishmentPriority,
		"created_at":             time.Now(),
	}).Error; err != nil {
		response.Error(c, err)
		return
	}

	created, err := h.findBinLocation(ctx, tenantID, warehouseID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "warehouse bin location created", created)
}

func (h *Handler) UpdateBinLocation(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid bin location ID"))
		return
	}
	req, ok := bindBinLocationRequest(c)
	if !ok {
		return
	}
	if !*req.IsActive {
		var qty float64
		if err := h.db.WithContext(ctx).
			Table("inventory.inv_inventory_balance").
			Select("COALESCE(SUM(qty_on_hand), 0)").
			Where("tenant_id = ? AND warehouse_id = ? AND bin_location_id = ?", tenantID, warehouseID, id).
			Scan(&qty).Error; err != nil {
			response.Error(c, err)
			return
		}
		if qty != 0 {
			response.Error(c, apperr.ErrConflict("cannot deactivate bin location while stock exists"))
			return
		}
	}

	result := h.db.WithContext(ctx).Table("shared.shared_bin_locations").
		Where("id = ? AND tenant_id = ? AND warehouse_id = ?", id, tenantID, warehouseID).
		Updates(map[string]any{
			"bin_code":               req.BinCode,
			"aisle":                  req.Aisle,
			"rack":                   req.Rack,
			"level_no":               req.LevelNo,
			"position_no":            req.PositionNo,
			"bin_type":               req.BinType,
			"capacity_volume":        req.CapacityVolume,
			"capacity_weight":        req.CapacityWeight,
			"is_pickable":            *req.IsPickable,
			"is_active":              *req.IsActive,
			"pick_sequence":          req.PickSequence,
			"putaway_priority":       req.PutawayPriority,
			"replenishment_priority": req.ReplenishmentPriority,
		})
	if result.Error != nil {
		response.Error(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		response.Error(c, apperr.ErrBadRequest("bin location not found for selected warehouse"))
		return
	}

	updated, err := h.findBinLocation(ctx, tenantID, warehouseID, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouse bin location updated", updated)
}

func bindBinLocationRequest(c *gin.Context) (BinLocationRequest, bool) {
	var req BinLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string]string{"body": "invalid request body"})
		return req, false
	}
	req.BinCode = strings.TrimSpace(req.BinCode)
	req.Aisle = strings.TrimSpace(req.Aisle)
	req.Rack = strings.TrimSpace(req.Rack)
	req.LevelNo = strings.TrimSpace(req.LevelNo)
	req.PositionNo = strings.TrimSpace(req.PositionNo)
	if req.BinType == 0 {
		req.BinType = 1
	}
	if req.BinType < 1 || req.BinType > 9 {
		response.ValidationError(c, map[string]string{"bin_type": "must be between 1 and 9"})
		return req, false
	}
	if req.CapacityVolume < 0 || req.CapacityWeight < 0 {
		response.ValidationError(c, map[string]string{"capacity": "capacity volume and weight cannot be negative"})
		return req, false
	}
	if isNegativeInt(req.PickSequence) || isNegativeInt(req.PutawayPriority) || isNegativeInt(req.ReplenishmentPriority) {
		response.ValidationError(c, map[string]string{"priority": "sequence and priority values cannot be negative"})
		return req, false
	}
	defaultTrue := true
	if req.IsPickable == nil {
		req.IsPickable = &defaultTrue
	}
	if req.IsActive == nil {
		req.IsActive = &defaultTrue
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return req, false
	}
	return req, true
}

func isNegativeInt(value *int) bool {
	return value != nil && *value < 0
}

func (h *Handler) findBinLocation(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*WarehouseBinLocationResponse, error) {
	var row WarehouseBinLocationResponse
	err := h.db.WithContext(ctx).
		Table("shared.shared_bin_locations").
		Select(`
			id,
			tenant_id,
			warehouse_id,
			bin_code,
			COALESCE(aisle, '') AS aisle,
			COALESCE(rack, '') AS rack,
			COALESCE(level_no, '') AS level_no,
			COALESCE(position_no, '') AS position_no,
			bin_type,
			COALESCE(capacity_volume, 0) AS capacity_volume,
			COALESCE(capacity_weight, 0) AS capacity_weight,
			is_pickable,
			is_active,
			pick_sequence,
			putaway_priority,
			replenishment_priority`).
		Where("id = ? AND tenant_id = ? AND warehouse_id = ?", id, tenantID, warehouseID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == uuid.Nil {
		return nil, apperr.ErrBadRequest("bin location not found for selected warehouse")
	}
	return &row, nil
}

// RegisterRoutes attaches Inventory routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	inv := rg.Group("/inventory")
	inv.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		inv.GET("/bin-locations",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListBinLocations,
		)
		inv.POST("/bin-locations",
			middleware.RequirePermission(rbac.PermissionIAMWarehouseManage),
			h.CreateBinLocation,
		)
		inv.PUT("/bin-locations/:id",
			middleware.RequirePermission(rbac.PermissionIAMWarehouseManage),
			h.UpdateBinLocation,
		)
		inv.GET("/balance/:product_id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetBalance,
		)
		inv.GET("/balance/:product_id/locations",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListProductBinBalances,
		)
		inv.POST("/reserve",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			middleware.RequireIdempotencyKey(),
			h.ReserveStock,
		)
		inv.POST("/compensate",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			middleware.RequireIdempotencyKey(),
			h.CompensateMovement,
		)
		inv.GET("/movements",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListMovements,
		)
		inv.GET("/cycle-counts",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListCycleCounts,
		)
		inv.GET("/cycle-counts/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetCycleCount,
		)
		inv.POST("/cycle-counts",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionCreate)),
			h.CreateCycleCount,
		)
		inv.POST("/cycle-counts/:id/release",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)),
			h.ReleaseCycleCount,
		)
		inv.POST("/cycle-counts/:id/count",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)),
			middleware.RequireIdempotencyKey(),
			h.CountCycleCount,
		)
		inv.POST("/cycle-counts/:id/approve",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionApprove)),
			middleware.RequireIdempotencyKey(),
			h.ApproveCycleCount,
		)
		inv.GET("/adjustments",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListAdjustments,
		)
		inv.GET("/adjustments/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetAdjustment,
		)
		inv.POST("/adjustments",
			middleware.RequirePermission(rbac.PermissionInventoryAdjustCreate),
			h.CreateAdjustment,
		)
		inv.POST("/adjustments/:id/submit",
			middleware.RequirePermission(rbac.PermissionInventoryAdjustCreate),
			h.SubmitAdjustment,
		)
		inv.POST("/adjustments/:id/approve",
			middleware.RequirePermission(rbac.PermissionInventoryAdjustApprove),
			middleware.RequireIdempotencyKey(),
			h.ApproveAdjustment,
		)
		inv.GET("/holds",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListHolds,
		)
		inv.GET("/holds/:id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetHold,
		)
		inv.POST("/holds",
			middleware.RequirePermission(rbac.PermissionInventoryHoldCreate),
			middleware.RequireIdempotencyKey(),
			h.CreateHold,
		)
		inv.POST("/holds/:id/release",
			middleware.RequirePermission(rbac.PermissionInventoryHoldRelease),
			middleware.RequireIdempotencyKey(),
			h.ReleaseHold,
		)
	}

	// ---- Availability API ----
	avail := rg.Group("/inventory/availability")
	avail.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		avail.GET("",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListAvailability,
		)
		avail.GET("/:product_id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetProductAvailability,
		)
	}
}

// ---- List Availability (GET /api/v1/inventory/availability) ----
// Query: page, limit, offset, search, min_allocatable_qty, max_allocatable_qty, sort_by, sort_order

func (h *Handler) ListAvailability(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	limit := 50
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	page := 1
	if raw := c.Query("page"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			page = parsed
		}
	}
	offset := (page - 1) * limit
	if raw := c.Query("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			offset = parsed
			if limit > 0 {
				page = offset/limit + 1
			}
		}
	}

	var minAlloc *float64
	if raw := c.Query("min_allocatable_qty"); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			minAlloc = &v
		}
	}
	var maxAlloc *float64
	if raw := c.Query("max_allocatable_qty"); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			maxAlloc = &v
		}
	}

	out, err := h.availabilityQueryUC.ListAvailability(ctx, usecase.ListAvailabilityInput{
		TenantID:       tenantID,
		WarehouseID:    warehouseID,
		Search:         c.Query("search"),
		MinAllocatable: minAlloc,
		MaxAllocatable: maxAlloc,
		SortBy:         c.DefaultQuery("sort_by", "allocatable_qty"),
		SortOrder:      c.DefaultQuery("sort_order", "desc"),
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]AvailabilityResponse, 0, len(out.Rows))
	for _, m := range out.Rows {
		dtos = append(dtos, AvailabilityResponse{
			TenantID:          m.TenantID,
			WarehouseID:       m.WarehouseID,
			ProductID:         m.ProductID,
			TotalQtyOnHand:    m.TotalQtyOnHand,
			TotalQtyAllocated: m.TotalQtyAllocated,
			AllocatableQty:    m.AllocatableQty,
			LastCalculatedAt:  m.LastCalculatedAt,
		})
	}

	meta := pagination.NewMeta(pagination.Request{Page: page, Limit: limit}, out.Total)
	response.Paginated(c, "inventory availability retrieved", dtos, meta)
}

// ---- Get Product Availability (GET /api/v1/inventory/availability/:product_id) ----

func (h *Handler) GetProductAvailability(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	model, err := h.availabilityQueryUC.GetProductAvailability(ctx, tenantID, warehouseID, productID)
	if err != nil {
		response.Error(c, err)
		return
	}

	dto := AvailabilityResponse{
		TenantID:          model.TenantID,
		WarehouseID:       model.WarehouseID,
		ProductID:         model.ProductID,
		TotalQtyOnHand:    model.TotalQtyOnHand,
		TotalQtyAllocated: model.TotalQtyAllocated,
		AllocatableQty:    model.AllocatableQty,
		LastCalculatedAt:  model.LastCalculatedAt,
	}

	response.OK(c, "product availability retrieved", dto)
}
