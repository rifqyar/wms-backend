package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	ctDomain "github.com/rifqyar/wms-backend/internal/controltower/domain"
	"gorm.io/gorm"
)

type ControlTowerRepository struct {
	db *gorm.DB
}

func NewControlTowerRepository(db *gorm.DB) *ControlTowerRepository {
	return &ControlTowerRepository{db: db}
}

func (r *ControlTowerRepository) GetSummary(ctx context.Context, tenantID, warehouseID uuid.UUID) (*ctDomain.Summary, error) {
	warehouseHealth, err := r.GetWarehouseHealth(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	sla, err := r.GetSLAMonitor(ctx, tenantID, warehouseID, 10)
	if err != nil {
		return nil, err
	}
	shipments, err := r.GetShipments(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	inventory, err := r.GetInventoryHealth(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	backorders, err := r.GetBackorders(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	productivity, err := r.GetProductivity(ctx, tenantID, warehouseID, 5)
	if err != nil {
		return nil, err
	}
	systemHealth, err := r.GetSystemHealth(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return &ctDomain.Summary{
		WarehouseHealth: *warehouseHealth,
		SLA:             *sla,
		Shipments:       *shipments,
		Inventory:       *inventory,
		Backorders:      *backorders,
		Productivity:    *productivity,
		SystemHealth:    *systemHealth,
		GeneratedAt:     time.Now().UTC(),
	}, nil
}

func (r *ControlTowerRepository) GetWarehouseHealth(ctx context.Context, tenantID, warehouseID uuid.UUID) (*ctDomain.WarehouseHealth, error) {
	var row struct {
		OpenInbound      int
		OpenOutbound     int
		ActiveWaves      int
		ActivePickings   int
		ActivePackings   int
		PendingShipments int
		TodayInbound     int
		TodayOutbound    int
		TodayShipments   int
		TodayRevenue     float64
		GeneratedAt      time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE((SELECT SUM((x->>'count')::int) FROM projection.fulfillment_summary fs, jsonb_array_elements(fs.inbound) x WHERE fs.tenant_id = ? AND fs.warehouse_id = ? AND lower(x->>'status') NOT IN ('completed','cancelled')), 0)::int AS open_inbound,
	COALESCE((SELECT SUM((x->>'count')::int) FROM projection.fulfillment_summary fs, jsonb_array_elements(fs.outbound) x WHERE fs.tenant_id = ? AND fs.warehouse_id = ? AND lower(x->>'status') NOT IN ('shipped','cancelled','completed')), 0)::int AS open_outbound,
	COALESCE((SELECT COUNT(*) FROM projection.alerts WHERE tenant_id = ? AND warehouse_id = ? AND alert_type = 'WAVE_STUCK' AND status IN ('OPEN','ACKNOWLEDGED')), 0)::int AS active_waves,
	COALESCE((SELECT COUNT(*) FROM projection.alerts WHERE tenant_id = ? AND warehouse_id = ? AND alert_type = 'PICKING_STUCK' AND status IN ('OPEN','ACKNOWLEDGED')), 0)::int AS active_pickings,
	COALESCE((SELECT COUNT(*) FROM projection.alerts WHERE tenant_id = ? AND warehouse_id = ? AND alert_type = 'PACKING_STUCK' AND status IN ('OPEN','ACKNOWLEDGED')), 0)::int AS active_packings,
	COALESCE((SELECT ready_to_dispatch FROM projection.shipment_summary WHERE tenant_id = ? AND warehouse_id = ? LIMIT 1), 0)::int AS pending_shipments,
	0::int AS today_inbound,
	0::int AS today_outbound,
	COALESCE((SELECT delivered FROM projection.shipment_summary WHERE tenant_id = ? AND warehouse_id = ? LIMIT 1), 0)::int AS today_shipments,
	COALESCE((SELECT revenue_today FROM projection.billing_summary WHERE tenant_id = ? AND warehouse_id IN (?, '00000000-0000-0000-0000-000000000000'::uuid) ORDER BY warehouse_id DESC LIMIT 1), 0)::numeric AS today_revenue,
	NOW() AS generated_at
`, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	return &ctDomain.WarehouseHealth{
		OpenInbound: row.OpenInbound, OpenOutbound: row.OpenOutbound,
		ActiveWaves: row.ActiveWaves, ActivePickings: row.ActivePickings, ActivePackings: row.ActivePackings,
		PendingShipments: row.PendingShipments, TodayInbound: row.TodayInbound, TodayOutbound: row.TodayOutbound,
		TodayShipments: row.TodayShipments, TodayRevenue: row.TodayRevenue, GeneratedAt: fallbackTime(row.GeneratedAt),
	}, nil
}

func (r *ControlTowerRepository) GetSLAMonitor(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) (*ctDomain.SLAOverview, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	var counts struct {
		Warning    int
		BreachRisk int
		Breached   int
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(COUNT(*) FILTER (WHERE alert_type = 'SLA_BREACH_RISK' AND severity = 'WARNING'), 0)::int AS warning,
	COALESCE(COUNT(*) FILTER (WHERE alert_type = 'SLA_BREACH_RISK'), 0)::int AS breach_risk,
	COALESCE(COUNT(*) FILTER (WHERE alert_type = 'SLA_BREACHED'), 0)::int AS breached
FROM projection.alerts
WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
  AND alert_type IN ('SLA_BREACH_RISK','SLA_BREACHED')
  AND status IN ('OPEN','ACKNOWLEDGED')
`, tenantID, warehouseID).Scan(&counts).Error; err != nil {
		return nil, err
	}
	var rows []struct {
		EntityID    string
		AlertType   string
		Severity    string
		Description string
		Metadata    string
		CreatedAt   time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT entity_id, alert_type, severity, description, metadata::text AS metadata, created_at
FROM projection.alerts
WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
  AND alert_type IN ('SLA_BREACH_RISK','SLA_BREACHED')
  AND status IN ('OPEN','ACKNOWLEDGED')
ORDER BY severity DESC, created_at DESC
LIMIT ?
`, tenantID, warehouseID, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]ctDomain.SLAItem, 0, len(rows))
	for _, row := range rows {
		var meta map[string]any
		_ = json.Unmarshal([]byte(row.Metadata), &meta)
		deadline := parseTimeFromMeta(meta, "SLADeadline", "sla_deadline")
		status := "BREACH_RISK"
		if row.AlertType == "SLA_BREACHED" {
			status = "BREACHED"
		}
		items = append(items, ctDomain.SLAItem{
			SalesOrderID:  row.EntityID,
			SONumber:      stringFromMeta(meta, "OrderNo", "order_no", "so_number"),
			Customer:      stringFromMeta(meta, "Customer", "customer", "customer_code"),
			Priority:      stringFromMeta(meta, "Priority", "priority"),
			SLADeadline:   deadline,
			RemainingTime: remainingTime(deadline),
			CurrentStage:  stringFromMeta(meta, "CurrentStage", "current_stage"),
			Status:        status,
			Severity:      row.Severity,
		})
	}
	return &ctDomain.SLAOverview{
		Total:   counts.Warning + counts.BreachRisk + counts.Breached,
		Warning: counts.Warning, BreachRisk: counts.BreachRisk, Breached: counts.Breached,
		Items: items, GeneratedAt: time.Now().UTC(),
	}, nil
}

func (r *ControlTowerRepository) GetShipments(ctx context.Context, tenantID, warehouseID uuid.UUID) (*ctDomain.ShipmentTower, error) {
	var row struct {
		Pipeline        string
		ReadyToDispatch int
		InTransit       int
		Delivered       int
		Delayed         int
		GeneratedAt     time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT pipeline::text AS pipeline, ready_to_dispatch, in_transit, delivered, delayed, generated_at
FROM projection.shipment_summary
WHERE tenant_id = ? AND warehouse_id = ?
LIMIT 1
`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	var deliveryFailed int
	if err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(*)::int
FROM projection.alerts
WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
  AND alert_type IN ('SHIPMENT_EXCEPTION','SHIPMENT_DELAY')
  AND status IN ('OPEN','ACKNOWLEDGED')
`, tenantID, warehouseID).Scan(&deliveryFailed).Error; err != nil {
		return nil, err
	}
	pipeline := decodePipeline(row.Pipeline)
	return &ctDomain.ShipmentTower{
		ReadyToShip: row.ReadyToDispatch, DelayedShipment: row.Delayed,
		InTransit: row.InTransit, DeliveryFailed: deliveryFailed, DeliveredToday: row.Delivered,
		Pipeline: pipeline, GeneratedAt: fallbackTime(row.GeneratedAt),
	}, nil
}

func (r *ControlTowerRepository) GetInventoryHealth(ctx context.Context, tenantID, warehouseID uuid.UUID) (*ctDomain.InventoryHealth, error) {
	var row struct {
		LowStock            int
		CriticalStock       int
		NegativeInventory   int
		QuarantineInventory float64
		ExpiringInventory   int
		GeneratedAt         time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE(COUNT(*) FILTER (WHERE a.alert_type = 'LOW_STOCK'), 0)::int AS low_stock,
	COALESCE(COUNT(*) FILTER (WHERE a.alert_type = 'CRITICAL_STOCK'), 0)::int AS critical_stock,
	COALESCE(COUNT(*) FILTER (WHERE a.alert_type = 'NEGATIVE_INVENTORY'), 0)::int AS negative_inventory,
	COALESCE((SELECT quarantine_qty FROM projection.inventory_summary WHERE tenant_id = ? AND warehouse_id = ? LIMIT 1), 0)::numeric AS quarantine_inventory,
	COALESCE((SELECT expiring_soon FROM projection.inventory_summary WHERE tenant_id = ? AND warehouse_id = ? LIMIT 1), 0)::int AS expiring_inventory,
	NOW() AS generated_at
FROM projection.alerts a
WHERE a.tenant_id = ? AND a.warehouse_id = ?
  AND a.alert_type IN ('LOW_STOCK','CRITICAL_STOCK','NEGATIVE_INVENTORY')
  AND a.status IN ('OPEN','ACKNOWLEDGED')
`, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	return &ctDomain.InventoryHealth{
		LowStock: row.LowStock, CriticalStock: row.CriticalStock, NegativeInventory: row.NegativeInventory,
		QuarantineInventory: row.QuarantineInventory, ExpiringInventory: row.ExpiringInventory, GeneratedAt: fallbackTime(row.GeneratedAt),
	}, nil
}

func (r *ControlTowerRepository) GetBackorders(ctx context.Context, tenantID, warehouseID uuid.UUID) (*ctDomain.BackorderMonitor, error) {
	var row struct {
		OpenBackorders    int
		BackorderQty      float64
		BackorderValue    float64
		TopBackorderedSKU string
		GeneratedAt       time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT backorders AS open_backorders, backorder_qty, backorder_value, top_backordered_sku, generated_at
FROM projection.fulfillment_summary
WHERE tenant_id = ? AND warehouse_id = ?
LIMIT 1
`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	return &ctDomain.BackorderMonitor{
		OpenBackorders: row.OpenBackorders, BackorderQty: row.BackorderQty,
		BackorderValue: row.BackorderValue, TopBackorderedSKU: row.TopBackorderedSKU,
		GeneratedAt: fallbackTime(row.GeneratedAt),
	}, nil
}

func (r *ControlTowerRepository) GetProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) (*ctDomain.Productivity, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	var workers []struct {
		UserID          uuid.UUID
		WorkerName      string
		Role            string
		TasksCompleted  int
		ProductivityPct float64
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT user_id, worker_name, role, tasks_completed, lines_per_hour AS productivity_pct
FROM projection.worker_productivity
WHERE tenant_id = ? AND warehouse_id = ?
ORDER BY tasks_completed DESC, lines_per_hour DESC
LIMIT ?
`, tenantID, warehouseID, limit*3).Scan(&workers).Error; err != nil {
		return nil, err
	}
	out := &ctDomain.Productivity{
		TopPickers: []ctDomain.WorkerPerformance{}, TopPackers: []ctDomain.WorkerPerformance{}, TopReceivers: []ctDomain.WorkerPerformance{},
		GeneratedAt: time.Now().UTC(),
	}
	for _, row := range workers {
		perf := ctDomain.WorkerPerformance{
			UserID: row.UserID.String(), WorkerName: row.WorkerName, Role: row.Role,
			CompletedTasks: row.TasksCompleted, ProductivityPct: row.ProductivityPct,
		}
		switch row.Role {
		case "picker", "PICKER", "picking":
			out.TopPickers = appendLimited(out.TopPickers, perf, limit)
		case "packer", "PACKER", "packing":
			out.TopPackers = appendLimited(out.TopPackers, perf, limit)
		case "receiver", "RECEIVER", "receiving":
			out.TopReceivers = appendLimited(out.TopReceivers, perf, limit)
		default:
			out.TopPickers = appendLimited(out.TopPickers, perf, limit)
		}
	}
	_ = r.db.WithContext(ctx).Raw(`
SELECT
	0::int AS active_tasks,
	COALESCE(SUM(tasks_completed), 0)::int AS completed_tasks
FROM projection.worker_productivity
WHERE tenant_id = ? AND warehouse_id = ?
`, tenantID, warehouseID).Scan(out).Error
	return out, nil
}

func (r *ControlTowerRepository) GetSystemHealth(ctx context.Context, tenantID uuid.UUID) (*ctDomain.SystemHealth, error) {
	var row struct {
		WorkerHeartbeat string
		OutboxQueue     int
		DLQQueue        int
		FailedJobs      int
		EventThroughput int
		PlatformHealth  string
		GeneratedAt     time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT worker_heartbeat::text AS worker_heartbeat, outbox_queue, dlq_queue, failed_jobs, event_throughput, platform_health, generated_at
FROM projection.system_health
WHERE tenant_id IN (?, '00000000-0000-0000-0000-000000000000'::uuid)
ORDER BY tenant_id DESC
LIMIT 1
`, tenantID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out := &ctDomain.SystemHealth{
		OutboxQueue: row.OutboxQueue, DLQQueue: row.DLQQueue, FailedJobs: row.FailedJobs,
		EventProcessingLag: row.EventThroughput, PlatformHealth: row.PlatformHealth,
		GeneratedAt: fallbackTime(row.GeneratedAt), WorkerHeartbeat: []map[string]any{},
	}
	_ = json.Unmarshal([]byte(row.WorkerHeartbeat), &out.WorkerHeartbeat)
	if out.PlatformHealth == "" {
		out.PlatformHealth = "UNKNOWN"
	}
	erpSync, err := r.GetERPSyncHealth(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out.ERPSync = *erpSync
	return out, nil
}

func (r *ControlTowerRepository) GetERPSyncHealth(ctx context.Context, tenantID uuid.UUID) (*ctDomain.ERPSyncHealth, error) {
	var row struct {
		Enabled              bool
		FailedSyncCount      int
		LastSuccessfulSync   *time.Time
		QueueBacklog         int
		RetryCount           int
		UnresolvedErrorCount int
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT
	COALESCE((SELECT enabled FROM integration.erp_feature_flags WHERE tenant_id = ? LIMIT 1), FALSE) AS enabled,
	COALESCE((SELECT COUNT(*) FROM integration.erp_sync_logs WHERE tenant_id = ? AND status NOT IN ('SUCCESS','DONE','DUPLICATE')), 0)::int AS failed_sync_count,
	(SELECT MAX(finished_at) FROM integration.erp_sync_logs WHERE tenant_id = ? AND status IN ('SUCCESS','DONE')) AS last_successful_sync,
	COALESCE((SELECT COUNT(*) FROM integration.erp_job_queue WHERE tenant_id = ? AND job_status IN ('QUEUED','RETRY')), 0)::int AS queue_backlog,
	COALESCE((SELECT SUM(retry_count) FROM integration.erp_job_queue WHERE tenant_id = ? AND job_status IN ('QUEUED','RETRY','FAILED')), 0)::int AS retry_count,
	COALESCE((SELECT COUNT(*) FROM integration.erp_error_logs WHERE tenant_id = ? AND resolved = FALSE), 0)::int AS unresolved_error_count
`, tenantID, tenantID, tenantID, tenantID, tenantID, tenantID).Scan(&row).Error; err != nil {
		return nil, err
	}
	status := "DISABLED"
	switch {
	case row.Enabled && (row.FailedSyncCount > 0 || row.UnresolvedErrorCount > 0):
		status = "DEGRADED"
	case row.Enabled && row.QueueBacklog > 0:
		status = "BACKLOG"
	case row.Enabled:
		status = "HEALTHY"
	}
	return &ctDomain.ERPSyncHealth{
		Enabled: row.Enabled, Status: status, FailedSyncCount: row.FailedSyncCount,
		LastSuccessfulSync: row.LastSuccessfulSync, QueueBacklog: row.QueueBacklog,
		RetryCount: row.RetryCount, UnresolvedErrorCount: row.UnresolvedErrorCount,
		GeneratedAt: time.Now().UTC(),
	}, nil
}

func appendLimited(items []ctDomain.WorkerPerformance, item ctDomain.WorkerPerformance, limit int) []ctDomain.WorkerPerformance {
	if len(items) >= limit {
		return items
	}
	return append(items, item)
}

func decodePipeline(raw string) []ctDomain.PipelineStep {
	var statusRows []struct {
		Status string  `json:"status"`
		Count  int     `json:"count"`
		Value  float64 `json:"value"`
	}
	if raw == "" || json.Unmarshal([]byte(raw), &statusRows) != nil {
		return []ctDomain.PipelineStep{}
	}
	out := make([]ctDomain.PipelineStep, 0, len(statusRows))
	for _, row := range statusRows {
		out = append(out, ctDomain.PipelineStep{Stage: row.Status, Count: row.Count, Value: row.Value})
	}
	return out
}

func parseTimeFromMeta(meta map[string]any, keys ...string) time.Time {
	for _, key := range keys {
		if raw, ok := meta[key].(string); ok {
			if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}

func stringFromMeta(meta map[string]any, keys ...string) string {
	for _, key := range keys {
		if raw, ok := meta[key].(string); ok {
			return raw
		}
	}
	return ""
}

func remainingTime(deadline time.Time) string {
	if deadline.IsZero() {
		return ""
	}
	d := time.Until(deadline).Round(time.Minute)
	if d < 0 {
		return "overdue by " + (-d).String()
	}
	return d.String()
}

func fallbackTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Now().UTC()
	}
	return value
}
