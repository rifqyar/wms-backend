package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	dashboardDomain "github.com/rifqyar/wms-backend/internal/dashboard/domain"
	"gorm.io/gorm"
)

type DashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetSummary(ctx context.Context, tenantID, warehouseID uuid.UUID, roleScope string) (*dashboardDomain.DashboardSummary, error) {
	var row struct {
		KPIs            string
		WarehouseHealth string
		OrderHealth     string
		PlatformHealth  string
		GeneratedAt     time.Time
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT kpis::text AS kpis, warehouse_health::text AS warehouse_health, order_health::text AS order_health,
       platform_health::text AS platform_health, generated_at
FROM projection.dashboard_summary
WHERE tenant_id = ? AND warehouse_id = ? AND role_scope = ?
LIMIT 1`, tenantID, warehouseID, roleScope).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.GeneratedAt.IsZero() {
		return r.summaryFallback(ctx, tenantID, warehouseID)
	}

	out := emptySummary()
	out.GeneratedAt = row.GeneratedAt
	_ = decodeJSON(row.KPIs, &out.KPIs)
	_ = decodeJSON(row.WarehouseHealth, &out.WarehouseHealth)
	_ = decodeJSON(row.OrderHealth, &out.OrderHealth)
	_ = decodeJSON(row.PlatformHealth, &out.PlatformHealth)
	return out, nil
}

func (r *DashboardRepository) GetInventory(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.InventorySummary, error) {
	var row struct {
		TotalSKU        int
		AvailableQty    float64
		AllocatedQty    float64
		QuarantineQty   float64
		ExpiringSoon    int
		LowStockItems   int
		DeadStock       int
		InventoryValue  float64
		StatusBreakdown string
		Trend           string
		Aging           string
		GeneratedAt     time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT total_sku, available_qty, allocated_qty, quarantine_qty, expiring_soon, low_stock_items, dead_stock,
       inventory_value, status_breakdown::text AS status_breakdown, trend::text AS trend, aging::text AS aging, generated_at
FROM projection.inventory_summary
WHERE tenant_id = ? AND warehouse_id = ?
LIMIT 1`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.GeneratedAt.IsZero() {
		return r.inventoryFallback(ctx, tenantID, warehouseID)
	}

	out := &dashboardDomain.InventorySummary{
		TotalSKU:       row.TotalSKU,
		AvailableQty:   row.AvailableQty,
		AllocatedQty:   row.AllocatedQty,
		QuarantineQty:  row.QuarantineQty,
		ExpiringSoon:   row.ExpiringSoon,
		LowStockItems:  row.LowStockItems,
		DeadStock:      row.DeadStock,
		InventoryValue: row.InventoryValue,
		GeneratedAt:    row.GeneratedAt,
	}
	_ = decodeJSON(row.StatusBreakdown, &out.StatusBreakdown)
	_ = decodeJSON(row.Trend, &out.Trend)
	_ = decodeJSON(row.Aging, &out.Aging)
	return out, nil
}

func (r *DashboardRepository) GetFulfillment(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.FulfillmentSummary, error) {
	var row struct {
		Inbound            string
		Outbound           string
		SalesOrders        string
		PurchaseOrders     string
		FulfillmentTrend   string
		OrderAging         string
		OpenSalesOrders    int
		OpenPurchaseOrders int
		FillRate           float64
		SLACompliance      float64
		Backorders         int
		BackorderQty       float64
		BackorderValue     float64
		TopBackorderedSKU  string
		GeneratedAt        time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT inbound::text AS inbound, outbound::text AS outbound, sales_orders::text AS sales_orders,
       purchase_orders::text AS purchase_orders, fulfillment_trend::text AS fulfillment_trend, order_aging::text AS order_aging,
       open_sales_orders, open_purchase_orders, fill_rate, sla_compliance, backorders, backorder_qty, backorder_value,
       top_backordered_sku, generated_at
FROM projection.fulfillment_summary
WHERE tenant_id = ? AND warehouse_id = ?
LIMIT 1`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out := &dashboardDomain.FulfillmentSummary{
		OpenSalesOrders:    row.OpenSalesOrders,
		OpenPurchaseOrders: row.OpenPurchaseOrders,
		FillRate:           row.FillRate,
		SLACompliance:      row.SLACompliance,
		Backorders:         row.Backorders,
		BackorderQty:       row.BackorderQty,
		BackorderValue:     row.BackorderValue,
		TopBackorderedSKU:  row.TopBackorderedSKU,
		GeneratedAt:        fallbackTime(row.GeneratedAt),
	}
	_ = decodeJSON(row.Inbound, &out.Inbound)
	_ = decodeJSON(row.Outbound, &out.Outbound)
	_ = decodeJSON(row.SalesOrders, &out.SalesOrders)
	_ = decodeJSON(row.PurchaseOrders, &out.PurchaseOrders)
	_ = decodeJSON(row.FulfillmentTrend, &out.FulfillmentTrend)
	_ = decodeJSON(row.OrderAging, &out.OrderAging)
	return out, nil
}

func (r *DashboardRepository) GetShipments(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.ShipmentSummary, error) {
	var row struct {
		Pipeline        string
		ReadyToDispatch int
		Departed        int
		InTransit       int
		Delivered       int
		Delayed         int
		GeneratedAt     time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT pipeline::text AS pipeline, ready_to_dispatch, departed, in_transit, delivered, delayed, generated_at
FROM projection.shipment_summary
WHERE tenant_id = ? AND warehouse_id = ?
LIMIT 1`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out := &dashboardDomain.ShipmentSummary{
		ReadyToDispatch: row.ReadyToDispatch,
		Departed:        row.Departed,
		InTransit:       row.InTransit,
		Delivered:       row.Delivered,
		Delayed:         row.Delayed,
		GeneratedAt:     fallbackTime(row.GeneratedAt),
	}
	_ = decodeJSON(row.Pipeline, &out.Pipeline)
	return out, nil
}

func (r *DashboardRepository) GetBilling(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.BillingSummary, error) {
	var row struct {
		OpenInvoices    int
		DueToday        int
		OverdueInvoices int
		TotalReceivable float64
		Paid            int
		RevenueToday    float64
		InvoiceSummary  string
		ARAging         string
		CollectionTrend string
		GeneratedAt     time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT open_invoices, due_today, overdue_invoices, total_receivable, paid, revenue_today,
       invoice_summary::text AS invoice_summary, ar_aging::text AS ar_aging, collection_trend::text AS collection_trend, generated_at
FROM projection.billing_summary
WHERE tenant_id = ? AND warehouse_id IN (?, '00000000-0000-0000-0000-000000000000'::uuid)
ORDER BY warehouse_id DESC
LIMIT 1`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out := &dashboardDomain.BillingSummary{
		OpenInvoices:    row.OpenInvoices,
		DueToday:        row.DueToday,
		OverdueInvoices: row.OverdueInvoices,
		TotalReceivable: row.TotalReceivable,
		Paid:            row.Paid,
		RevenueToday:    row.RevenueToday,
		GeneratedAt:     fallbackTime(row.GeneratedAt),
	}
	_ = decodeJSON(row.InvoiceSummary, &out.InvoiceSummary)
	_ = decodeJSON(row.ARAging, &out.ARAging)
	_ = decodeJSON(row.CollectionTrend, &out.CollectionTrend)
	return out, nil
}

func (r *DashboardRepository) GetReplenishment(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.ReplenishmentSummary, error) {
	var row struct {
		OpenTasks           int
		CriticalTasks       int
		ReserveBinShortages int
		Workload            string
		GeneratedAt         time.Time
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT open_tasks, critical_tasks, reserve_bin_shortages, workload::text AS workload, generated_at
FROM projection.replenishment_summary
WHERE tenant_id = ? AND warehouse_id = ?
LIMIT 1`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out := &dashboardDomain.ReplenishmentSummary{
		OpenTasks:           row.OpenTasks,
		CriticalTasks:       row.CriticalTasks,
		ReserveBinShortages: row.ReserveBinShortages,
		GeneratedAt:         fallbackTime(row.GeneratedAt),
	}
	_ = decodeJSON(row.Workload, &out.Workload)
	return out, nil
}

func (r *DashboardRepository) GetProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]dashboardDomain.WorkerProductivity, error) {
	var rows []dashboardDomain.WorkerProductivity
	err := r.db.WithContext(ctx).Raw(`
SELECT user_id, worker_name, role, tasks_completed, picks_per_hour, lines_per_hour, generated_at
FROM projection.worker_productivity
WHERE tenant_id = ? AND warehouse_id = ?
ORDER BY tasks_completed DESC, lines_per_hour DESC
LIMIT ?`, tenantID, warehouseID, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		return rows, nil
	}
	return r.productivityFallback(ctx, tenantID, warehouseID, limit)
}

func (r *DashboardRepository) GetSystemHealth(ctx context.Context, tenantID uuid.UUID) (*dashboardDomain.SystemHealth, error) {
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
LIMIT 1`, tenantID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out := &dashboardDomain.SystemHealth{
		OutboxQueue:     row.OutboxQueue,
		DLQQueue:        row.DLQQueue,
		FailedJobs:      row.FailedJobs,
		EventThroughput: row.EventThroughput,
		PlatformHealth:  row.PlatformHealth,
		GeneratedAt:     fallbackTime(row.GeneratedAt),
	}
	if out.PlatformHealth == "" {
		out.PlatformHealth = "UNKNOWN"
	}
	_ = decodeJSON(row.WorkerHeartbeat, &out.WorkerHeartbeat)
	return out, nil
}

func (r *DashboardRepository) GetActivityFeed(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]dashboardDomain.ActivityFeedItem, error) {
	var rows []struct {
		ID          uuid.UUID
		EventType   string
		Title       string
		Description string
		Severity    string
		OccurredAt  time.Time
		Metadata    string
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT id, event_type, title, description, severity, occurred_at, metadata::text AS metadata
FROM projection.dashboard_activity_feed
WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
ORDER BY occurred_at DESC
LIMIT ?`, tenantID, warehouseID, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]dashboardDomain.ActivityFeedItem, 0, len(rows))
	for _, row := range rows {
		item := dashboardDomain.ActivityFeedItem{
			ID:          row.ID,
			EventType:   row.EventType,
			Title:       row.Title,
			Description: row.Description,
			Severity:    row.Severity,
			OccurredAt:  row.OccurredAt,
			Metadata:    map[string]any{},
		}
		_ = decodeJSON(row.Metadata, &item.Metadata)
		items = append(items, item)
	}
	return items, nil
}

