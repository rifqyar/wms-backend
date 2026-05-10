package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/analytics/usecase"
	_ "github.com/rifqyar/wms-backend/internal/projection/domain"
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

// GetWorkerProductivity godoc
// @Summary Get real-time worker productivity
// @Description Returns daily task completion counts and hours active for workers.
// @Tags Analytics
// @Produce json
// @Param limit query int false "Result limit (default 100)"
// @Success 200 {object} response.Envelope{data=[]domain.WorkerDailyProductivity}
// @Router /api/v1/analytics/worker-productivity [get]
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

// GetBinHeatmap godoc
// @Summary Get warehouse bin heatmap
// @Description Returns high-traffic bin locations ordered by heat score.
// @Tags Analytics
// @Produce json
// @Param limit query int false "Result limit (default 100)"
// @Success 200 {object} response.Envelope{data=[]domain.BinHeatmap}
// @Router /api/v1/analytics/bin-heatmap [get]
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

// GetProductABCAnalysis godoc
// @Summary Get SKU ABC analysis
// @Description Returns SKUs categorized by their movement frequency (A, B, or C).
// @Tags Analytics
// @Produce json
// @Param limit query int false "Result limit (default 100)"
// @Success 200 {object} response.Envelope{data=[]domain.ProductABCAnalysis}
// @Router /api/v1/analytics/abc-analysis [get]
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

// GetInventoryAging godoc
// @Summary Get inventory aging report
// @Description Returns stock quantities categorized into temporal buckets (30/60/90+ days).
// @Tags Analytics
// @Produce json
// @Param limit query int false "Result limit (default 100)"
// @Success 200 {object} response.Envelope{data=[]domain.InventoryAging}
// @Router /api/v1/analytics/inventory-aging [get]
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

// GetSupplierPerformance godoc
// @Summary Get supplier performance KPIs
// @Description Returns on-time delivery rates and QC rejection percentages per supplier.
// @Tags Analytics
// @Produce json
// @Param limit query int false "Result limit (default 100)"
// @Success 200 {object} response.Envelope{data=[]domain.SupplierPerformance}
// @Router /api/v1/analytics/supplier-performance [get]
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
