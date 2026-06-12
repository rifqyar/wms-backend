package http

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	alertRepo "github.com/rifqyar/wms-backend/internal/alerts/repository"
	alertUC "github.com/rifqyar/wms-backend/internal/alerts/usecase"
	projectionDomain "github.com/rifqyar/wms-backend/internal/projection/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	useCase *alertUC.AlertUseCase
}

type AlertResponse struct {
	ID              uuid.UUID                      `json:"id"`
	TenantID        uuid.UUID                      `json:"tenant_id"`
	WarehouseID     *uuid.UUID                     `json:"warehouse_id"`
	AlertType       projectionDomain.AlertType     `json:"alert_type"`
	Severity        projectionDomain.AlertSeverity `json:"severity"`
	EntityType      string                         `json:"entity_type"`
	EntityID        string                         `json:"entity_id"`
	Title           string                         `json:"title"`
	Description     string                         `json:"description"`
	Metadata        map[string]any                 `json:"metadata"`
	Status          projectionDomain.AlertStatus   `json:"status"`
	CreatedAt       time.Time                      `json:"created_at"`
	UpdatedAt       time.Time                      `json:"updated_at"`
	AcknowledgedAt  *time.Time                     `json:"acknowledged_at"`
	ResolvedAt      *time.Time                     `json:"resolved_at"`
	DismissedAt     *time.Time                     `json:"dismissed_at"`
	LastTriggeredAt time.Time                      `json:"last_triggered_at"`
	OccurrenceCount int                            `json:"occurrence_count"`
}

func NewHandler(useCase *alertUC.AlertUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func RegisterRoutes(router *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	group := router.Group("/alerts")
	group.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	group.GET("", middleware.RequirePermission(rbac.PermissionAlertsView), h.List)
	group.GET("/:id", middleware.RequirePermission(rbac.PermissionAlertsView), h.Get)
	group.POST("/:id/acknowledge", middleware.RequirePermission(rbac.PermissionAlertsAcknowledge), h.Acknowledge)
	group.POST("/:id/resolve", middleware.RequirePermission(rbac.PermissionAlertsResolve), h.Resolve)
	group.POST("/:id/dismiss", middleware.RequirePermission(rbac.PermissionAlertsDismiss), h.Dismiss)
}

func (h *Handler) List(c *gin.Context) {
	tenantID, warehouseID, ok := parseScope(c)
	if !ok {
		return
	}

	limit := 200
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.Error(c, apperr.ErrBadRequest("invalid limit"))
			return
		}
		limit = parsed
	}

	alerts, err := h.useCase.List(c.Request.Context(), alertRepo.AlertFilter{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		Severity:    c.Query("severity"),
		AlertType:   c.Query("alert_type"),
		Status:      c.Query("status"),
		Limit:       limit,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	data := make([]AlertResponse, 0, len(alerts))
	for _, alert := range alerts {
		data = append(data, toResponse(alert))
	}
	response.OK(c, "alerts retrieved", data)
}

func (h *Handler) Get(c *gin.Context) {
	h.withAlertID(c, func(tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) {
		alert, err := h.useCase.Get(c.Request.Context(), tenantID, warehouseID, id)
		if err != nil {
			response.Error(c, err)
			return
		}
		response.OK(c, "alert retrieved", toResponse(*alert))
	})
}

func (h *Handler) Acknowledge(c *gin.Context) {
	h.change(c, h.useCase.Acknowledge, "alert acknowledged")
}

func (h *Handler) Resolve(c *gin.Context) {
	h.change(c, h.useCase.Resolve, "alert resolved")
}

func (h *Handler) Dismiss(c *gin.Context) {
	h.change(c, h.useCase.Dismiss, "alert dismissed")
}

func (h *Handler) change(c *gin.Context, fn func(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) (*projectionDomain.Alert, error), message string) {
	h.withAlertID(c, func(tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) {
		alert, err := fn(c.Request.Context(), tenantID, warehouseID, id)
		if err != nil {
			response.Error(c, err)
			return
		}
		response.OK(c, message, toResponse(*alert))
	})
}

func (h *Handler) withAlertID(c *gin.Context, fn func(tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID)) {
	tenantID, warehouseID, ok := parseScope(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid alert id"))
		return
	}
	fn(tenantID, warehouseID, id)
}

func parseScope(c *gin.Context) (uuid.UUID, *uuid.UUID, bool) {
	tenantID, err := uuid.Parse(middleware.GetTenantID(c))
	if err != nil {
		response.Error(c, apperr.ErrTenantViolation())
		return uuid.Nil, nil, false
	}

	var warehouseID *uuid.UUID
	if raw := middleware.GetWarehouseID(c); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, apperr.ErrBadRequest("invalid warehouse id"))
			return uuid.Nil, nil, false
		}
		warehouseID = &parsed
	}
	return tenantID, warehouseID, true
}

func toResponse(alert projectionDomain.Alert) AlertResponse {
	metadata := map[string]any{}
	if len(alert.Metadata) > 0 {
		_ = json.Unmarshal(alert.Metadata, &metadata)
	}

	return AlertResponse{
		ID:              alert.ID,
		TenantID:        alert.TenantID,
		WarehouseID:     alert.WarehouseID,
		AlertType:       alert.AlertType,
		Severity:        alert.Severity,
		EntityType:      alert.EntityType,
		EntityID:        alert.EntityID,
		Title:           alert.Title,
		Description:     alert.Description,
		Metadata:        metadata,
		Status:          alert.Status,
		CreatedAt:       alert.CreatedAt,
		UpdatedAt:       alert.UpdatedAt,
		AcknowledgedAt:  alert.AcknowledgedAt,
		ResolvedAt:      alert.ResolvedAt,
		DismissedAt:     alert.DismissedAt,
		LastTriggeredAt: alert.LastTriggeredAt,
		OccurrenceCount: alert.OccurrenceCount,
	}
}
