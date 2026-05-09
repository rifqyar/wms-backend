// Package domain contains the platform scheduling domain models.
// Maps to: wms_platform → scheduler schema.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Job Status --------------------------------------------------------

type JobStatus int16

const (
	JobStatusInactive JobStatus = 0
	JobStatusActive   JobStatus = 1
	JobStatusPaused   JobStatus = 2
)

type ExecutionStatus int16

const (
	ExecutionPending  ExecutionStatus = 0
	ExecutionRunning  ExecutionStatus = 1
	ExecutionSuccess  ExecutionStatus = 2
	ExecutionFailed   ExecutionStatus = 3
)

// Job represents a scheduled background job.
// Table: scheduler.jobs
type Job struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       *uuid.UUID `gorm:"type:uuid"`
	JobName        string     `gorm:"type:varchar(100);not null"`
	CronExpression string     `gorm:"type:varchar(100)"`
	JobStatus      JobStatus  `gorm:"type:smallint;default:0"`
	LastRunAt      *time.Time `gorm:"type:timestamptz"`
	NextRunAt      *time.Time `gorm:"type:timestamptz"`
}

func (Job) TableName() string { return "scheduler.jobs" }

// JobHistory records execution logs for scheduled jobs.
// Table: scheduler.job_histories
type JobHistory struct {
	ID              uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	JobID           uuid.UUID        `gorm:"type:uuid;not null"`
	ExecutionStatus *ExecutionStatus `gorm:"type:smallint"`
	ExecutionLog    string           `gorm:"type:text"`
	StartedAt       *time.Time       `gorm:"type:timestamptz"`
	FinishedAt      *time.Time       `gorm:"type:timestamptz"`
}

func (JobHistory) TableName() string { return "scheduler.job_histories" }

// Retry tracks retry state for any referenceable entity.
// Table: scheduler.retries
type Retry struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ReferenceType string     `gorm:"type:varchar(100)"`
	ReferenceID   *uuid.UUID `gorm:"type:uuid"`
	RetryCount    int        `gorm:"default:0"`
	NextRetryAt   *time.Time `gorm:"type:timestamptz"`
}

func (Retry) TableName() string { return "scheduler.retries" }
