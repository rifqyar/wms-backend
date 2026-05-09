//go:build ignore
// Package http contains inventory HTTP handlers.
package http

import (
	"github.com/gin-gonic/gin"
	"github.com/rifqyar/wms-backend/internal/inventory/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all inventory HTTP handlers.
type Handler struct {
	getBalanceUC   *usecase.GetBalanceUseCase
	reserveStockUC *usecase.ReserveStockUseCase
}

// NewHandler creates a new inventory Handler.
func NewHandler(
	getBalanceUC *usecase.GetBalanceUseCase,
	reserveStockUC *usecase.ReserveStockUseCase,
) *Handler {
	return &Handler{getBalanceUC: getBalanceUC, reserveStockUC: reserveStockUC}
}

// GetBalanceRequest holds query params for the balance endpoint.
type GetBalanceRequest struct {
	WarehouseID string `form:"warehouse_id" validate:"required,uuid"`
	SKU         string `form:"sku"          validate:"required"`
}

// GetBalance handles GET /api/v1/inventory/balance
func (h *Handler) GetBalance(c *gin.Context) {
	var req GetBalanceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	out, err := h.getBalanceUC.Execute(ctx, usecase.GetBalanceInput{
		WarehouseID: req.WarehouseID,
		SKU:         req.SKU,
		Page:        page,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inventory balance retrieved", out.Balance)
}

// ReserveStockRequest is the POST /inventory/reserve request body.
type ReserveStockRequest struct {
	WarehouseID   string  `json:"warehouse_id"   validate:"required,uuid"`
	SKU           string  `json:"sku"            validate:"required"`
	Quantity      float64 `json:"quantity"       validate:"required,positive_qty"`
	Strategy      string  `json:"strategy"       validate:"omitempty,oneof=FEFO FIFO LIFO"`
	ReferenceType string  `json:"reference_type" validate:"required"`
	ReferenceID   string  `json:"reference_id"   validate:"required,uuid"`
}

// ReserveStock handles POST /api/v1/inventory/reserve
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

	if req.Strategy == "" {
		req.Strategy = "FEFO"
	}

	ctx := shared.ContextFromGin(c)
	out, err := h.reserveStockUC.Execute(ctx, usecase.ReserveStockInput{
		WarehouseID:   req.WarehouseID,
		SKU:           req.SKU,
		Quantity:      req.Quantity,
		Strategy:      req.Strategy,
		ReferenceType: req.ReferenceType,
		ReferenceID:   req.ReferenceID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "stock reserved successfully", out)
}

// RegisterRoutes attaches inventory routes to the given router group.
// All routes require authentication and inventory:read or inventory:create permission.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	inv := rg.Group("/inventory")
	inv.Use(jwtMw)
	inv.Use(middleware.TenantScope())
	{
		inv.GET("/balance",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)),
			h.GetBalance,
		)
		inv.POST("/reserve",
			middleware.RequirePermission(rbac.Of(rbac.ModuleInventory, rbac.ActionCreate)),
			h.ReserveStock,
		)
	}
}

