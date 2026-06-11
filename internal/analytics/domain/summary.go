package domain

import (
	"time"

	"github.com/google/uuid"
)

type AnalyticsQuery struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	DateFrom        time.Time
	DateTo          time.Time
	Timezone        string
	DailyCutoffTime string
	Limit           int
}

type AgingBucketSummary struct {
	Qty0To30Days  float64 `json:"qty_0_to_30_days"`
	Qty31To60Days float64 `json:"qty_31_to_60_days"`
	Qty61To90Days float64 `json:"qty_61_to_90_days"`
	QtyOver90Days float64 `json:"qty_over_90_days"`
	TotalQty      float64 `json:"total_qty"`
}

type InventoryAgingBySKU struct {
	ProductID    uuid.UUID `json:"product_id"`
	ProductCode  string    `json:"product_code"`
	ProductName  string    `json:"product_name"`
	CategoryCode string    `json:"category_code"`
	AgingBucketSummary
}

type InventoryAgingByCategory struct {
	CategoryCode string `json:"category_code"`
	AgingBucketSummary
}

type InventoryAgingByBin struct {
	BinID   uuid.UUID `json:"bin_id"`
	BinCode string    `json:"bin_code"`
	AgingBucketSummary
}

type SlowMovingStock struct {
	ProductID     uuid.UUID `json:"product_id"`
	ProductCode   string    `json:"product_code"`
	ProductName   string    `json:"product_name"`
	CategoryCode  string    `json:"category_code"`
	QtyOver90Days float64   `json:"qty_over_90_days"`
}

type InventoryAgingSummary struct {
	AsOfDate        time.Time                  `json:"as_of_date"`
	Total           AgingBucketSummary         `json:"total"`
	BySKU           []InventoryAgingBySKU      `json:"by_sku"`
	ByCategory      []InventoryAgingByCategory `json:"by_category"`
	ByBin           []InventoryAgingByBin      `json:"by_bin"`
	SlowMovingStock []SlowMovingStock          `json:"slow_moving_stock"`
}

type WorkerRoleProductivity struct {
	UserID          uuid.UUID `json:"user_id"`
	Role            string    `json:"role"`
	TasksCompleted  int       `json:"tasks_completed"`
	QuantityHandled float64   `json:"quantity_handled"`
	AvgDurationSecs float64   `json:"avg_duration_secs"`
	ProductivityPct float64   `json:"productivity_pct"`
}

type TaskTypeKPI struct {
	TaskType          int16   `json:"task_type"`
	TasksAssigned     int     `json:"tasks_assigned"`
	TasksCompleted    int     `json:"tasks_completed"`
	AvgCompletionSecs float64 `json:"avg_completion_secs"`
	AccuracyPct       float64 `json:"accuracy_pct"`
	ProductivityPct   float64 `json:"productivity_pct"`
}

type WorkerProductivitySummary struct {
	DateFrom             time.Time                `json:"date_from"`
	DateTo               time.Time                `json:"date_to"`
	Timezone             string                   `json:"timezone"`
	DailyCutoffTime      string                   `json:"daily_cutoff_time"`
	TasksCompleted       int                      `json:"tasks_completed"`
	AvgTaskDurationSecs  float64                  `json:"avg_task_duration_secs"`
	TotalActiveHours     float64                  `json:"total_active_hours"`
	ProductivityPct      float64                  `json:"productivity_pct"`
	UtilizationPct       float64                  `json:"utilization_pct"`
	ReceiverProductivity []WorkerRoleProductivity `json:"receiver_productivity"`
	PickerProductivity   []WorkerRoleProductivity `json:"picker_productivity"`
	TaskKPIs             []TaskTypeKPI            `json:"task_kpis"`
}

type WarehouseDailyKPI struct {
	RecordDate         time.Time `json:"record_date"`
	ReceivingVolume    float64   `json:"receiving_volume"`
	PutawayVolume      float64   `json:"putaway_volume"`
	CrossDockVolume    float64   `json:"cross_dock_volume"`
	AvgPutawayTimeMins float64   `json:"avg_putaway_time_mins"`
	DockUtilizationPct float64   `json:"dock_utilization_pct"`
}

type WarehouseKPI struct {
	DateFrom               time.Time           `json:"date_from"`
	DateTo                 time.Time           `json:"date_to"`
	ReceivingVolume        float64             `json:"receiving_volume"`
	PutawayVolume          float64             `json:"putaway_volume"`
	CrossDockVolume        float64             `json:"cross_dock_volume"`
	AvgPutawayTimeMins     float64             `json:"avg_putaway_time_mins"`
	DockUtilizationPct     float64             `json:"dock_utilization_pct"`
	TaskCompletionTimeSecs float64             `json:"task_completion_time_secs"`
	TaskAccuracyPct        float64             `json:"task_accuracy_pct"`
	PutawayEfficiencyPct   float64             `json:"putaway_efficiency_pct"`
	PickingEfficiencyPct   float64             `json:"picking_efficiency_pct"`
	Daily                  []WarehouseDailyKPI `json:"daily"`
}
