package http

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	outbox "github.com/rifqyar/wms-backend/internal/infrastructure/messaging/outbox"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// Handler holds all System Observability HTTP handlers.
type Handler struct {
	outboxRepo *outbox.OutboxRepository
}

// NewHandler creates a new System Observability Handler.
func NewHandler(outboxRepo *outbox.OutboxRepository) *Handler {
	return &Handler{outboxRepo: outboxRepo}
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
