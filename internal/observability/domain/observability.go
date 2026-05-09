// Package domain contains the observability domain models.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// DeadLetterQueue stores unprocessable messages for manual inspection.
// Table: observability.obs_dead_letter_queue
type DeadLetterQueue struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SourceSystem string    `gorm:"type:varchar(50)"`
	Payload      []byte    `gorm:"type:jsonb"`
	ErrorMessage string    `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (DeadLetterQueue) TableName() string { return "observability.obs_dead_letter_queue" }

// WorkerHeartbeat tracks the liveness of background workers.
// Table: observability.obs_worker_heartbeat
type WorkerHeartbeat struct {
	WorkerName    string    `gorm:"type:varchar(100);primaryKey"`
	LastHeartbeat time.Time `gorm:"type:timestamptz;not null"`
	WorkerStatus  int16     `gorm:"type:smallint;not null"`
}

func (WorkerHeartbeat) TableName() string { return "observability.obs_worker_heartbeat" }

// SchedulerHistory records background scheduler execution logs.
// Table: observability.obs_scheduler_history
type SchedulerHistory struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SchedulerName   string     `gorm:"type:varchar(100)"`
	ExecutionStatus *int16     `gorm:"type:smallint"`
	ExecutionLog    string     `gorm:"type:text"`
	StartedAt       *time.Time `gorm:"type:timestamptz"`
	FinishedAt      *time.Time `gorm:"type:timestamptz"`
}

func (SchedulerHistory) TableName() string { return "observability.obs_scheduler_history" }
