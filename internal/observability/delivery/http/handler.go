package http

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	outbox "github.com/rifqyar/wms-backend/internal/infrastructure/messaging/outbox"
	obsmetrics "github.com/rifqyar/wms-backend/internal/observability"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// Handler holds all System Observability HTTP handlers.
type Handler struct {
	outboxRepo *outbox.OutboxRepository
	db         *gorm.DB
}

// NewHandler creates a new System Observability Handler.
func NewHandler(outboxRepo *outbox.OutboxRepository, db *gorm.DB) *Handler {
	return &Handler{outboxRepo: outboxRepo, db: db}
}

// RegisterRoutes attaches System Admin routes to the router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	system := rg.Group("/system")
	system.Use(jwtMw, middleware.TenantScope())
	{
		// DLQ Management
		system.GET("/events/dlq",
			middleware.RequirePermission(rbac.Of(rbac.ModulePlatform, rbac.ActionRead)),
			h.ListDLQ,
		)
		system.GET("/events/health",
			middleware.RequirePermission(rbac.Of(rbac.ModulePlatform, rbac.ActionRead)),
			h.EventHealth,
		)
		system.POST("/events/dlq/retry",
			middleware.RequirePermission(rbac.Of(rbac.ModulePlatform, rbac.ActionExecute)),
			h.RetryDLQ,
		)

		// Worker Heartbeat
		system.GET("/workers/heartbeat",
			middleware.RequirePermission(rbac.Of(rbac.ModulePlatform, rbac.ActionRead)),
			h.ListWorkerHeartbeats,
		)
		system.GET("/inventory/anomalies",
			middleware.RequirePermission(rbac.Of(rbac.ModulePlatform, rbac.ActionRead)),
			h.ListInventoryAnomalies,
		)
		system.GET("/orders/stuck",
			middleware.RequirePermission(rbac.Of(rbac.ModulePlatform, rbac.ActionRead)),
			h.ListStuckOrders,
		)
	}
}

// ---- GET /api/v1/system/events/dlq ----

func (h *Handler) ListDLQ(c *gin.Context) {
	records, err := h.outboxRepo.FetchDLQ(c.Request.Context(), 100)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "dead-letter queue retrieved", records)
}

// ---- GET /api/v1/system/events/health ----

type EventHealthResponse struct {
	PendingOutbox    int64                     `json:"pending_outbox"`
	FailedOutbox     int64                     `json:"failed_outbox"`
	DLQDepth         int64                     `json:"dlq_depth"`
	WorkerCount      int                       `json:"worker_count"`
	UnhealthyWorkers int                       `json:"unhealthy_workers"`
	Workers          []WorkerHeartbeatResponse `json:"workers"`
}

func (h *Handler) EventHealth(c *gin.Context) {
	ctx := c.Request.Context()
	pending, err := h.outboxRepo.CountPending(ctx)
	if err != nil {
		response.Error(c, err)
		return
	}
	failed, err := h.outboxRepo.CountFailed(ctx)
	if err != nil {
		response.Error(c, err)
		return
	}
	dlqDepth, err := h.outboxRepo.CountDLQ(ctx)
	if err != nil {
		response.Error(c, err)
		return
	}
	workers, err := h.workerHeartbeatResponses(ctx)
	if err != nil {
		response.Error(c, err)
		return
	}

	unhealthy := 0
	for _, worker := range workers {
		if !worker.IsHealthy {
			unhealthy++
		}
	}

	response.OK(c, "event health retrieved", EventHealthResponse{
		PendingOutbox:    pending,
		FailedOutbox:     failed,
		DLQDepth:         dlqDepth,
		WorkerCount:      len(workers),
		UnhealthyWorkers: unhealthy,
		Workers:          workers,
	})
}

// ---- POST /api/v1/system/events/dlq/retry ----

type RetryDLQRequest struct {
	RecordID string `json:"record_id" binding:"required,uuid"`
}

func (h *Handler) RetryDLQ(c *gin.Context) {
	var req RetryDLQRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	dlqID, _ := uuid.Parse(req.RecordID)

	dlqRecord, err := h.outboxRepo.FetchDLQByID(c.Request.Context(), dlqID)
	if err != nil {
		response.Error(c, err)
		return
	}

	var payload map[string]any
	if err := json.Unmarshal(dlqRecord.Payload, &payload); err != nil {
		response.Error(c, err)
		return
	}

	outboxIDStr, ok := payload["outbox_id"].(string)
	if !ok {
		response.Error(c, fmt.Errorf("outbox_id missing from DLQ payload"))
		return
	}
	outboxID, _ := uuid.Parse(outboxIDStr)

	// First try to retry from failed outbox records
	if err := h.outboxRepo.RetryFailed(c.Request.Context(), outboxID); err != nil {
		response.Error(c, err)
		return
	}

	// Also clean up the DLQ entry if it exists
	_ = h.outboxRepo.DeleteDLQ(c.Request.Context(), outboxID)

	response.OK(c, "DLQ record re-queued for retry", nil)
}

