// Package http contains Inventory HTTP handlers and route registration.
package http

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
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
}

// NewHandler creates a new Inventory Handler.
func NewHandler(
	getUC *usecase.GetBalanceUseCase,
	reserveUC *usecase.ReserveStockUseCase,
	availabilityQueryUC *usecase.AvailabilityQueryUseCase,
	compensateUC *usecase.CompensateMovementUseCase,
	listMovementsUC *usecase.ListMovementsUseCase,
) *Handler {
	return &Handler{
		getBalanceUC:        getUC,
		reserveStockUC:      reserveUC,
		availabilityQueryUC: availabilityQueryUC,
		compensateUC:        compensateUC,
		listMovementsUC:     listMovementsUC,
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

// RegisterRoutes attaches Inventory routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	inv := rg.Group("/inventory")
	inv.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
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
			h.ReserveStock,
		)
		inv.POST("/compensate",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.CompensateMovement,
		)
		inv.GET("/movements",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.ListMovements,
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
