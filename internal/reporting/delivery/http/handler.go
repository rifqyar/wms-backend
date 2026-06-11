package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/reporting/domain"
	"github.com/rifqyar/wms-backend/internal/reporting/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	reportingUC   *usecase.ReportingUseCase
	exportService *usecase.ExportService
}

func NewHandler(reportingUC *usecase.ReportingUseCase, exportService *usecase.ExportService) *Handler {
	return &Handler{reportingUC: reportingUC, exportService: exportService}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	group := rg.Group("/reporting")
	group.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		group.GET("/financial/ar-aging",
			middleware.RequirePermission(rbac.PermissionReportingFinancialARAgingView),
			h.GetARAging,
		)
		group.GET("/financial/ap-aging",
			middleware.RequirePermission(rbac.PermissionReportingFinancialAPAgingView),
			h.GetAPAging,
		)
		group.GET("/operational/inventory-aging",
			middleware.RequirePermission(rbac.PermissionReportingOperationalInventoryAgingView),
			h.GetInventoryAging,
		)
		group.GET("/operational/worker-productivity",
			middleware.RequirePermission(rbac.PermissionReportingOperationalWorkerProductivityView),
			h.GetWorkerProductivity,
		)
		group.POST("/exports",
			middleware.RequirePermission(rbac.PermissionReportingExport),
			h.RequestExport,
		)
	}
}

func (h *Handler) GetARAging(c *gin.Context) {
	q, page, err := reportQueryFromGin(c, false)
	if err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.reportingUC.GetARAging(shared.ContextFromGin(c), q)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "AR aging report retrieved", reportPayload(result), pagination.NewMeta(page, result.Total))
}

func (h *Handler) GetAPAging(c *gin.Context) {
	q, page, err := reportQueryFromGin(c, false)
	if err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.reportingUC.GetAPAging(shared.ContextFromGin(c), q)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "AP aging report retrieved", reportPayload(result), pagination.NewMeta(page, result.Total))
}

func (h *Handler) GetInventoryAging(c *gin.Context) {
	q, page, err := reportQueryFromGin(c, true)
	if err != nil {
		response.Error(c, err)
		return
	}
	result, err := h.reportingUC.GetInventoryAging(shared.ContextFromGin(c), q)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "inventory aging report retrieved", reportPayload(result), pagination.NewMeta(page, result.Total))
}

func (h *Handler) GetWorkerProductivity(c *gin.Context) {
	q, page, err := reportQueryFromGin(c, true)
	if err != nil {
		response.Error(c, err)
		return
	}
	q.Timezone = c.DefaultQuery("timezone", "UTC")
	q.DailyCutoffTime = c.DefaultQuery("daily_cutoff_time", "00:00:00")
	if _, err := time.LoadLocation(q.Timezone); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid timezone"))
		return
	}
	if _, err := time.Parse("15:04:05", q.DailyCutoffTime); err != nil {
		if parsed, parseErr := time.Parse("15:04", q.DailyCutoffTime); parseErr == nil {
			q.DailyCutoffTime = parsed.Format("15:04:05")
		} else {
			response.Error(c, apperr.ErrBadRequest("invalid daily_cutoff_time"))
			return
		}
	}

	result, err := h.reportingUC.GetWorkerProductivity(shared.ContextFromGin(c), q)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "worker productivity report retrieved", reportPayload(result), pagination.NewMeta(page, result.Total))
}

func (h *Handler) RequestExport(c *gin.Context) {
	var req domain.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid export request body"))
		return
	}

	ctx := shared.ContextFromGin(c)
	req.TenantID = uuid.UUID(shared.MustTenantID(ctx))
	req.RequestedBy = uuid.UUID(shared.UserIDFrom(ctx))
	if wid := uuid.UUID(shared.WarehouseIDFrom(ctx)); wid != uuid.Nil {
		req.WarehouseID = &wid
	}

	result, err := h.exportService.RequestExport(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusAccepted, response.Envelope{
		Success: true,
		Message: "report export queued",
		Data:    result,
	})
}

func reportQueryFromGin(c *gin.Context, requireWarehouse bool) (domain.ReportQuery, pagination.Request, error) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	var warehouseID *uuid.UUID
	if wid := uuid.UUID(shared.WarehouseIDFrom(ctx)); wid != uuid.Nil {
		warehouseID = &wid
	} else if requireWarehouse {
		return domain.ReportQuery{}, page, apperr.ErrBadRequest("warehouse_id is required")
	}

	asOfDate, err := parseDateQuery(c, "as_of_date")
	if err != nil {
		return domain.ReportQuery{}, page, err
	}
	if asOfDate == nil {
		now := time.Now().UTC()
		defaultAsOf := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		asOfDate = &defaultAsOf
	}

	dateFrom, err := parseDateQuery(c, "date_from")
	if err != nil {
		return domain.ReportQuery{}, page, err
	}
	dateTo, err := parseDateQuery(c, "date_to")
	if err != nil {
		return domain.ReportQuery{}, page, err
	}

	return domain.ReportQuery{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		AsOfDate:    *asOfDate,
		DateFrom:    dateFrom,
		DateTo:      dateTo,
		Search:      c.Query("search"),
		Status:      c.Query("status"),
		SortBy:      c.Query("sort_by"),
		SortOrder:   c.DefaultQuery("sort_order", "desc"),
		Limit:       page.Limit,
		Offset:      page.Offset(),
	}, page, nil
}

func parseDateQuery(c *gin.Context, key string) (*time.Time, error) {
	raw := c.Query(key)
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, apperr.ErrBadRequest(key + " must use YYYY-MM-DD")
	}
	return &parsed, nil
}

func reportPayload[T any](result domain.ReportResult[T]) gin.H {
	return gin.H{
		"rows":         result.Rows,
		"aggregates":   result.Aggregates,
		"export_ready": result.ExportReady,
	}
}
