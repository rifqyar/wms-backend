package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/dashboard/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	dashboardUC *usecase.DashboardUseCase
}

func NewHandler(dashboardUC *usecase.DashboardUseCase) *Handler {
	return &Handler{dashboardUC: dashboardUC}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	group := rg.Group("/dashboard")
	group.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	group.Use(middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)))
	{
		group.GET("/summary", h.GetSummary)
		group.GET("/inventory", h.GetInventory)
		group.GET("/fulfillment", h.GetFulfillment)
		group.GET("/shipments", h.GetShipments)
		group.GET("/replenishment", h.GetReplenishment)
		group.GET("/productivity", h.GetProductivity)
		group.GET("/billing", h.GetBilling)
		group.GET("/system-health", h.GetSystemHealth)
		group.GET("/activity-feed", h.GetActivityFeed)
	}
}

func (h *Handler) GetSummary(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	roleScope := c.DefaultQuery("role", "tenant_owner")
	data, err := h.dashboardUC.GetSummary(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), roleScope)
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard summary retrieved", data)
}

func (h *Handler) GetInventory(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.dashboardUC.GetInventory(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard inventory retrieved", data)
}

func (h *Handler) GetFulfillment(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.dashboardUC.GetFulfillment(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard fulfillment retrieved", data)
}

func (h *Handler) GetShipments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.dashboardUC.GetShipments(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard shipments retrieved", data)
}

func (h *Handler) GetReplenishment(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.dashboardUC.GetReplenishment(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard replenishment retrieved", data)
}

func (h *Handler) GetProductivity(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "15"))
	data, err := h.dashboardUC.GetProductivity(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard productivity retrieved", data)
}

func (h *Handler) GetBilling(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.dashboardUC.GetBilling(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard billing retrieved", data)
}

func (h *Handler) GetSystemHealth(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.dashboardUC.GetSystemHealth(ctx, uuid.UUID(shared.MustTenantID(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard system health retrieved", data)
}

func (h *Handler) GetActivityFeed(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	data, err := h.dashboardUC.GetActivityFeed(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.WarehouseIDFrom(ctx)), limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	setDashboardCache(c)
	response.OK(c, "dashboard activity feed retrieved", data)
}

func setDashboardCache(c *gin.Context) {
	c.Header("Cache-Control", "private, max-age=15")
}
