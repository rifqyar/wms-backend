// Package http contains Inventory HTTP handlers and route registration.
package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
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
}

// NewHandler creates a new Inventory Handler.
func NewHandler(
	getUC *usecase.GetBalanceUseCase,
	reserveUC *usecase.ReserveStockUseCase,
	availabilityQueryUC *usecase.AvailabilityQueryUseCase,
	compensateUC *usecase.CompensateMovementUseCase,
) *Handler {
	return &Handler{
		getBalanceUC:        getUC,
		reserveStockUC:      reserveUC,
		availabilityQueryUC: availabilityQueryUC,
		compensateUC:        compensateUC,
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

type AvailabilityResponse struct {
	TenantID          uuid.UUID `json:"tenant_id"`
	WarehouseID       uuid.UUID `json:"warehouse_id"`
	ProductID         uuid.UUID `json:"product_id"`
	TotalQtyOnHand    float64   `json:"total_qty_on_hand"`
	TotalQtyAllocated float64   `json:"total_qty_allocated"`
	AllocatableQty    float64   `json:"allocatable_qty"`
	LastCalculatedAt  time.Time `json:"last_calculated_at"`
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

// RegisterRoutes attaches Inventory routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	inv := rg.Group("/inventory")
	inv.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		inv.GET("/balance/:product_id",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetBalance,
		)
		inv.POST("/reserve",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.ReserveStock,
		)
		inv.POST("/compensate",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)),
			h.CompensateMovement,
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

func (h *Handler) ListAvailability(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	models, err := h.availabilityQueryUC.ListAvailability(ctx, tenantID, warehouseID)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]AvailabilityResponse, 0, len(models))
	for _, m := range models {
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

	response.OK(c, "inventory availability retrieved", dtos)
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
