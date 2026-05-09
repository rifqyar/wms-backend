// Package domain contains the configurable workflow engine domain model.
// Workflows are data-driven state machines — no hardcoded business logic.
package domain

import (
	"encoding/json"
	"time"

	"github.com/rifqyar/wms-backend/internal/shared"
)

// WorkflowStatus represents the execution state of a workflow instance.
type WorkflowStatus string

const (
	WorkflowActive    WorkflowStatus = "active"
	WorkflowInactive  WorkflowStatus = "inactive"
	WorkflowDeprecated WorkflowStatus = "deprecated"
)

// WorkflowDefinition is the schema for a configurable business workflow.
// It defines all states and valid transitions for a business process.
type WorkflowDefinition struct {
	shared.BaseAggregate

	Code        string         `gorm:"type:varchar(100);uniqueIndex:uix_tenant_workflow_code"`
	Name        string         `gorm:"type:varchar(255);not null"`
	Description string         `gorm:"type:text"`
	Module      string         `gorm:"type:varchar(50);not null"` // "order", "inbound", "task"
	Status      WorkflowStatus `gorm:"type:varchar(20);default:'active'"`
	InitialState string        `gorm:"type:varchar(100);not null"`
	States      []byte         `gorm:"type:jsonb"` // []StateDefinition
	Transitions []byte         `gorm:"type:jsonb"` // []TransitionDefinition
	Version     int            `gorm:"default:1"`
}

// TableName sets the GORM table name.
func (WorkflowDefinition) TableName() string { return "workflow_definitions" }

// StateDefinition defines a single state in the workflow.
type StateDefinition struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	IsFinal     bool     `json:"is_final"`
	IsInitial   bool     `json:"is_initial"`
	RequiredFields []string `json:"required_fields,omitempty"`
}

// TransitionDefinition defines a valid state transition.
type TransitionDefinition struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	FromState   string   `json:"from_state"`
	ToState     string   `json:"to_state"`
	Roles       []string `json:"roles,omitempty"`       // Required roles to execute
	Conditions  []string `json:"conditions,omitempty"`  // Rule codes to evaluate
	RequiresApproval bool `json:"requires_approval"`
}

// GetTransitions parses the JSON transitions back into typed structs.
func (w *WorkflowDefinition) GetTransitions() ([]TransitionDefinition, error) {
	var transitions []TransitionDefinition
	if err := json.Unmarshal(w.Transitions, &transitions); err != nil {
		return nil, err
	}
	return transitions, nil
}

// CanTransition returns true if transitioning from fromState to toState is valid.
func (w *WorkflowDefinition) CanTransition(fromState, transitionCode string) bool {
	transitions, err := w.GetTransitions()
	if err != nil {
		return false
	}
	for _, t := range transitions {
		if t.FromState == fromState && t.Code == transitionCode {
			return true
		}
	}
	return false
}

// WorkflowInstance tracks the execution of a workflow for a specific entity.
type WorkflowInstance struct {
	shared.BaseAggregate

	DefinitionID  string         `gorm:"type:uuid;not null;index"`
	EntityType    string         `gorm:"type:varchar(50);not null"` // "order", "inbound"
	EntityID      string         `gorm:"type:uuid;not null;index"`
	CurrentState  string         `gorm:"type:varchar(100);not null"`
	CompletedAt   *time.Time
}

// TableName sets the GORM table name.
func (WorkflowInstance) TableName() string { return "workflow_instances" }
