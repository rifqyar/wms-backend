// Package observability provides health check and Prometheus metrics endpoints.
package observability

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/rifqyar/wms-backend/internal/infrastructure/database"
)

// ---- Prometheus Metrics ------------------------------------------------

var (
	// HTTPRequestsTotal counts all HTTP requests by method, path, and status.
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "http_requests_total",
			Help:      "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestDuration tracks request latency histograms.
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "wms",
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request duration in seconds",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// InventoryReservationsTotal counts stock reservation operations.
	InventoryReservationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "inventory_reservations_total",
			Help:      "Total inventory reservation attempts",
		},
		[]string{"status", "sku"},
	)

	// OutboxPendingGauge tracks pending outbox records.
	OutboxPendingGauge = promauto.NewGauge(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "outbox_pending_records",
			Help:      "Number of pending outbox records",
		},
	)

	// ActiveSessionsGauge tracks active JWT sessions.
	ActiveSessionsGauge = promauto.NewGauge(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "active_sessions_total",
			Help:      "Number of active user sessions",
		},
	)

	// TasksCompletedTotal counts completed tasks by type.
	TasksCompletedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "tasks_completed_total",
			Help:      "Total number of warehouse tasks completed",
		},
		[]string{"task_type"},
	)

	// TasksFailedTotal counts permanently failed tasks by type.
	TasksFailedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "tasks_failed_total",
			Help:      "Total number of warehouse tasks permanently failed",
		},
		[]string{"task_type"},
	)

	// WorkerHeartbeatAge tracks how long ago each worker last reported.
	WorkerHeartbeatAge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "worker_heartbeat_age_seconds",
			Help:      "Seconds since last worker heartbeat",
		},
		[]string{"worker_name"},
	)

	// InventoryAnomaliesTotal tracks current inventory quantity invariant violations.
	InventoryAnomaliesTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "inventory_anomalies_total",
			Help:      "Current inventory quantity anomaly count by type",
		},
		[]string{"anomaly_type"},
	)

	// StuckOrdersTotal tracks current stuck sales/outbound orders.
	StuckOrdersTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "stuck_orders_total",
			Help:      "Current stuck order count by source",
		},
		[]string{"source"},
	)

	ERPSyncTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "erp_sync_total",
			Help:      "Total ERP sync operations by adapter, object, direction, and result",
		},
		[]string{"adapter_type", "object_type", "direction", "result"},
	)

	ERPSyncLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "wms",
			Name:      "erp_sync_latency_seconds",
			Help:      "ERP sync operation latency in seconds",
			Buckets:   []float64{0.1, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300},
		},
		[]string{"adapter_type", "object_type", "direction"},
	)

	ERPQueueDepth = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_queue_depth",
			Help:      "Current ERP retry/processing queue depth",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPOldestQueuedJobAge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_oldest_queued_job_age_seconds",
			Help:      "Age in seconds of the oldest queued ERP job",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPRetryCount = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_retry_count",
			Help:      "Current ERP retry job count",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPDLQCount = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_dlq_count",
			Help:      "Current ERP dead-letter job count",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPReconciliationMismatchCount = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_reconciliation_mismatch_count",
			Help:      "Current unresolved ERP reconciliation mismatch count",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPUnknownResultCount = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_unknown_result_count",
			Help:      "Current ERP unknown-result posting count",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPCheckpointLag = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_checkpoint_lag_seconds",
			Help:      "Current ERP checkpoint lag in seconds",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPDocumentsProcessedPerMinute = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_documents_processed_per_minute",
			Help:      "ERP documents processed in the last minute",
		},
		[]string{"tenant_id", "adapter_type"},
	)

	ERPAdapterHealth = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_adapter_health",
			Help:      "ERP adapter health as numeric state: 1 healthy, 0 degraded/unhealthy",
		},
		[]string{"tenant_id", "adapter_type", "status"},
	)

	ERPLastSuccessfulSyncTimestamp = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "wms",
			Name:      "erp_last_successful_sync_timestamp",
			Help:      "Unix timestamp of the last successful ERP sync by direction",
		},
		[]string{"tenant_id", "adapter_type", "direction"},
	)
)

// ---- Health Checks -----------------------------------------------------

// HealthStatus holds the result of a component health check.
type HealthStatus struct {
	Status    string            `json:"status"` // "ok" or "degraded"
	Timestamp time.Time         `json:"timestamp"`
	Checks    map[string]string `json:"checks"`
}

// HealthChecker aggregates all component health checks.
type HealthChecker struct {
	dbManager *database.Manager
}

// NewHealthChecker creates a new HealthChecker.
func NewHealthChecker(dbManager *database.Manager) *HealthChecker {
	return &HealthChecker{dbManager: dbManager}
}

// Check performs all health checks and returns the aggregated status.
func (h *HealthChecker) Check(ctx context.Context) HealthStatus {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	checks := make(map[string]string)
	overallOK := true

	// Check all database connections.
	dbResults := h.dbManager.Ping(ctx)
	for key, err := range dbResults {
		if err != nil {
			checks["db_"+string(key)] = "unhealthy: " + err.Error()
			overallOK = false
		} else {
			checks["db_"+string(key)] = "ok"
		}
	}

	status := "ok"
	if !overallOK {
		status = "degraded"
	}

	return HealthStatus{
		Status:    status,
		Timestamp: time.Now().UTC(),
		Checks:    checks,
	}
}

// RegisterRoutes attaches health and metrics endpoints.
// These routes bypass the security middleware stack intentionally.
func RegisterRoutes(engine *gin.Engine, checker *HealthChecker) {
	// Kubernetes liveness probe — always returns 200 if process is running.
	engine.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Kubernetes readiness probe — returns 200 only if all dependencies are healthy.
	engine.GET("/health/ready", func(c *gin.Context) {
		status := checker.Check(c.Request.Context())
		code := http.StatusOK
		if status.Status != "ok" {
			code = http.StatusServiceUnavailable
		}
		c.JSON(code, status)
	})

	// Prometheus metrics endpoint.
	engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
}
