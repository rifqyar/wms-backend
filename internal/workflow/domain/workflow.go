// Package domain contains the configurable workflow engine domain model.
// Workflows are data-driven state machines — no hardcoded business logic.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowDefinition defines a state machine for a business process.
// Table: workflow.workflow_definitions
type WorkflowDefinition struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null"`
	WorkflowCode string    `gorm:"type:varchar(50);not null"`
	WorkflowName string    `gorm:"type:varchar(100);not null"`
	ModuleCode   string    `gorm:"type:varchar(50)"`
	CreatedAt    time.Time `gorm:"type:timestamptz;default:now()"`

	Transitions []WorkflowTransition `gorm:"foreignKey:WorkflowID"`
}

func (WorkflowDefinition) TableName() string { return "workflow.workflow_definitions" }

// CanTransition checks if a transition from fromStatus to toStatus is valid.
func (w *WorkflowDefinition) CanTransition(fromStatus, toStatus int16) bool {
	for _, t := range w.Transitions {
		if t.FromStatus == fromStatus && t.ToStatus == toStatus {
			return true
		}
	}
	return false
}

// WorkflowTransition defines a valid state transition within a workflow.
// Table: workflow.workflow_transitions
type WorkflowTransition struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WorkflowID     uuid.UUID `gorm:"type:uuid;not null"`
	FromStatus     int16     `gorm:"type:smallint;not null"`
	ToStatus       int16     `gorm:"type:smallint;not null"`
	TransitionRule []byte    `gorm:"type:jsonb"`
}

func (WorkflowTransition) TableName() string { return "workflow.workflow_transitions" }
