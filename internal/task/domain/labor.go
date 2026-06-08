package domain

import (
	"time"

	"github.com/google/uuid"
)

// WorkerProfile tracks a warehouse worker's skills, availability, and fatigue limits.
// Table: task.task_worker_profiles
type WorkerProfile struct {
	UserID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	TenantID           uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID  `gorm:"type:uuid;not null"`
	ZoneID             *uuid.UUID `gorm:"type:uuid"`
	CurrentZoneID      *uuid.UUID `gorm:"type:uuid"` // Batch 15 Proximity
	AssignedQueueID    *uuid.UUID `gorm:"type:uuid"` // Batch 15 Queue
	MaxConcurrentTasks int        `gorm:"type:int;not null;default:1"`
	ActiveTasks        int        `gorm:"type:int;not null;default:0"`
	SkillsBitmap       int        `gorm:"type:int;not null;default:0"` // Bitmask of capable TaskTypes
	FatigueLevel       float64    `gorm:"type:float;not null;default:0.0"`
	IsActive           bool       `gorm:"default:true"`
	LastActiveAt       time.Time  `gorm:"type:timestamptz;default:now()"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (WorkerProfile) TableName() string { return "task.task_worker_profiles" }

// LaborStandard defines engineered standard time by task type.
// Table: task.task_labor_standards
type LaborStandard struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID     uuid.UUID  `gorm:"type:uuid;not null" json:"warehouse_id"`
	TaskType        TaskType   `gorm:"type:smallint;not null" json:"task_type"`
	StandardSeconds float64    `gorm:"type:numeric(10,2);not null" json:"standard_seconds"`
	TravelSeconds   float64    `gorm:"type:numeric(10,2);not null;default:0" json:"travel_seconds"`
	EffectiveFrom   time.Time  `gorm:"type:date;not null" json:"effective_from"`
	IsActive        bool       `gorm:"not null;default:true" json:"is_active"`
	CreatedBy       *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"type:timestamptz;default:now()" json:"updated_at"`
}

func (LaborStandard) TableName() string { return "task.task_labor_standards" }

// ResourceQueue represents a queue of tasks for a specific equipment or area type.
// Table: task.task_resource_queues
type ResourceQueue struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID `gorm:"type:uuid;not null"`
	QueueName   string    `gorm:"type:varchar(100);not null"`
	IsActive    bool      `gorm:"default:true"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (ResourceQueue) TableName() string { return "task.task_resource_queues" }

// HasSkill checks if the worker is capable of performing a specific task type.
func (w *WorkerProfile) HasSkill(taskType TaskType) bool {
	// TaskType 1 means bit 0, TaskType 2 means bit 1, etc.
	bit := 1 << (taskType - 1)
	return (w.SkillsBitmap & bit) != 0
}

// CanAcceptTask checks if the worker has capacity for another task.
func (w *WorkerProfile) CanAcceptTask() bool {
	return w.IsActive && w.ActiveTasks < w.MaxConcurrentTasks
}

// WorkloadForecast represents anticipated task volume for a specific zone and date.
// Table: task.task_workload_forecasts
type WorkloadForecast struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID   uuid.UUID `gorm:"type:uuid;not null"`
	ZoneID        uuid.UUID `gorm:"type:uuid;not null"`
	ForecastDate  time.Time `gorm:"type:date;not null"`
	ExpectedTasks int       `gorm:"type:int;not null;default:0"`
	PeakHour      *int16    `gorm:"type:smallint"`
	CreatedAt     time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt     time.Time `gorm:"type:timestamptz;default:now()"`
}

func (WorkloadForecast) TableName() string { return "task.task_workload_forecasts" }
