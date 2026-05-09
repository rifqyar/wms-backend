// Package domain contains the dynamic rule engine domain model.
// Rules are configurable data objects — no hardcoded business logic.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Rule Type ---------------------------------------------------------

type RuleType int16

const (
	RuleTypeAllocation    RuleType = 1
	RuleTypeReplenishment RuleType = 2
	RuleTypeRouting       RuleType = 3
	RuleTypeValidation    RuleType = 4
	RuleTypePricing       RuleType = 5
)

// ---- Rule Definition (rules.rules_definitions) -------------------------

// RuleDefinition defines a configurable business rule.
// Table: rules.rules_definitions
type RuleDefinition struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null"`
	RuleCode       string    `gorm:"type:varchar(50);not null"`
	RuleName       string    `gorm:"type:varchar(100);not null"`
	ModuleCode     string    `gorm:"type:varchar(50)"`
	RuleType       RuleType  `gorm:"type:smallint;not null"`
	RuleExpression []byte    `gorm:"type:jsonb;not null"`
	PriorityOrder  int       `gorm:"default:0"`
	IsActive       bool      `gorm:"default:true"`
	CreatedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (RuleDefinition) TableName() string { return "rules.rules_definitions" }

// ---- Rule Execution (rules.rules_executions) ---------------------------

// RuleExecution records the result of a rule evaluation.
// Table: rules.rules_executions
type RuleExecution struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	RuleID          uuid.UUID `gorm:"type:uuid;not null"`
	ReferenceType   *int16    `gorm:"type:smallint"`
	ReferenceID     *uuid.UUID `gorm:"type:uuid"`
	ExecutionResult []byte    `gorm:"type:jsonb"`
	ExecutedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (RuleExecution) TableName() string { return "rules.rules_executions" }

// Evaluator defines the interface for rule evaluation engines.
type Evaluator interface {
	Evaluate(rule *RuleDefinition, contextData map[string]any) (bool, error)
	Execute(rule *RuleDefinition, contextData map[string]any) (map[string]any, error)
}
