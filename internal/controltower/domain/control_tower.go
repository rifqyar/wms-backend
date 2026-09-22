package domain

import "time"

type Summary struct {
	WarehouseHealth WarehouseHealth  `json:"warehouse_health"`
	SLA             SLAOverview      `json:"sla"`
	Shipments       ShipmentTower    `json:"shipments"`
	Inventory       InventoryHealth  `json:"inventory"`
	Backorders      BackorderMonitor `json:"backorders"`
	Productivity    Productivity     `json:"productivity"`
	SystemHealth    SystemHealth     `json:"system_health"`
	GeneratedAt     time.Time        `json:"generated_at"`
}

type WarehouseHealth struct {
	OpenInbound      int       `json:"open_inbound"`
	OpenOutbound     int       `json:"open_outbound"`
	ActiveWaves      int       `json:"active_waves"`
	ActivePickings   int       `json:"active_pickings"`
	ActivePackings   int       `json:"active_packings"`
	PendingShipments int       `json:"pending_shipments"`
	TodayInbound     int       `json:"today_inbound"`
	TodayOutbound    int       `json:"today_outbound"`
	TodayShipments   int       `json:"today_shipments"`
	TodayRevenue     float64   `json:"today_revenue"`
	GeneratedAt      time.Time `json:"generated_at"`
}

type SLAOverview struct {
	Total       int       `json:"total"`
	Warning     int       `json:"warning"`
	BreachRisk  int       `json:"breach_risk"`
	Breached    int       `json:"breached"`
	Items       []SLAItem `json:"items"`
	GeneratedAt time.Time `json:"generated_at"`
}

type SLAItem struct {
	SalesOrderID  string    `json:"sales_order_id"`
	SONumber      string    `json:"so_number"`
	Customer      string    `json:"customer"`
	Priority      string    `json:"priority"`
	SLADeadline   time.Time `json:"sla_deadline"`
	RemainingTime string    `json:"remaining_time"`
	CurrentStage  string    `json:"current_stage"`
	Status        string    `json:"status"`
	Severity      string    `json:"severity"`
}

type ShipmentTower struct {
	ReadyToShip     int            `json:"ready_to_ship"`
	DelayedShipment int            `json:"delayed_shipment"`
	InTransit       int            `json:"in_transit"`
	DeliveryFailed  int            `json:"delivery_failed"`
	DeliveredToday  int            `json:"delivered_today"`
	Pipeline        []PipelineStep `json:"pipeline"`
	GeneratedAt     time.Time      `json:"generated_at"`
}

type PipelineStep struct {
	Stage string  `json:"stage"`
	Count int     `json:"count"`
	Value float64 `json:"value,omitempty"`
}

type InventoryHealth struct {
	LowStock            int       `json:"low_stock"`
	CriticalStock       int       `json:"critical_stock"`
	NegativeInventory   int       `json:"negative_inventory"`
	QuarantineInventory float64   `json:"quarantine_inventory"`
	ExpiringInventory   int       `json:"expiring_inventory"`
	GeneratedAt         time.Time `json:"generated_at"`
}

type BackorderMonitor struct {
	OpenBackorders    int       `json:"open_backorders"`
	BackorderQty      float64   `json:"backorder_qty"`
	BackorderValue    float64   `json:"backorder_value"`
	TopBackorderedSKU string    `json:"top_backordered_sku"`
	GeneratedAt       time.Time `json:"generated_at"`
}

type Productivity struct {
	TopPickers     []WorkerPerformance `json:"top_pickers"`
	TopPackers     []WorkerPerformance `json:"top_packers"`
	TopReceivers   []WorkerPerformance `json:"top_receivers"`
	ActiveTasks    int                 `json:"active_tasks"`
	CompletedTasks int                 `json:"completed_tasks"`
	GeneratedAt    time.Time           `json:"generated_at"`
}

type WorkerPerformance struct {
	UserID          string  `json:"user_id"`
	WorkerName      string  `json:"worker_name"`
	Role            string  `json:"role"`
	CompletedTasks  int     `json:"completed_tasks"`
	ProductivityPct float64 `json:"productivity_pct"`
}

type SystemHealth struct {
	WorkerHeartbeat    []map[string]any `json:"worker_heartbeat"`
	OutboxQueue        int              `json:"outbox_queue"`
	DLQQueue           int              `json:"dlq_queue"`
	FailedJobs         int              `json:"failed_jobs"`
	EventProcessingLag int              `json:"event_processing_lag"`
	PlatformHealth     string           `json:"platform_health"`
	ERPSync            ERPSyncHealth    `json:"erp_sync"`
	GeneratedAt        time.Time        `json:"generated_at"`
}

type ERPSyncHealth struct {
	Enabled              bool       `json:"enabled"`
	Status               string     `json:"status"`
	FailedSyncCount      int        `json:"failed_sync_count"`
	LastSuccessfulSync   *time.Time `json:"last_successful_sync,omitempty"`
	QueueBacklog         int        `json:"queue_backlog"`
	RetryCount           int        `json:"retry_count"`
	UnresolvedErrorCount int        `json:"unresolved_error_count"`
	GeneratedAt          time.Time  `json:"generated_at"`
}