func (r *DashboardRepository) summaryFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.DashboardSummary, error) {
	inventory, err := r.inventoryFallback(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	out := emptySummary()
	out.KPIs = []dashboardDomain.Metric{
		{Key: "inventory_value", Label: "Inventory Value", Value: inventory.InventoryValue, Unit: "currency", DrilldownRoute: "/wms/inventory"},
		{Key: "available_inventory", Label: "Available Inventory", Value: inventory.AvailableQty, Unit: "qty", DrilldownRoute: "/wms/inventory"},
		{Key: "open_sales_orders", Label: "Open Sales Orders", Value: 0, Unit: "count", DrilldownRoute: "/oms/sales-orders"},
		{Key: "open_purchase_orders", Label: "Open Purchase Orders", Value: 0, Unit: "count", DrilldownRoute: "/oms/purchase-orders"},
		{Key: "open_shipments", Label: "Open Shipments", Value: 0, Unit: "count", DrilldownRoute: "/outbound/shipments"},
		{Key: "backorders", Label: "Backorders", Value: 0, Unit: "count", DrilldownRoute: "/outbound/backorders"},
		{Key: "todays_revenue", Label: "Today's Revenue", Value: 0, Unit: "currency", DrilldownRoute: "/reporting/financial/ar-aging"},
		{Key: "outstanding_ar", Label: "Outstanding AR", Value: 0, Unit: "currency", DrilldownRoute: "/reporting/financial/ar-aging"},
	}
	out.WarehouseHealth["available_qty"] = inventory.AvailableQty
	out.WarehouseHealth["allocated_qty"] = inventory.AllocatedQty
	return out, nil
}

func (r *DashboardRepository) inventoryFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.InventorySummary, error) {
	var row struct {
		TotalSKU       int
		AvailableQty   float64
		AllocatedQty   float64
		InventoryValue float64
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(DISTINCT product_id)::int AS total_sku,
       COALESCE(SUM(qty_available), 0) AS available_qty,
       COALESCE(SUM(qty_allocated), 0) AS allocated_qty,
       0 AS inventory_value
FROM projection.stock_summary
WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	out := &dashboardDomain.InventorySummary{
		TotalSKU:       row.TotalSKU,
		AvailableQty:   row.AvailableQty,
		AllocatedQty:   row.AllocatedQty,
		InventoryValue: row.InventoryValue,
		GeneratedAt:    time.Now().UTC(),
		StatusBreakdown: []dashboardDomain.StatusCount{
			{Status: "Available", Qty: row.AvailableQty},
			{Status: "Allocated", Qty: row.AllocatedQty},
		},
	}
	var aging struct {
		Q0  float64
		Q31 float64
		Q61 float64
		Q90 float64
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT COALESCE(SUM(qty_0_to_30_days), 0) AS q0,
       COALESCE(SUM(qty_31_to_60_days), 0) AS q31,
       COALESCE(SUM(qty_61_to_90_days), 0) AS q61,
       COALESCE(SUM(qty_over_90_days), 0) AS q90
FROM projection.inventory_aging
WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&aging).Error; err != nil {
		return nil, err
	}
	out.Aging = []dashboardDomain.TrendPoint{
		{Label: "0-30", Qty: aging.Q0, Value: aging.Q0},
		{Label: "31-60", Qty: aging.Q31, Value: aging.Q31},
		{Label: "61-90", Qty: aging.Q61, Value: aging.Q61},
		{Label: "90+", Qty: aging.Q90, Value: aging.Q90},
	}
	return out, nil
}

func (r *DashboardRepository) productivityFallback(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]dashboardDomain.WorkerProductivity, error) {
	var rows []dashboardDomain.WorkerProductivity
	err := r.db.WithContext(ctx).Raw(`
SELECT user_id, '' AS worker_name, 'worker' AS role, SUM(tasks_completed)::int AS tasks_completed,
       0 AS picks_per_hour, 0 AS lines_per_hour, MAX(updated_at) AS generated_at
FROM projection.worker_daily_productivity
WHERE tenant_id = ? AND warehouse_id = ?
GROUP BY user_id
ORDER BY tasks_completed DESC
LIMIT ?`, tenantID, warehouseID, limit).Scan(&rows).Error
	return rows, err
}

func emptySummary() *dashboardDomain.DashboardSummary {
	return &dashboardDomain.DashboardSummary{
		KPIs:            []dashboardDomain.Metric{},
		WarehouseHealth: map[string]float64{},
		OrderHealth:     map[string]float64{},
		PlatformHealth:  map[string]float64{},
		GeneratedAt:     time.Now().UTC(),
	}
}

func fallbackTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Now().UTC()
	}
	return value
}

func decodeJSON(raw string, target any) error {
	if raw == "" {
		return nil
	}
	return json.Unmarshal([]byte(raw), target)
}
