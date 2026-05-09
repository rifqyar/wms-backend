// Package domain contains the warehouse task orchestration domain model.
package domain

import (
	"time"

	"github.com/rifqyar/wms-backend/internal/shared"
)

// TaskType categorizes warehouse tasks.
type TaskType string

const (
	TaskTypePicking      TaskType = "picking"
	TaskTypePutaway      TaskType = "putaway"
	TaskTypeReplenishment TaskType = "replenishment"
	TaskTypeCycleCount   TaskType = "cycle_count"
	TaskTypePacking      TaskType = "packing"
	TaskTypeTransfer     TaskType = "transfer"
	TaskTypeLoading      TaskType = "loading"
)

// TaskStatus represents the lifecycle of a warehouse task.
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusAssigned   TaskStatus = "assigned"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusFailed     TaskStatus = "failed"
)

// TaskPriority determines processing order in the priority queue.
type TaskPriority int

const (
	PriorityUrgent  TaskPriority = 1
	PriorityHigh    TaskPriority = 2
	PriorityNormal  TaskPriority = 3
	PriorityLow     TaskPriority = 4
)

// Task is the warehouse task aggregate root.
type Task struct {
	shared.BaseAggregate

	TaskNumber    string       `gorm:"type:varchar(50);uniqueIndex:uix_tenant_task_no"`
	TaskType      TaskType     `gorm:"type:varchar(30);not null;index"`
	Status        TaskStatus   `gorm:"type:varchar(20);default:'pending';index"`
	Priority      TaskPriority `gorm:"default:3;index"`
	AssignedTo    shared.UserID `gorm:"type:uuid;index"`
	AssignedAt    *time.Time
	StartedAt     *time.Time
	CompletedAt   *time.Time
	DueAt         *time.Time

	// References to the originating entity.
	ReferenceType string `gorm:"type:varchar(50)"` // "order", "inbound"
	ReferenceID   string `gorm:"type:uuid;index"`

	// Source and destination locations.
	FromLocationID string `gorm:"type:uuid"`
	ToLocationID   string `gorm:"type:uuid"`

	// Quantities.
	RequiredQty  float64 `gorm:"type:decimal(18,6)"`
	CompletedQty float64 `gorm:"type:decimal(18,6);default:0"`
	SKU          string  `gorm:"type:varchar(100)"`
	UOM          string  `gorm:"type:varchar(20)"`
	LotNumber    string  `gorm:"type:varchar(100)"`

	Instructions string `gorm:"type:text"`
	Notes        string `gorm:"type:text"`
}

// TableName sets the GORM table name.
func (Task) TableName() string { return "wms_tasks" }

// Assign assigns the task to a worker.
func (t *Task) Assign(userID shared.UserID) {
	t.AssignedTo = userID
	t.Status = TaskStatusAssigned
	now := time.Now().UTC()
	t.AssignedAt = &now
	t.BumpVersion()
}

// Start marks the task as in progress.
func (t *Task) Start() {
	t.Status = TaskStatusInProgress
	now := time.Now().UTC()
	t.StartedAt = &now
	t.BumpVersion()
}

// Complete marks the task as done with the actual completed quantity.
func (t *Task) Complete(completedQty float64) {
	t.CompletedQty = completedQty
	t.Status = TaskStatusCompleted
	now := time.Now().UTC()
	t.CompletedAt = &now
	t.BumpVersion()
}

// Cancel marks the task as cancelled.
func (t *Task) Cancel() {
	t.Status = TaskStatusCancelled
	t.BumpVersion()
}

// IsOverdue returns true if the task is past its due date.
func (t *Task) IsOverdue() bool {
	if t.DueAt == nil {
		return false
	}
	return time.Now().UTC().After(*t.DueAt) && t.Status != TaskStatusCompleted
}
