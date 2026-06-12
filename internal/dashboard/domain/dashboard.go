package domain

import (
	"time"

	"github.com/google/uuid"
)

type Metric struct {
	Key            string  `json:"key"`
	Label          string  `json:"label"`
	Value          float64 `json:"value"`
	Unit           string  `json:"unit"`
	TrendPct       float64 `json:"trend_pct"`
	PreviousValue  float64 `json:"previous_value"`
	DrilldownRoute string  `json:"drilldown_route"`
}

type StatusCount struct {
	Status string  `json:"status"`
	Count  int     `json:"count"`
	Qty    float64 `json:"qty,omitempty"`
	Value  float64 `json:"value,omitempty"`
}

type TrendPoint struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Qty   float64 `json:"qty,omitempty"`
}

type DashboardSummary struct {
	KPIs            []Metric           `json:"kpis"`
	WarehouseHealth map[string]float64 `json:"warehouse_health"`
	OrderHealth     map[string]float64 `json:"order_health"`
	PlatformHealth  map[string]float64 `json:"platform_health"`
	GeneratedAt     time.Time          `json:"generated_at"`
}

type InventorySummary struct {
	TotalSKU        int           `json:"total_sku"`
	AvailableQty    float64       `json:"available_qty"`
	AllocatedQty    float64       `json:"allocated_qty"`
	QuarantineQty   float64       `json:"quarantine_qty"`
	ExpiringSoon    int           `json:"expiring_soon"`
	LowStockItems   int           `json:"low_stock_items"`
	DeadStock       int           `json:"dead_stock"`
	InventoryValue  float64       `json:"inventory_value"`
	StatusBreakdown []StatusCount `json:"status_breakdown"`
	Trend           []TrendPoint  `json:"trend"`
	Aging           []TrendPoint  `json:"aging"`
	GeneratedAt     time.Time     `json:"generated_at"`
}

type FulfillmentSummary struct {
	Inbound            []StatusCount `json:"inbound"`
	Outbound           []StatusCount `json:"outbound"`
	SalesOrders        []StatusCount `json:"sales_orders"`
	PurchaseOrders     []StatusCount `json:"purchase_orders"`
	FulfillmentTrend   []TrendPoint  `json:"fulfillment_trend"`
	OrderAging         []TrendPoint  `json:"order_aging"`
	OpenSalesOrders    int           `json:"open_sales_orders"`
	OpenPurchaseOrders int           `json:"open_purchase_orders"`
	FillRate           float64       `json:"fill_rate"`
	SLACompliance      float64       `json:"sla_compliance"`
	Backorders         int           `json:"backorders"`
	BackorderQty       float64       `json:"backorder_qty"`
	BackorderValue     float64       `json:"backorder_value"`
	TopBackorderedSKU  string        `json:"top_backordered_sku"`
	GeneratedAt        time.Time     `json:"generated_at"`
}

type ShipmentSummary struct {
	Pipeline        []StatusCount `json:"pipeline"`
	ReadyToDispatch int           `json:"ready_to_dispatch"`
	Departed        int           `json:"departed"`
	InTransit       int           `json:"in_transit"`
	Delivered       int           `json:"delivered"`
	Delayed         int           `json:"delayed"`
	GeneratedAt     time.Time     `json:"generated_at"`
}

type BillingSummary struct {
	OpenInvoices    int           `json:"open_invoices"`
	DueToday        int           `json:"due_today"`
	OverdueInvoices int           `json:"overdue_invoices"`
	TotalReceivable float64       `json:"total_receivable"`
	Paid            int           `json:"paid"`
	RevenueToday    float64       `json:"revenue_today"`
	InvoiceSummary  []StatusCount `json:"invoice_summary"`
	ARAging         []TrendPoint  `json:"ar_aging"`
	CollectionTrend []TrendPoint  `json:"collection_trend"`
	GeneratedAt     time.Time     `json:"generated_at"`
}

type ReplenishmentSummary struct {
	OpenTasks           int           `json:"open_tasks"`
	CriticalTasks       int           `json:"critical_tasks"`
	ReserveBinShortages int           `json:"reserve_bin_shortages"`
	Workload            []StatusCount `json:"workload"`
	GeneratedAt         time.Time     `json:"generated_at"`
}

type WorkerProductivity struct {
	UserID         uuid.UUID `json:"user_id"`
	WorkerName     string    `json:"worker_name"`
	Role           string    `json:"role"`
	TasksCompleted int       `json:"tasks_completed"`
	PicksPerHour   float64   `json:"picks_per_hour"`
	LinesPerHour   float64   `json:"lines_per_hour"`
	GeneratedAt    time.Time `json:"generated_at"`
}

type SystemHealth struct {
	WorkerHeartbeat []map[string]any `json:"worker_heartbeat"`
	OutboxQueue     int              `json:"outbox_queue"`
	DLQQueue        int              `json:"dlq_queue"`
	FailedJobs      int              `json:"failed_jobs"`
	EventThroughput int              `json:"event_throughput"`
	PlatformHealth  string           `json:"platform_health"`
	GeneratedAt     time.Time        `json:"generated_at"`
}

type ActivityFeedItem struct {
	ID          uuid.UUID      `json:"id"`
	EventType   string         `json:"event_type"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Severity    string         `json:"severity"`
	OccurredAt  time.Time      `json:"occurred_at"`
	Metadata    map[string]any `json:"metadata"`
}
