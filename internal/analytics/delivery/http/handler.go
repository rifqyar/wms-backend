package http

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	analyticsDomain "github.com/rifqyar/wms-backend/internal/analytics/domain"
	"github.com/rifqyar/wms-backend/internal/analytics/usecase"
	_ "github.com/rifqyar/wms-backend/internal/projection/domain"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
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
			middleware.RequirePermission(rbac.PermissionReportingOperationalWorkerProductivityView),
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
			middleware.RequirePermission(rbac.PermissionReportingOperationalInventoryAgingView),
			h.GetInventoryAging,
		)
		analyticsGroup.GET("/supplier-performance",
			middleware.RequirePermission(rbac.Of(rbac.ModuleReports, rbac.ActionRead)),
			h.GetSupplierPerformance,
		)
		analyticsGroup.GET("/inventory-aging/summary",
			middleware.RequirePermission(rbac.PermissionReportingOperationalInventoryAgingView),
			h.GetInventoryAgingSummary,
		)
		analyticsGroup.GET("/worker-productivity/summary",
			middleware.RequirePermission(rbac.PermissionReportingOperationalWorkerProductivityView),
			h.GetWorkerProductivitySummary,
		)
		analyticsGroup.GET("/warehouse-kpi",
			middleware.RequirePermission(rbac.PermissionReportingOperationalWorkerProductivityView),
			h.GetWarehouseKPI,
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
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse_id is required"))
		return
	}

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
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse_id is required"))
		return
	}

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
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse_id is required"))
		return
	}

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
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse_id is required"))
		return
	}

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

func (h *Handler) GetInventoryAgingSummary(c *gin.Context) {
	query, err := analyticsQueryFromGin(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	data, err := h.analyticsUC.GetInventoryAgingSummary(shared.ContextFromGin(c), query)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "inventory aging summary retrieved", data)
}

func (h *Handler) GetWorkerProductivitySummary(c *gin.Context) {
	query, err := analyticsQueryFromGin(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	data, err := h.analyticsUC.GetWorkerProductivitySummary(shared.ContextFromGin(c), query)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "worker productivity summary retrieved", data)
}

func (h *Handler) GetWarehouseKPI(c *gin.Context) {
	query, err := analyticsQueryFromGin(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	data, err := h.analyticsUC.GetWarehouseKPI(shared.ContextFromGin(c), query)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouse KPI retrieved", data)
}

func analyticsQueryFromGin(c *gin.Context) (analyticsDomain.AnalyticsQuery, error) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		return analyticsDomain.AnalyticsQuery{}, apperr.ErrBadRequest("warehouse_id is required")
	}

	dateFrom, err := parseDate(c.Query("date_from"))
	if err != nil {
		return analyticsDomain.AnalyticsQuery{}, apperr.ErrBadRequest("date_from must use YYYY-MM-DD")
	}
	dateTo, err := parseDate(c.Query("date_to"))
	if err != nil {
		return analyticsDomain.AnalyticsQuery{}, apperr.ErrBadRequest("date_to must use YYYY-MM-DD")
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	timezone := c.DefaultQuery("timezone", "UTC")
	if _, err := time.LoadLocation(timezone); err != nil {
		return analyticsDomain.AnalyticsQuery{}, apperr.ErrBadRequest("invalid timezone")
	}

	cutoff := c.DefaultQuery("daily_cutoff_time", "00:00:00")
	if _, err := time.Parse("15:04:05", cutoff); err != nil {
		if parsed, parseErr := time.Parse("15:04", cutoff); parseErr == nil {
			cutoff = parsed.Format("15:04:05")
		} else {
			return analyticsDomain.AnalyticsQuery{}, apperr.ErrBadRequest("invalid daily_cutoff_time")
		}
	}

	return analyticsDomain.AnalyticsQuery{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		DateFrom:        dateFrom,
		DateTo:          dateTo,
		Timezone:        timezone,
		DailyCutoffTime: cutoff,
		Limit:           limit,
	}, nil
}

func parseDate(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", raw)
}
