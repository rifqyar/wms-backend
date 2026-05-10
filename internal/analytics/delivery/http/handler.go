package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/analytics/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	analyticsUC *usecase.AnalyticsUseCase
}

func NewHandler(analyticsUC *usecase.AnalyticsUseCase) *Handler {
	return &Handler{analyticsUC: analyticsUC}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	analyticsGroup := rg.Group("/analytics")
	analyticsGroup.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		analyticsGroup.GET("/worker-productivity",
			middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)),
			h.GetWorkerProductivity,
		)
		analyticsGroup.GET("/bin-heatmap",
			middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)),
			h.GetBinHeatmap,
		)
		analyticsGroup.GET("/abc-analysis",
			middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)),
			h.GetProductABCAnalysis,
		)
		analyticsGroup.GET("/inventory-aging",
			middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)),
			h.GetInventoryAging,
		)
		analyticsGroup.GET("/supplier-performance",
			middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)),
			h.GetSupplierPerformance,
		)
	}
}

func (h *Handler) GetWorkerProductivity(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	data, err := h.analyticsUC.GetWorkerProductivity(ctx, tenantID, warehouseID, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "worker productivity retrieved", data)
}

func (h *Handler) GetBinHeatmap(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	data, err := h.analyticsUC.GetBinHeatmap(ctx, tenantID, warehouseID, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "bin heatmap retrieved", data)
}

func (h *Handler) GetProductABCAnalysis(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	data, err := h.analyticsUC.GetProductABCAnalysis(ctx, tenantID, warehouseID, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ABC analysis retrieved", data)
}

func (h *Handler) GetInventoryAging(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	data, err := h.analyticsUC.GetInventoryAging(ctx, tenantID, warehouseID, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "inventory aging retrieved", data)
}

func (h *Handler) GetSupplierPerformance(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	data, err := h.analyticsUC.GetSupplierPerformance(ctx, tenantID, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "supplier performance retrieved", data)
}
