package domain

import (
	"time"

	"github.com/google/uuid"
)

// WarehouseDailyKPI tracks high-level warehouse operational metrics per day.
// Table: projection.warehouse_daily_kpi
// PK: (tenant_id, warehouse_id, record_date)
type WarehouseDailyKPI struct {
	TenantID           uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID        uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	RecordDate         time.Time `gorm:"type:date;not null;primaryKey"`
	ReceivingVolume    float64   `gorm:"type:numeric(18,4);default:0"` // Total qty received
	PutawayVolume      float64   `gorm:"type:numeric(18,4);default:0"` // Total qty put away
	CrossDockVolume    float64   `gorm:"type:numeric(18,4);default:0"` // Total qty cross-docked
	AvgPutawayTimeMins float64   `gorm:"type:numeric(10,2);default:0"` // Avg time from receiving to putaway
	DockUtilizationPct float64   `gorm:"type:numeric(5,2);default:0"`  // Dock utilization percentage
	UpdatedAt          time.Time `gorm:"type:timestamptz;default:now()"`
}

func (WarehouseDailyKPI) TableName() string { return "projection.warehouse_daily_kpi" }

// WorkerDailyProductivity tracks task performance per worker.
// Table: projection.worker_daily_productivity
// PK: (tenant_id, warehouse_id, user_id, record_date)
type WorkerDailyProductivity struct {
	TenantID             uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID          uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	UserID               uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	RecordDate           time.Time `gorm:"type:date;not null;primaryKey"`
	TasksCompleted       int       `gorm:"type:int;default:0"`
	AvgTaskDurationSecs  float64   `gorm:"type:numeric(10,2);default:0"`
	TotalActiveHours     float64   `gorm:"type:numeric(10,2);default:0"`
	ExpectedDurationSecs float64   `gorm:"type:numeric(12,2);default:0"`
	ActualDurationSecs   float64   `gorm:"type:numeric(12,2);default:0"`
	TravelTimeSecs       float64   `gorm:"type:numeric(12,2);default:0"`
	ProductivityPct      float64   `gorm:"type:numeric(7,2);default:0"`
	UtilizationPct       float64   `gorm:"type:numeric(7,2);default:0"`
	UpdatedAt            time.Time `gorm:"type:timestamptz;default:now()"`
}

func (WorkerDailyProductivity) TableName() string { return "projection.worker_daily_productivity" }

// SupplierPerformance tracks metrics regarding inbound deliveries.
// Table: projection.supplier_performance
// PK: (tenant_id, supplier_id)
type SupplierPerformance struct {
	TenantID           uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	SupplierID         uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	TotalDeliveries    int       `gorm:"type:int;default:0"`
	OnTimeDeliveries   int       `gorm:"type:int;default:0"`
	TotalItemsReceived float64   `gorm:"type:numeric(18,4);default:0"`
	TotalItemsRejected float64   `gorm:"type:numeric(18,4);default:0"`
	QCRejectionRatePct float64   `gorm:"type:numeric(5,2);default:0"`
	UpdatedAt          time.Time `gorm:"type:timestamptz;default:now()"`
}

func (SupplierPerformance) TableName() string { return "projection.supplier_performance" }

// BinHeatmap tracks movement frequency to identify hot/cold zones.
// Table: projection.bin_heatmap
// PK: (tenant_id, warehouse_id, bin_id)
type BinHeatmap struct {
	TenantID         uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID      uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	BinID            uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	TotalPicks       int       `gorm:"type:int;default:0"`
	TotalPutaways    int       `gorm:"type:int;default:0"`
	LastActivityDate time.Time `gorm:"type:timestamptz"`
	HeatScore        float64   `gorm:"type:numeric(10,2);default:0"` // Computed metric
	UpdatedAt        time.Time `gorm:"type:timestamptz;default:now()"`
}

func (BinHeatmap) TableName() string { return "projection.bin_heatmap" }

// ProductABCAnalysis ranks products by movement frequency.
// Table: projection.product_abc_analysis
// PK: (tenant_id, warehouse_id, product_id)
type ProductABCAnalysis struct {
	TenantID          uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID       uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	ProductID         uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	MovementFrequency int       `gorm:"type:int;default:0"`
	VolumeTurnover    float64   `gorm:"type:numeric(18,4);default:0"`
	CategoryClass     string    `gorm:"type:varchar(1);not null;default:'C'"` // A, B, or C
	CalculatedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (ProductABCAnalysis) TableName() string { return "projection.product_abc_analysis" }

// InventoryAging tracks stock based on time spent in the warehouse.
// Table: projection.inventory_aging
// PK: (tenant_id, warehouse_id, product_id)
type InventoryAging struct {
	TenantID      uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	WarehouseID   uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	ProductID     uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	Qty0To30Days  float64   `gorm:"type:numeric(18,4);default:0"`
	Qty31To60Days float64   `gorm:"type:numeric(18,4);default:0"`
	Qty61To90Days float64   `gorm:"type:numeric(18,4);default:0"`
	QtyOver90Days float64   `gorm:"type:numeric(18,4);default:0"`
	CalculatedAt  time.Time `gorm:"type:timestamptz;default:now()"`
}

func (InventoryAging) TableName() string { return "projection.inventory_aging" }
