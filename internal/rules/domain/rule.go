// Package domain contains the dynamic rule engine domain model.
// Rules are configurable data objects — no hardcoded business logic.
package domain

import "github.com/rifqyar/wms-backend/internal/shared"

// RuleType categorizes the kind of rule.
type RuleType string

const (
	RuleTypeAllocation    RuleType = "allocation"
	RuleTypeReplenishment RuleType = "replenishment"
	RuleTypeRouting       RuleType = "routing"
	RuleTypeValidation    RuleType = "validation"
	RuleTypePricing       RuleType = "pricing"
)

// RuleStatus indicates if a rule is active.
type RuleStatus string

const (
	RuleStatusActive   RuleStatus = "active"
	RuleStatusInactive RuleStatus = "inactive"
)

// Rule defines a configurable business rule.
// The condition and action are stored as JSONB to support dynamic evaluation.
type Rule struct {
	shared.BaseAggregate

	Code        string     `gorm:"type:varchar(100);uniqueIndex:uix_tenant_rule_code"`
	Name        string     `gorm:"type:varchar(255);not null"`
	Description string     `gorm:"type:text"`
	RuleType    RuleType   `gorm:"type:varchar(30);not null;index"`
	Status      RuleStatus `gorm:"type:varchar(20);default:'active'"`
	Priority    int        `gorm:"default:100"` // Lower = higher priority
	// Condition is a JSONB expression tree evaluated at runtime.
	// Example: {"field":"sku","op":"startsWith","value":"COLD"}
	Condition []byte `gorm:"type:jsonb"`
	// Action defines what happens when the rule fires.
	// Example: {"strategy":"FEFO","zone":"COLD_STORAGE"}
	Action    []byte `gorm:"type:jsonb"`
	// AppliesTo constrains which modules/entities this rule targets.
	AppliesTo string `gorm:"type:varchar(100)"` // e.g. "inventory.allocation"
}

// TableName sets the GORM table name.
func (Rule) TableName() string { return "business_rules" }

// Evaluator defines the interface for rule evaluation engines.
// Different implementations can support JSON Logic, MVEL, or simple comparisons.
type Evaluator interface {
	// Evaluate checks if the given context data satisfies the rule condition.
	Evaluate(rule *Rule, contextData map[string]any) (bool, error)
	// Execute runs the rule action on the context, returning modified data.
	Execute(rule *Rule, contextData map[string]any) (map[string]any, error)
}

// StrategyResolver resolves the allocation strategy based on active rules.
type StrategyResolver struct {
	evaluator Evaluator
}

// NewStrategyResolver creates a new StrategyResolver.
func NewStrategyResolver(evaluator Evaluator) *StrategyResolver {
	return &StrategyResolver{evaluator: evaluator}
}
