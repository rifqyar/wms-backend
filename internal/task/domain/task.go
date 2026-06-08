// Package domain contains the warehouse task orchestration domain model.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Task Enums --------------------------------------------------------

type TaskType int16

const (
	TaskTypePicking       TaskType = 1
	TaskTypePutaway       TaskType = 2
	TaskTypeReplenishment TaskType = 3
	TaskTypeCycleCount    TaskType = 4
	TaskTypePacking       TaskType = 5
	TaskTypeTransfer      TaskType = 6
	TaskTypeLoading       TaskType = 7
	TaskTypeQC            TaskType = 8
	TaskTypeCrossDock     TaskType = 9
	TaskTypeVAS           TaskType = 10
)

type TaskStatus int16

const (
	TaskStatusPending    TaskStatus = 0
	TaskStatusAssigned   TaskStatus = 1
	TaskStatusInProgress TaskStatus = 2
	TaskStatusCompleted  TaskStatus = 3
	TaskStatusCancelled  TaskStatus = 4
	TaskStatusFailed     TaskStatus = 5
)

// ---- Task Aggregate (task.task_tasks) ----------------------------------

// Task is the warehouse task aggregate root.
// Table: task.task_tasks
type Task struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID             uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID          uuid.UUID  `gorm:"type:uuid;not null"`
	TaskType             TaskType   `gorm:"type:smallint;not null"`
	TaskStatus           TaskStatus `gorm:"type:smallint;not null;default:0"`
	PriorityLevel        int16      `gorm:"type:smallint;default:1"`
	DynamicPriority      float64    `gorm:"type:numeric(10,2);default:0"` // Batch 15 AI Priority
	ResourceQueueID      *uuid.UUID `gorm:"type:uuid"`                    // Batch 15 Queue
	SourceDocumentType   *int16     `gorm:"type:smallint"`
	SourceDocumentID     *uuid.UUID `gorm:"type:uuid"`
	SourceBinID          *uuid.UUID `gorm:"type:uuid"`
	TargetBinID          *uuid.UUID `gorm:"type:uuid"`
	SourceZoneID         *uuid.UUID `gorm:"type:uuid"` // Batch 15 Proximity
	TargetZoneID         *uuid.UUID `gorm:"type:uuid"` // Batch 15 Proximity
	AssignedUserID       *uuid.UUID `gorm:"type:uuid"`
	AssignedDeviceID     *uuid.UUID `gorm:"type:uuid"`
	StartedAt            *time.Time `gorm:"type:timestamptz"`
	CompletedAt          *time.Time `gorm:"type:timestamptz"`
	ExpectedDurationSecs float64    `gorm:"type:numeric(10,2);default:0"`
	ActualDurationSecs   float64    `gorm:"type:numeric(10,2);default:0"`
	TravelTimeSecs       float64    `gorm:"type:numeric(10,2);default:0"`
	ProductivityPct      float64    `gorm:"type:numeric(7,2);default:0"`
	RetryCount           int        `gorm:"default:0"`
	ExtensionData        []byte     `gorm:"type:jsonb"`
	CreatedAt            time.Time  `gorm:"type:timestamptz;default:now()"`

	Assignments []TaskAssignment `gorm:"foreignKey:TaskID"`
	Histories   []TaskHistory    `gorm:"foreignKey:TaskID"`
}

func (Task) TableName() string { return "task.task_tasks" }

// Assign assigns the task to a worker.
func (t *Task) Assign(userID uuid.UUID) {
	t.AssignedUserID = &userID
	t.TaskStatus = TaskStatusAssigned
}

// Start marks the task as in progress.
func (t *Task) Start() {
	t.TaskStatus = TaskStatusInProgress
	now := time.Now().UTC()
	t.StartedAt = &now
}

// Complete marks the task as done.
func (t *Task) Complete() {
	t.TaskStatus = TaskStatusCompleted
	now := time.Now().UTC()
	t.CompletedAt = &now
}

// Fail handles task failure with retry logic.
// Returns true if the task was permanently failed (max retries exceeded).
func (t *Task) Fail(maxRetries int) bool {
	t.RetryCount++
	if t.RetryCount >= maxRetries {
		t.TaskStatus = TaskStatusFailed
		return true
	}
	// Re-queue for retry
	t.TaskStatus = TaskStatusPending
	t.AssignedUserID = nil
	t.StartedAt = nil
	return false
}

// ---- Task Assignment (task.task_assignments) ----------------------------

type TaskAssignment struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TaskID         uuid.UUID  `gorm:"type:uuid;not null"`
	AssignedUserID uuid.UUID  `gorm:"type:uuid;not null"`
	AssignedAt     time.Time  `gorm:"type:timestamptz;default:now()"`
	AcceptedAt     *time.Time `gorm:"type:timestamptz"`
	CompletedAt    *time.Time `gorm:"type:timestamptz"`
}

func (TaskAssignment) TableName() string { return "task.task_assignments" }

// ---- Task History (task.task_histories) ---------------------------------

type TaskHistory struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TaskID    uuid.UUID  `gorm:"type:uuid;not null"`
	OldStatus *int16     `gorm:"type:smallint"`
	NewStatus *int16     `gorm:"type:smallint"`
	Remarks   string     `gorm:"type:text"`
	ChangedBy *uuid.UUID `gorm:"type:uuid"`
	ChangedAt time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (TaskHistory) TableName() string { return "task.task_histories" }
