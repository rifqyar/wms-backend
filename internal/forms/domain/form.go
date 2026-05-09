// Package domain contains the schema-driven dynamic form engine.
// Forms are defined entirely through data — no hardcoded field structures.
// This enables frozen food, steel, and manufacturing industry customization
// without code changes.
package domain

import "github.com/rifqyar/wms-backend/internal/shared"

// FieldType defines the data type of a dynamic form field.
type FieldType string

const (
	FieldTypeText     FieldType = "text"
	FieldTypeNumber   FieldType = "number"
	FieldTypeDate     FieldType = "date"
	FieldTypeDateTime FieldType = "datetime"
	FieldTypeBoolean  FieldType = "boolean"
	FieldTypeSelect   FieldType = "select"
	FieldTypeMulti    FieldType = "multi_select"
	FieldTypeFile     FieldType = "file"
	FieldTypeLookup   FieldType = "lookup"
)

// FormSchema defines a versioned, configurable form template.
// Multiple versions can coexist — old records retain their schema version.
type FormSchema struct {
	shared.BaseAggregate

	Code        string `gorm:"type:varchar(100);uniqueIndex:uix_tenant_form_code_ver"`
	Name        string `gorm:"type:varchar(255);not null"`
	Description string `gorm:"type:text"`
	Module      string `gorm:"type:varchar(50);not null"` // "inbound", "order", "stock"
	SchemaVersion int  `gorm:"default:1;uniqueIndex:uix_tenant_form_code_ver"`
	IsActive    bool   `gorm:"default:true"`
	// Fields is a JSONB array of FieldDefinition.
	Fields      []byte `gorm:"type:jsonb;not null"`
	// UILayout stores rendering hints for the frontend schema-driven UI.
	UILayout    []byte `gorm:"type:jsonb"`
}

// TableName sets the GORM table name.
func (FormSchema) TableName() string { return "form_schemas" }

// FieldDefinition defines a single dynamic form field.
type FieldDefinition struct {
	Key          string         `json:"key"`           // Unique field identifier
	Label        string         `json:"label"`
	Type         FieldType      `json:"type"`
	Required     bool           `json:"required"`
	DefaultValue any            `json:"default_value,omitempty"`
	Placeholder  string         `json:"placeholder,omitempty"`
	HelpText     string         `json:"help_text,omitempty"`
	// Validation is a map of validation rules: {"min":0,"max":100,"pattern":"^[A-Z]"}
	Validation   map[string]any `json:"validation,omitempty"`
	// Options is used for select/multi_select fields.
	Options      []FieldOption  `json:"options,omitempty"`
	// LookupConfig is used for lookup fields (API-backed dropdowns).
	LookupConfig *LookupConfig  `json:"lookup_config,omitempty"`
	// Visibility defines conditions under which this field is shown.
	Visibility   map[string]any `json:"visibility,omitempty"`
	// Order controls rendering position.
	Order        int            `json:"order"`
	// IsReadOnly marks fields that display data but cannot be edited.
	IsReadOnly   bool           `json:"is_read_only"`
}

// FieldOption represents a selectable option in a dropdown field.
type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// LookupConfig configures an API-backed lookup field.
type LookupConfig struct {
	Endpoint    string `json:"endpoint"`
	ValueField  string `json:"value_field"`
	LabelField  string `json:"label_field"`
	SearchParam string `json:"search_param"`
}

// FormData stores a submitted form instance linked to a parent entity.
type FormData struct {
	shared.BaseAggregate

	SchemaID    string `gorm:"type:uuid;not null;index"`
	SchemaCode  string `gorm:"type:varchar(100);not null"`
	SchemaVersion int  `gorm:"not null"`
	EntityType  string `gorm:"type:varchar(50);not null"` // "inbound", "order"
	EntityID    string `gorm:"type:uuid;not null;index"`
	// Data is the submitted JSONB form data mapped to field keys.
	Data        []byte `gorm:"type:jsonb;not null"`
}

// TableName sets the GORM table name.
func (FormData) TableName() string { return "form_data" }