// ---- GET /api/v1/system/workers/heartbeat ----

type WorkerHeartbeatResponse struct {
	WorkerName    string    `json:"worker_name"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	WorkerStatus  int16     `json:"worker_status"`
	AgeSeconds    float64   `json:"age_seconds"`
	IsHealthy     bool      `json:"is_healthy"`
}

func (h *Handler) ListWorkerHeartbeats(c *gin.Context) {
	result, err := h.workerHeartbeatResponses(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "worker heartbeats retrieved", result)
}

func (h *Handler) workerHeartbeatResponses(ctx context.Context) ([]WorkerHeartbeatResponse, error) {
	heartbeats, err := h.outboxRepo.FetchHeartbeats(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	result := make([]WorkerHeartbeatResponse, 0, len(heartbeats))
	for _, hb := range heartbeats {
		age := now.Sub(hb.LastHeartbeat).Seconds()
		result = append(result, WorkerHeartbeatResponse{
			WorkerName:    hb.WorkerName,
			LastHeartbeat: hb.LastHeartbeat,
			WorkerStatus:  hb.WorkerStatus,
			AgeSeconds:    math.Round(age*100) / 100,
			IsHealthy:     hb.WorkerStatus == 1 && age < 30, // Healthy if active and heartbeat < 30s old
		})
	}
	return result, nil
}

// ---- GET /api/v1/system/inventory/anomalies ----

type InventoryAnomalyResponse struct {
	TenantID        uuid.UUID `json:"tenant_id"`
	WarehouseID     uuid.UUID `json:"warehouse_id"`
	ProductID       uuid.UUID `json:"product_id"`
	BinLocationID   uuid.UUID `json:"bin_location_id"`
	InventoryStatus int16     `json:"inventory_status"`
	BatchNo         string    `json:"batch_no"`
	SerialNo        string    `json:"serial_no"`
	QtyOnHand       float64   `json:"qty_on_hand"`
	QtyAllocated    float64   `json:"qty_allocated"`
	QtyAvailable    float64   `json:"qty_available"`
	AnomalyType     string    `json:"anomaly_type"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (h *Handler) ListInventoryAnomalies(c *gin.Context) {
	tenantID, warehouseID, limit, ok := h.queryScope(c, 50)
	if !ok {
		return
	}

	query := `
SELECT
    tenant_id,
    warehouse_id,
    product_id,
    bin_location_id,
    inventory_status,
    COALESCE(batch_no, '') AS batch_no,
    COALESCE(serial_no, '') AS serial_no,
    qty_on_hand,
    qty_allocated,
    qty_available,
    CASE
        WHEN qty_on_hand < 0 OR qty_allocated < 0 OR qty_available < 0 THEN 'NEGATIVE_QTY'
        WHEN qty_available > qty_on_hand THEN 'AVAILABLE_GT_ON_HAND'
        WHEN qty_allocated > qty_on_hand THEN 'ALLOCATED_GT_ON_HAND'
        ELSE 'UNKNOWN'
    END AS anomaly_type,
    updated_at
FROM inventory.inv_inventory_balance
WHERE tenant_id = ?
  AND (?::uuid IS NULL OR warehouse_id = ?::uuid)
  AND (
      qty_on_hand < 0
      OR qty_allocated < 0
      OR qty_available < 0
      OR qty_available > qty_on_hand
      OR qty_allocated > qty_on_hand
  )
ORDER BY updated_at DESC
LIMIT ?`

	rows := make([]InventoryAnomalyResponse, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(query, tenantID, warehouseID, warehouseID, limit).Scan(&rows).Error; err != nil {
		response.Error(c, err)
		return
	}

	h.recordInventoryAnomalyMetrics(rows)
	response.OK(c, "inventory anomalies retrieved", rows)
}

// ---- GET /api/v1/system/orders/stuck ----

type StuckOrderResponse struct {
	Source      string    `json:"source"`
	ID          uuid.UUID `json:"id"`
	DocumentNo  string    `json:"document_no"`
	Status      int16     `json:"status"`
	WarehouseID uuid.UUID `json:"warehouse_id"`
	CreatedAt   time.Time `json:"created_at"`
	AgeHours    float64   `json:"age_hours"`
}

func (h *Handler) ListStuckOrders(c *gin.Context) {
	tenantID, warehouseID, limit, ok := h.queryScope(c, 50)
	if !ok {
		return
	}
	ageHours, ok := intQuery(c, "age_hours", 24, 1, 24*30)
	if !ok {
		return
	}

	query := `
WITH stuck_sales_orders AS (
    SELECT
        'sales_order' AS source,
        id,
        order_no AS document_no,
        order_status AS status,
        COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid) AS warehouse_id,
        created_at,
        ROUND((EXTRACT(EPOCH FROM (NOW() - created_at)) / 3600)::numeric, 2) AS age_hours
    FROM oms.oms_sales_orders
    WHERE tenant_id = ?
      AND (?::uuid IS NULL OR warehouse_id = ?::uuid)
      AND order_status IN (2, 3, 4, 5, 6, 8, 14, 15)
      AND created_at <= NOW() - (? * INTERVAL '1 hour')
),
stuck_outbounds AS (
    SELECT
        'outbound' AS source,
        id,
        outbound_no AS document_no,
        outbound_status AS status,
        warehouse_id,
        created_at,
        ROUND((EXTRACT(EPOCH FROM (NOW() - created_at)) / 3600)::numeric, 2) AS age_hours
    FROM wms.wms_outbound_headers
    WHERE tenant_id = ?
      AND (?::uuid IS NULL OR warehouse_id = ?::uuid)
      AND outbound_status IN (1, 2, 3, 4, 6, 7)
      AND created_at <= NOW() - (? * INTERVAL '1 hour')
)
SELECT * FROM stuck_sales_orders
UNION ALL
SELECT * FROM stuck_outbounds
ORDER BY age_hours DESC, created_at ASC
LIMIT ?`

	rows := make([]StuckOrderResponse, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(
		query,
		tenantID, warehouseID, warehouseID, ageHours,
		tenantID, warehouseID, warehouseID, ageHours,
		limit,
	).Scan(&rows).Error; err != nil {
		response.Error(c, err)
		return
	}

	h.recordStuckOrderMetrics(rows)
	response.OK(c, "stuck orders retrieved", rows)
}

func (h *Handler) queryScope(c *gin.Context, defaultLimit int) (uuid.UUID, any, int, bool) {
	tenantID, err := uuid.Parse(middleware.GetTenantID(c))
	if err != nil || tenantID == uuid.Nil {
		response.Error(c, apperr.ErrTenantViolation())
		return uuid.Nil, nil, 0, false
	}

	var warehouseID any
	warehouseRaw := c.Query("warehouse_id")
	if warehouseRaw == "" {
		warehouseRaw = middleware.GetWarehouseID(c)
	}
	if warehouseRaw != "" {
		parsed, parseErr := uuid.Parse(warehouseRaw)
		if parseErr != nil {
			response.Error(c, apperr.ErrBadRequest("warehouse_id must be a valid UUID"))
			return uuid.Nil, nil, 0, false
		}
		warehouseID = parsed
	}

	limit, ok := intQuery(c, "limit", defaultLimit, 1, 200)
	if !ok {
		return uuid.Nil, nil, 0, false
	}
	return tenantID, warehouseID, limit, true
}

func intQuery(c *gin.Context, key string, fallback, minValue, maxValue int) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minValue || value > maxValue {
		response.Error(c, apperr.ErrBadRequest(fmt.Sprintf("%s must be between %d and %d", key, minValue, maxValue)))
		return 0, false
	}
	return value, true
}

func (h *Handler) recordInventoryAnomalyMetrics(rows []InventoryAnomalyResponse) {
	counts := map[string]float64{
		"NEGATIVE_QTY":         0,
		"AVAILABLE_GT_ON_HAND": 0,
		"ALLOCATED_GT_ON_HAND": 0,
		"UNKNOWN":              0,
	}
	for _, row := range rows {
		counts[row.AnomalyType]++
	}
	for anomalyType, count := range counts {
		obsmetrics.InventoryAnomaliesTotal.WithLabelValues(anomalyType).Set(count)
	}
}

func (h *Handler) recordStuckOrderMetrics(rows []StuckOrderResponse) {
	counts := map[string]float64{"sales_order": 0, "outbound": 0}
	for _, row := range rows {
		counts[row.Source]++
	}
	for source, count := range counts {
		obsmetrics.StuckOrdersTotal.WithLabelValues(source).Set(count)
	}
}
