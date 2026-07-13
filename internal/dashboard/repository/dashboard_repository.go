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
	if row.GeneratedAt.IsZero() || (row.OpenSalesOrders == 0 && row.OpenPurchaseOrders == 0 && row.Backorders == 0 && row.Inbound == "" && row.Outbound == "") {
		return r.fulfillmentFallback(ctx, tenantID, warehouseID)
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
	if row.GeneratedAt.IsZero() || (row.ReadyToDispatch == 0 && row.Departed == 0 && row.InTransit == 0 && row.Delivered == 0 && row.Delayed == 0 && row.Pipeline == "") {
		return r.shipmentFallback(ctx, tenantID, warehouseID)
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
	if row.GeneratedAt.IsZero() || (row.OpenInvoices == 0 && row.DueToday == 0 && row.OverdueInvoices == 0 && row.TotalReceivable == 0 && row.Paid == 0 && row.RevenueToday == 0 && row.InvoiceSummary == "") {
		return r.billingFallback(ctx, tenantID, warehouseID)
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
	if row.GeneratedAt.IsZero() || (row.OpenTasks == 0 && row.CriticalTasks == 0 && row.ReserveBinShortages == 0 && row.Workload == "") {
		return r.replenishmentFallback(ctx, tenantID, warehouseID)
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
	if len(rows) == 0 {
		return r.activityFallback(ctx, tenantID, warehouseID, limit)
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
	fulfillment, err := r.fulfillmentFallback(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	shipments, err := r.shipmentFallback(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	billing, err := r.billingFallback(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	replenishment, err := r.replenishmentFallback(ctx, tenantID, warehouseID)
	if err != nil {
		return nil, err
	}
	out := emptySummary()
	out.KPIs = []dashboardDomain.Metric{
		{Key: "inventory_value", Label: "Inventory Value", Value: inventory.InventoryValue, Unit: "currency", DrilldownRoute: "/inventory"},
		{Key: "available_inventory", Label: "Available Inventory", Value: inventory.AvailableQty, Unit: "qty", DrilldownRoute: "/inventory"},
		{Key: "open_sales_orders", Label: "Open Sales Orders", Value: float64(fulfillment.OpenSalesOrders), Unit: "count", DrilldownRoute: "/oms/orders/sales"},
		{Key: "open_purchase_orders", Label: "Open Purchase Orders", Value: float64(fulfillment.OpenPurchaseOrders), Unit: "count", DrilldownRoute: "/oms/orders/purchase"},
		{Key: "open_shipments", Label: "Open Shipments", Value: float64(shipments.ReadyToDispatch + shipments.Departed + shipments.InTransit), Unit: "count", DrilldownRoute: "/outbound/shipments"},
		{Key: "backorders", Label: "Backorders", Value: float64(fulfillment.Backorders), Unit: "count", DrilldownRoute: "/outbound/exceptions"},
		{Key: "todays_revenue", Label: "Today's Revenue", Value: billing.RevenueToday, Unit: "currency", DrilldownRoute: "/oms/billing"},
		{Key: "outstanding_ar", Label: "Outstanding AR", Value: billing.TotalReceivable, Unit: "currency", DrilldownRoute: "/oms/billing"},
		{Key: "replenishment_tasks", Label: "Replenishment Tasks", Value: float64(replenishment.OpenTasks), Unit: "count", DrilldownRoute: "/outbound/replenishment"},
	}
	out.WarehouseHealth["available_qty"] = inventory.AvailableQty
	out.WarehouseHealth["allocated_qty"] = inventory.AllocatedQty
	out.OrderHealth["open_sales_orders"] = float64(fulfillment.OpenSalesOrders)
	out.OrderHealth["open_purchase_orders"] = float64(fulfillment.OpenPurchaseOrders)
	out.OrderHealth["open_shipments"] = float64(shipments.ReadyToDispatch + shipments.Departed + shipments.InTransit)
	return out, nil
}

func (r *DashboardRepository) inventoryFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.InventorySummary, error) {
	var row struct {
		TotalSKU       int
		QtyOnHand      float64
		AvailableQty   float64
		AllocatedQty   float64
		QuarantineQty  float64
		LowStockItems  int
		InventoryValue float64
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(DISTINCT product_id)::int AS total_sku,
       COALESCE(SUM(qty_on_hand), 0) AS qty_on_hand,
       COALESCE(SUM(qty_available), 0) AS available_qty,
       COALESCE(SUM(qty_allocated), 0) AS allocated_qty,
       COALESCE(SUM(qty_on_hand) FILTER (WHERE inventory_status <> 1), 0) AS quarantine_qty,
       COUNT(DISTINCT product_id) FILTER (WHERE qty_on_hand > 0 AND qty_available <= 0)::int AS low_stock_items,
       0 AS inventory_value
FROM inventory.inv_inventory_balance
WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	out := &dashboardDomain.InventorySummary{
		TotalSKU:       row.TotalSKU,
		AvailableQty:   row.AvailableQty,
		AllocatedQty:   row.AllocatedQty,
		QuarantineQty:  row.QuarantineQty,
		LowStockItems:  row.LowStockItems,
		InventoryValue: row.InventoryValue,
		GeneratedAt:    time.Now().UTC(),
		StatusBreakdown: []dashboardDomain.StatusCount{
			{Status: "On Hand", Qty: row.QtyOnHand},
			{Status: "Available", Qty: row.AvailableQty},
			{Status: "Allocated", Qty: row.AllocatedQty},
			{Status: "Non Allocatable", Qty: row.QuarantineQty},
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
	if aging.Q0 == 0 && aging.Q31 == 0 && aging.Q61 == 0 && aging.Q90 == 0 && row.QtyOnHand > 0 {
		if err := r.db.WithContext(ctx).Raw(`
SELECT COALESCE(SUM(CASE WHEN CURRENT_DATE - updated_at::date <= 30 THEN qty_on_hand ELSE 0 END), 0) AS q0,
       COALESCE(SUM(CASE WHEN CURRENT_DATE - updated_at::date BETWEEN 31 AND 60 THEN qty_on_hand ELSE 0 END), 0) AS q31,
       COALESCE(SUM(CASE WHEN CURRENT_DATE - updated_at::date BETWEEN 61 AND 90 THEN qty_on_hand ELSE 0 END), 0) AS q61,
       COALESCE(SUM(CASE WHEN CURRENT_DATE - updated_at::date > 90 THEN qty_on_hand ELSE 0 END), 0) AS q90
FROM inventory.inv_inventory_balance
WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&aging).Error; err != nil {
			return nil, err
		}
	}
	out.Aging = []dashboardDomain.TrendPoint{
		{Label: "0-30", Qty: aging.Q0, Value: aging.Q0},
		{Label: "31-60", Qty: aging.Q31, Value: aging.Q31},
		{Label: "61-90", Qty: aging.Q61, Value: aging.Q61},
		{Label: "90+", Qty: aging.Q90, Value: aging.Q90},
	}
	return out, nil
}

func (r *DashboardRepository) fulfillmentFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.FulfillmentSummary, error) {
	out := &dashboardDomain.FulfillmentSummary{GeneratedAt: time.Now().UTC()}
	if err := r.db.WithContext(ctx).Raw(`
SELECT CASE inbound_status
         WHEN 0 THEN 'DRAFT' WHEN 1 THEN 'OPEN' WHEN 2 THEN 'SCHEDULED' WHEN 3 THEN 'ARRIVED'
         WHEN 4 THEN 'RECEIVING' WHEN 5 THEN 'QC' WHEN 6 THEN 'PUTAWAY' WHEN 7 THEN 'COMPLETED'
         WHEN 9 THEN 'CANCELLED' ELSE 'UNKNOWN'
       END AS status,
       COUNT(*)::int AS count
FROM wms.wms_inbound_headers
WHERE tenant_id = ? AND warehouse_id = ?
GROUP BY inbound_status
ORDER BY inbound_status`, tenantID, warehouseID).Scan(&out.Inbound).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT CASE outbound_status
         WHEN 0 THEN 'DRAFT' WHEN 1 THEN 'CONFIRMED' WHEN 2 THEN 'PICKING' WHEN 3 THEN 'PACKED'
         WHEN 4 THEN 'SHIPPED' WHEN 5 THEN 'CANCELLED' WHEN 6 THEN 'PICKED' WHEN 7 THEN 'PARTIALLY_PICKED'
         ELSE 'UNKNOWN'
       END AS status,
       COUNT(*)::int AS count
FROM wms.wms_outbound_headers
WHERE tenant_id = ? AND warehouse_id = ?
GROUP BY outbound_status
ORDER BY outbound_status`, tenantID, warehouseID).Scan(&out.Outbound).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT CASE order_status
         WHEN 0 THEN 'DRAFT' WHEN 1 THEN 'SUBMITTED' WHEN 2 THEN 'APPROVED' WHEN 3 THEN 'ALLOCATED'
         WHEN 4 THEN 'PARTIALLY_ALLOCATED' WHEN 5 THEN 'PICKING' WHEN 6 THEN 'PACKING' WHEN 7 THEN 'SHIPPED'
         WHEN 8 THEN 'PARTIALLY_SHIPPED' WHEN 9 THEN 'COMPLETED' WHEN 10 THEN 'CANCELLED' WHEN 11 THEN 'ON_HOLD'
         WHEN 12 THEN 'RETURNED' WHEN 13 THEN 'DELIVERED' WHEN 14 THEN 'PARTIALLY_DELIVERED' WHEN 15 THEN 'BACKORDERED'
         ELSE 'UNKNOWN'
       END AS status,
       COUNT(*)::int AS count
FROM oms.oms_sales_orders
WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
GROUP BY order_status
ORDER BY order_status`, tenantID, warehouseID).Scan(&out.SalesOrders).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT CASE po_status
         WHEN 0 THEN 'DRAFT' WHEN 1 THEN 'SUBMITTED' WHEN 2 THEN 'APPROVED'
         WHEN 3 THEN 'RECEIVING' WHEN 4 THEN 'RECEIVED' WHEN 5 THEN 'CANCELLED'
         ELSE 'UNKNOWN'
       END AS status,
       COUNT(*)::int AS count
FROM oms.oms_purchase_orders
WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
GROUP BY po_status
ORDER BY po_status`, tenantID, warehouseID).Scan(&out.PurchaseOrders).Error; err != nil {
		return nil, err
	}
	var metrics struct {
		OpenSalesOrders    int
		OpenPurchaseOrders int
		TotalOrders        int
		FulfilledOrders    int
		SLACompliant       int
		Backorders         int
		BackorderQty       float64
		BackorderValue     float64
		TopBackorderedSKU  string
	}
	if err := r.db.WithContext(ctx).Raw(`
WITH scoped_orders AS (
	SELECT id, tenant_id, order_status, sla_deadline
	FROM oms.oms_sales_orders
	WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL)
),
backorder AS (
	SELECT COUNT(DISTINCT sod.sales_order_id)::int AS backorders,
	       COALESCE(SUM(sod.backorder_qty), 0) AS backorder_qty,
	       COALESCE(SUM(sod.backorder_qty * COALESCE(sod.unit_price, 0)), 0) AS backorder_value
	FROM oms.oms_sales_order_details sod
	JOIN scoped_orders so ON so.id = sod.sales_order_id AND so.tenant_id = sod.tenant_id
	WHERE COALESCE(sod.backorder_qty, 0) > 0
),
top_sku AS (
	SELECT COALESCE(p.sku_code, sod.product_id::text) AS sku
	FROM oms.oms_sales_order_details sod
	JOIN scoped_orders so ON so.id = sod.sales_order_id AND so.tenant_id = sod.tenant_id
	LEFT JOIN master.ms_products p ON p.id = sod.product_id AND p.tenant_id = sod.tenant_id
	WHERE COALESCE(sod.backorder_qty, 0) > 0
	GROUP BY COALESCE(p.sku_code, sod.product_id::text)
	ORDER BY SUM(sod.backorder_qty) DESC
	LIMIT 1
)
SELECT COUNT(*) FILTER (WHERE order_status NOT IN (9, 10, 13))::int AS open_sales_orders,
       (SELECT COUNT(*)::int FROM oms.oms_purchase_orders WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL) AND po_status NOT IN (4, 5)) AS open_purchase_orders,
       COUNT(*) FILTER (WHERE order_status <> 10)::int AS total_orders,
       COUNT(*) FILTER (WHERE order_status IN (9, 13))::int AS fulfilled_orders,
       COUNT(*) FILTER (WHERE order_status IN (9, 10, 13) OR sla_deadline IS NULL OR sla_deadline >= NOW())::int AS sla_compliant,
       COALESCE((SELECT backorders FROM backorder), 0) AS backorders,
       COALESCE((SELECT backorder_qty FROM backorder), 0) AS backorder_qty,
       COALESCE((SELECT backorder_value FROM backorder), 0) AS backorder_value,
       COALESCE((SELECT sku FROM top_sku), '') AS top_backordered_sku
FROM scoped_orders`, tenantID, warehouseID, tenantID, warehouseID).Scan(&metrics).Error; err != nil {
		return nil, err
	}
	out.OpenSalesOrders = metrics.OpenSalesOrders
	out.OpenPurchaseOrders = metrics.OpenPurchaseOrders
	out.Backorders = metrics.Backorders
	out.BackorderQty = metrics.BackorderQty
	out.BackorderValue = metrics.BackorderValue
	out.TopBackorderedSKU = metrics.TopBackorderedSKU
	if metrics.TotalOrders > 0 {
		out.FillRate = float64(metrics.FulfilledOrders) / float64(metrics.TotalOrders) * 100
		out.SLACompliance = float64(metrics.SLACompliant) / float64(metrics.TotalOrders) * 100
	} else {
		out.SLACompliance = 100
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT to_char(day, 'DD Mon') AS label,
       COALESCE(COUNT(so.id), 0)::float AS value
FROM generate_series(CURRENT_DATE - INTERVAL '6 days', CURRENT_DATE, INTERVAL '1 day') AS day
LEFT JOIN oms.oms_sales_orders so
  ON so.created_at::date = day::date
 AND so.tenant_id = ?
 AND (so.warehouse_id = ? OR so.warehouse_id IS NULL)
GROUP BY day
ORDER BY day`, tenantID, warehouseID).Scan(&out.FulfillmentTrend).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT bucket AS label, COUNT(*)::float AS value
FROM (
	SELECT CASE
		WHEN CURRENT_DATE - created_at::date <= 1 THEN '0-1d'
		WHEN CURRENT_DATE - created_at::date <= 3 THEN '2-3d'
		WHEN CURRENT_DATE - created_at::date <= 7 THEN '4-7d'
		ELSE '8d+'
	END AS bucket
	FROM oms.oms_sales_orders
	WHERE tenant_id = ? AND (warehouse_id = ? OR warehouse_id IS NULL) AND order_status NOT IN (9, 10, 13)
) x
GROUP BY bucket
ORDER BY MIN(CASE bucket WHEN '0-1d' THEN 1 WHEN '2-3d' THEN 2 WHEN '4-7d' THEN 3 ELSE 4 END)`, tenantID, warehouseID).Scan(&out.OrderAging).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *DashboardRepository) shipmentFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.ShipmentSummary, error) {
	out := &dashboardDomain.ShipmentSummary{GeneratedAt: time.Now().UTC()}
	if err := r.db.WithContext(ctx).Raw(`
SELECT CASE shipment_status
         WHEN 0 THEN 'DRAFT' WHEN 1 THEN 'PLANNED' WHEN 2 THEN 'READY_TO_DISPATCH' WHEN 3 THEN 'DISPATCHED'
         WHEN 4 THEN 'DEPARTED' WHEN 5 THEN 'IN_TRANSIT' WHEN 6 THEN 'DELIVERED' WHEN 7 THEN 'CLOSED'
         WHEN 9 THEN 'CANCELLED' ELSE 'UNKNOWN'
       END AS status,
       COUNT(*)::int AS count
FROM wms.wms_shipments
WHERE tenant_id = ? AND warehouse_id = ?
GROUP BY shipment_status
ORDER BY shipment_status`, tenantID, warehouseID).Scan(&out.Pipeline).Error; err != nil {
		return nil, err
	}
	var row struct {
		ReadyToDispatch int
		Departed        int
		InTransit       int
		Delivered       int
		Delayed         int
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(*) FILTER (WHERE shipment_status IN (1, 2, 3))::int AS ready_to_dispatch,
       COUNT(*) FILTER (WHERE shipment_status = 4)::int AS departed,
       COUNT(*) FILTER (WHERE shipment_status = 5)::int AS in_transit,
       COUNT(*) FILTER (WHERE shipment_status IN (6, 7))::int AS delivered,
       COUNT(*) FILTER (
         WHERE shipment_status IN (3, 4, 5)
           AND COALESCE(in_transit_at, departure_time, created_at) < NOW() - INTERVAL '24 hours'
       )::int AS delayed
FROM wms.wms_shipments
WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out.ReadyToDispatch = row.ReadyToDispatch
	out.Departed = row.Departed
	out.InTransit = row.InTransit
	out.Delivered = row.Delivered
	out.Delayed = row.Delayed
	return out, nil
}

func (r *DashboardRepository) billingFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.BillingSummary, error) {
	out := &dashboardDomain.BillingSummary{GeneratedAt: time.Now().UTC()}
	var row struct {
		OpenInvoices    int
		DueToday        int
		OverdueInvoices int
		TotalReceivable float64
		Paid            int
		RevenueToday    float64
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(*) FILTER (WHERE ai.invoice_status NOT IN ('PAID', 'CANCELLED'))::int AS open_invoices,
       COUNT(*) FILTER (WHERE ai.invoice_status NOT IN ('PAID', 'CANCELLED') AND ai.due_at::date = CURRENT_DATE)::int AS due_today,
       COUNT(*) FILTER (WHERE ai.invoice_status NOT IN ('PAID', 'CANCELLED') AND ai.due_at::date < CURRENT_DATE)::int AS overdue_invoices,
       COALESCE(SUM(GREATEST(ai.total_amount - ai.paid_amount, 0)) FILTER (WHERE ai.invoice_status NOT IN ('PAID', 'CANCELLED')), 0) AS total_receivable,
       COUNT(*) FILTER (WHERE ai.invoice_status = 'PAID')::int AS paid,
       COALESCE(SUM(ai.total_amount) FILTER (
         WHERE ai.invoice_status <> 'CANCELLED'
           AND COALESCE(ai.paid_at, ai.approved_at, ai.issued_at, ai.created_at)::date = CURRENT_DATE
       ), 0) AS revenue_today
FROM oms.ar_invoices ai
LEFT JOIN oms.oms_sales_orders so ON so.id = ai.sales_order_id AND so.tenant_id = ai.tenant_id
WHERE ai.tenant_id = ? AND (so.warehouse_id = ? OR so.warehouse_id IS NULL)`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out.OpenInvoices = row.OpenInvoices
	out.DueToday = row.DueToday
	out.OverdueInvoices = row.OverdueInvoices
	out.TotalReceivable = row.TotalReceivable
	out.Paid = row.Paid
	out.RevenueToday = row.RevenueToday
	if err := r.db.WithContext(ctx).Raw(`
SELECT ai.invoice_status AS status,
       COUNT(*)::int AS count,
       COALESCE(SUM(ai.total_amount), 0) AS value
FROM oms.ar_invoices ai
LEFT JOIN oms.oms_sales_orders so ON so.id = ai.sales_order_id AND so.tenant_id = ai.tenant_id
WHERE ai.tenant_id = ? AND (so.warehouse_id = ? OR so.warehouse_id IS NULL)
GROUP BY ai.invoice_status
ORDER BY ai.invoice_status`, tenantID, warehouseID).Scan(&out.InvoiceSummary).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT bucket AS label, COALESCE(SUM(amount), 0)::float AS value
FROM (
	SELECT CASE
		WHEN due_at IS NULL OR due_at::date >= CURRENT_DATE THEN 'Current'
		WHEN CURRENT_DATE - due_at::date <= 30 THEN '1-30'
		WHEN CURRENT_DATE - due_at::date <= 60 THEN '31-60'
		WHEN CURRENT_DATE - due_at::date <= 90 THEN '61-90'
		ELSE '90+'
	END AS bucket,
	GREATEST(total_amount - paid_amount, 0) AS amount
	FROM oms.ar_invoices ai
	LEFT JOIN oms.oms_sales_orders so ON so.id = ai.sales_order_id AND so.tenant_id = ai.tenant_id
	WHERE ai.tenant_id = ? AND (so.warehouse_id = ? OR so.warehouse_id IS NULL)
	  AND ai.invoice_status NOT IN ('PAID', 'CANCELLED')
) x
GROUP BY bucket
ORDER BY MIN(CASE bucket WHEN 'Current' THEN 1 WHEN '1-30' THEN 2 WHEN '31-60' THEN 3 WHEN '61-90' THEN 4 ELSE 5 END)`, tenantID, warehouseID).Scan(&out.ARAging).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT to_char(day, 'DD Mon') AS label,
       COALESCE(SUM(ai.paid_amount), 0)::float AS value
FROM generate_series(CURRENT_DATE - INTERVAL '6 days', CURRENT_DATE, INTERVAL '1 day') AS day
LEFT JOIN oms.ar_invoices ai
  ON ai.paid_at::date = day::date
 AND ai.tenant_id = ?
LEFT JOIN oms.oms_sales_orders so ON so.id = ai.sales_order_id AND so.tenant_id = ai.tenant_id
WHERE ai.id IS NULL OR (so.warehouse_id = ? OR so.warehouse_id IS NULL)
GROUP BY day
ORDER BY day`, tenantID, warehouseID).Scan(&out.CollectionTrend).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *DashboardRepository) replenishmentFallback(ctx context.Context, tenantID, warehouseID uuid.UUID) (*dashboardDomain.ReplenishmentSummary, error) {
	out := &dashboardDomain.ReplenishmentSummary{GeneratedAt: time.Now().UTC()}
	var row struct {
		OpenTasks           int
		CriticalTasks       int
		ReserveBinShortages int
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(*) FILTER (WHERE replenishment_status IN (0, 1, 2))::int AS open_tasks,
       COUNT(*) FILTER (WHERE replenishment_status IN (0, 1, 2) AND (priority <= 1 OR COALESCE(shortage_qty, 0) > 0 OR exception_code IS NOT NULL))::int AS critical_tasks,
       COUNT(*) FILTER (WHERE COALESCE(shortage_qty, 0) > 0)::int AS reserve_bin_shortages
FROM wms.wms_replenishments
WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&row).Error; err != nil {
		return nil, err
	}
	out.OpenTasks = row.OpenTasks
	out.CriticalTasks = row.CriticalTasks
	out.ReserveBinShortages = row.ReserveBinShortages
	if err := r.db.WithContext(ctx).Raw(`
SELECT CASE replenishment_status
         WHEN 0 THEN 'DRAFT' WHEN 1 THEN 'OPEN' WHEN 2 THEN 'IN_PROGRESS'
         WHEN 3 THEN 'COMPLETED' WHEN 4 THEN 'CANCELLED' WHEN 5 THEN 'FAILED'
         ELSE 'UNKNOWN'
       END AS status,
       COUNT(*)::int AS count,
       COALESCE(SUM(qty), 0) AS qty
FROM wms.wms_replenishments
WHERE tenant_id = ? AND warehouse_id = ?
GROUP BY replenishment_status
ORDER BY replenishment_status`, tenantID, warehouseID).Scan(&out.Workload).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *DashboardRepository) activityFallback(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]dashboardDomain.ActivityFeedItem, error) {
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
FROM (
	SELECT s.id,
	       'ShipmentUpdated' AS event_type,
	       s.shipment_no AS title,
	       'Shipment status ' || s.shipment_status::text AS description,
	       CASE WHEN s.shipment_status IN (6, 7) THEN 'success' ELSE 'info' END AS severity,
	       COALESCE(s.delivered_at, s.in_transit_at, s.departure_time, s.created_at) AS occurred_at,
	       jsonb_build_object('module', 'shipping', 'status', s.shipment_status)::jsonb AS metadata
	FROM wms.wms_shipments s
	WHERE s.tenant_id = ? AND s.warehouse_id = ?
	UNION ALL
	SELECT so.id,
	       'SalesOrderUpdated' AS event_type,
	       so.order_no AS title,
	       'Sales order status ' || so.order_status::text AS description,
	       CASE WHEN so.order_status IN (9, 13) THEN 'success' WHEN so.order_status IN (10, 11, 15) THEN 'warning' ELSE 'info' END AS severity,
	       so.created_at AS occurred_at,
	       jsonb_build_object('module', 'sales_order', 'status', so.order_status)::jsonb AS metadata
	FROM oms.oms_sales_orders so
	WHERE so.tenant_id = ? AND (so.warehouse_id = ? OR so.warehouse_id IS NULL)
	UNION ALL
	SELECT po.id,
	       'PurchaseOrderUpdated' AS event_type,
	       po.po_no AS title,
	       'Purchase order status ' || po.po_status::text AS description,
	       CASE WHEN po.po_status = 4 THEN 'success' WHEN po.po_status = 5 THEN 'warning' ELSE 'info' END AS severity,
	       po.created_at AS occurred_at,
	       jsonb_build_object('module', 'purchase_order', 'status', po.po_status)::jsonb AS metadata
	FROM oms.oms_purchase_orders po
	WHERE po.tenant_id = ? AND (po.warehouse_id = ? OR po.warehouse_id IS NULL)
) events
ORDER BY occurred_at DESC
LIMIT ?`, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, limit).Scan(&rows).Error; err != nil {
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
