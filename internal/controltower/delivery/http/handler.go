package http

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/controltower/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	controlTowerUC *usecase.ControlTowerUseCase
}

func NewHandler(controlTowerUC *usecase.ControlTowerUseCase) *Handler {
	return &Handler{controlTowerUC: controlTowerUC}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	group := rg.Group("/control-tower")
	group.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	group.Use(middleware.RequirePermission(rbac.PermissionControlTowerView))
	{
		group.GET("/summary", h.GetSummary)
		group.GET("/warehouse-health", h.GetWarehouseHealth)
		group.GET("/sla-monitor", h.GetSLAMonitor)
		group.GET("/shipments", h.GetShipments)
		group.GET("/inventory", h.GetInventory)
		group.GET("/backorders", h.GetBackorders)
		group.GET("/productivity", h.GetProductivity)
		group.GET("/system-health", h.GetSystemHealth)
		group.GET("/erp-sync-health", h.GetERPSyncHealth)
	}
}

func (h *Handler) GetSummary(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	data, err := h.controlTowerUC.GetSummary(ctx, tenantID, warehouseID)
	respond(c, "control tower summary retrieved", data, err)
}

func (h *Handler) GetWarehouseHealth(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	data, err := h.controlTowerUC.GetWarehouseHealth(ctx, tenantID, warehouseID)
	respond(c, "control tower warehouse health retrieved", data, err)
}

func (h *Handler) GetSLAMonitor(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	data, err := h.controlTowerUC.GetSLAMonitor(ctx, tenantID, warehouseID, limit)
	respond(c, "control tower sla monitor retrieved", data, err)
}

func (h *Handler) GetShipments(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	data, err := h.controlTowerUC.GetShipments(ctx, tenantID, warehouseID)
	respond(c, "control tower shipments retrieved", data, err)
}

func (h *Handler) GetInventory(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	data, err := h.controlTowerUC.GetInventoryHealth(ctx, tenantID, warehouseID)
	respond(c, "control tower inventory retrieved", data, err)
}

func (h *Handler) GetBackorders(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	data, err := h.controlTowerUC.GetBackorders(ctx, tenantID, warehouseID)
	respond(c, "control tower backorders retrieved", data, err)
}

func (h *Handler) GetProductivity(c *gin.Context) {
	ctx, tenantID, warehouseID, ok := scoped(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	data, err := h.controlTowerUC.GetProductivity(ctx, tenantID, warehouseID, limit)
	respond(c, "control tower productivity retrieved", data, err)
}

func (h *Handler) GetSystemHealth(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.controlTowerUC.GetSystemHealth(ctx, uuid.UUID(shared.MustTenantID(ctx)))
	respond(c, "control tower system health retrieved", data, err)
}

func (h *Handler) GetERPSyncHealth(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.controlTowerUC.GetERPSyncHealth(ctx, uuid.UUID(shared.MustTenantID(ctx)))
	respond(c, "control tower ERP sync health retrieved", data, err)
}

func scoped(c *gin.Context) (ctx context.Context, tenantID, warehouseID uuid.UUID, ok bool) {
	requestCtx := shared.ContextFromGin(c)
	warehouse := shared.WarehouseIDFrom(requestCtx)
	if warehouse.IsZero() {
		response.Error(c, apperr.ErrBadRequest("warehouse context required"))
		return requestCtx, uuid.Nil, uuid.Nil, false
	}
	return requestCtx, uuid.UUID(shared.MustTenantID(requestCtx)), uuid.UUID(warehouse), true
}

func respond(c *gin.Context, message string, data any, err error) {
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=15")
	response.OK(c, message, data)
}
