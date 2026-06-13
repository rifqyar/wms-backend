package domain

import (
	"time"

	"github.com/google/uuid"
)

// WarehouseDailyKPI tracks high-level warehouse operational metrics per day.
// Table: projection.warehouse_daily_kpi
// PK: (tenant_id, warehouse_id, record_date)
type WarehouseDailyKPI struct {
	TenantID           uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"tenant_id"`
	WarehouseID        uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"warehouse_id"`
	RecordDate         time.Time `gorm:"type:date;not null;primaryKey"  json:"record_date"`
	ReceivingVolume    float64   `gorm:"type:numeric(18,4);default:0"  json:"receiving_volume"`
	PutawayVolume      float64   `gorm:"type:numeric(18,4);default:0"  json:"putaway_volume"`
	CrossDockVolume    float64   `gorm:"type:numeric(18,4);default:0"  json:"cross_dock_volume"`
	AvgPutawayTimeMins float64   `gorm:"type:numeric(10,2);default:0" json:"avg_putaway_time_mins"`
	DockUtilizationPct float64   `gorm:"type:numeric(5,2);default:0"   json:"dock_utilization_pct"`
	UpdatedAt          time.Time `gorm:"type:timestamptz;default:now()"  json:"updated_at"`
}

func (WarehouseDailyKPI) TableName() string { return "projection.warehouse_daily_kpi" }

// WorkerDailyProductivity tracks task performance per worker.
// Table: projection.worker_daily_productivity
// PK: (tenant_id, warehouse_id, user_id, record_date)
type WorkerDailyProductivity struct {
	TenantID             uuid.UUID `gorm:"type:uuid;not null;primaryKey"       json:"tenant_id"`
	WarehouseID          uuid.UUID `gorm:"type:uuid;not null;primaryKey"       json:"warehouse_id"`
	UserID               uuid.UUID `gorm:"type:uuid;not null;primaryKey"       json:"user_id"`
	RecordDate           time.Time `gorm:"type:date;not null;primaryKey"      json:"record_date"`
	TasksCompleted       int       `gorm:"type:int;default:0"                  json:"tasks_completed"`
	AvgTaskDurationSecs  float64   `gorm:"type:numeric(10,2);default:0"       json:"avg_task_duration_secs"`
	TotalActiveHours     float64   `gorm:"type:numeric(10,2);default:0"       json:"total_active_hours"`
	ExpectedDurationSecs float64   `gorm:"type:numeric(12,2);default:0"       json:"expected_duration_secs"`
	ActualDurationSecs   float64   `gorm:"type:numeric(12,2);default:0"       json:"actual_duration_secs"`
	TravelTimeSecs       float64   `gorm:"type:numeric(12,2);default:0"       json:"travel_time_secs"`
	ProductivityPct      float64   `gorm:"type:numeric(7,2);default:0"        json:"productivity_pct"`
	UtilizationPct       float64   `gorm:"type:numeric(7,2);default:0"        json:"utilization_pct"`
	UpdatedAt            time.Time `gorm:"type:timestamptz;default:now()"     json:"updated_at"`
}

func (WorkerDailyProductivity) TableName() string { return "projection.worker_daily_productivity" }

// SupplierPerformance tracks metrics regarding inbound deliveries.
// Table: projection.supplier_performance
// PK: (tenant_id, supplier_id)
type SupplierPerformance struct {
	TenantID           uuid.UUID `gorm:"type:uuid;not null;primaryKey" json:"tenant_id"`
	SupplierID         uuid.UUID `gorm:"type:uuid;not null;primaryKey" json:"supplier_id"`
	TotalDeliveries    int       `gorm:"type:int;default:0"             json:"total_deliveries"`
	OnTimeDeliveries   int       `gorm:"type:int;default:0"             json:"on_time_deliveries"`
	TotalItemsReceived float64   `gorm:"type:numeric(18,4);default:0"   json:"total_items_received"`
	TotalItemsRejected float64   `gorm:"type:numeric(18,4);default:0"  json:"total_items_rejected"`
	QCRejectionRatePct float64   `gorm:"type:numeric(5,2);default:0"   json:"qc_rejection_rate_pct"`
	UpdatedAt          time.Time `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (SupplierPerformance) TableName() string { return "projection.supplier_performance" }

// BinHeatmap tracks movement frequency to identify hot/cold zones.
// Table: projection.bin_heatmap
// PK: (tenant_id, warehouse_id, bin_id)
type BinHeatmap struct {
	TenantID         uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"tenant_id"`
	WarehouseID      uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"warehouse_id"`
	BinID            uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"bin_id"`
	TotalPicks       int       `gorm:"type:int;default:0"             json:"total_picks"`
	TotalPutaways    int       `gorm:"type:int;default:0"             json:"total_putaways"`
	LastActivityDate time.Time `gorm:"type:timestamptz"               json:"last_activity_date"`
	HeatScore        float64   `gorm:"type:numeric(10,2);default:0"   json:"heat_score"`
	UpdatedAt        time.Time `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (BinHeatmap) TableName() string { return "projection.bin_heatmap" }

// ProductABCAnalysis ranks products by movement frequency.
// Table: projection.product_abc_analysis
// PK: (tenant_id, warehouse_id, product_id)
type ProductABCAnalysis struct {
	TenantID          uuid.UUID `gorm:"type:uuid;not null;primaryKey"    json:"tenant_id"`
	WarehouseID       uuid.UUID `gorm:"type:uuid;not null;primaryKey"    json:"warehouse_id"`
	ProductID         uuid.UUID `gorm:"type:uuid;not null;primaryKey"    json:"product_id"`
	MovementFrequency int       `gorm:"type:int;default:0"                json:"movement_frequency"`
	VolumeTurnover    float64   `gorm:"type:numeric(18,4);default:0"     json:"volume_turnover"`
	CategoryClass     string    `gorm:"type:varchar(1);not null;default:'C'" json:"category_class"`
	CalculatedAt      time.Time `gorm:"type:timestamptz;default:now()"   json:"calculated_at"`
}

func (ProductABCAnalysis) TableName() string { return "projection.product_abc_analysis" }

// InventoryAging tracks stock based on time spent in the warehouse.
// Table: projection.inventory_aging
// PK: (tenant_id, warehouse_id, product_id)
type InventoryAging struct {
	TenantID      uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"tenant_id"`
	WarehouseID   uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"warehouse_id"`
	ProductID     uuid.UUID `gorm:"type:uuid;not null;primaryKey"  json:"product_id"`
	Qty0To30Days  float64   `gorm:"type:numeric(18,4);default:0"    json:"qty_0_to_30_days"`
	Qty31To60Days float64   `gorm:"type:numeric(18,4);default:0"    json:"qty_31_to_60_days"`
	Qty61To90Days float64   `gorm:"type:numeric(18,4);default:0"   json:"qty_61_to_90_days"`
	QtyOver90Days float64   `gorm:"type:numeric(18,4);default:0"    json:"qty_over_90_days"`
	CalculatedAt  time.Time `gorm:"type:timestamptz;default:now()"  json:"calculated_at"`
}

func (InventoryAging) TableName() string { return "projection.inventory_aging" }