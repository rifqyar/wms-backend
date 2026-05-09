// Package domain contains the schema-driven dynamic form engine.
// Forms are defined entirely through data — no hardcoded field structures.
// This enables frozen food, steel, and manufacturing industry customization
// without code changes.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Form (form.form_forms) --------------------------------------------

// Form is the root entity for a configurable form template.
// Table: forms.form_forms
type Form struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null"`
	FormCode       string    `gorm:"type:varchar(50);not null"`
	FormName       string    `gorm:"type:varchar(100);not null"`
	ModuleCode     string    `gorm:"type:varchar(50)"`
	CurrentVersion int       `gorm:"type:int;not null;default:1"`
	IsActive       bool      `gorm:"default:true"`
	CreatedAt      time.Time `gorm:"type:timestamptz;default:now()"`

	Versions []FormVersion `gorm:"foreignKey:FormID"`
}

func (Form) TableName() string { return "forms.form_forms" }

// ---- Form Version (form.form_form_versions) ----------------------------

// FormVersion stores a specific version of a form's schema.
// Multiple versions can coexist — old records retain their schema version.
// Table: forms.form_form_versions
type FormVersion struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null"`
	FormID     uuid.UUID `gorm:"type:uuid;not null"`
	VersionNo  int       `gorm:"type:int;not null"`
	SchemaJSON []byte    `gorm:"type:jsonb;not null"`
	CreatedAt  time.Time `gorm:"type:timestamptz;default:now()"`

	Fields []FormField `gorm:"foreignKey:FormVersionID"`
}

func (FormVersion) TableName() string { return "forms.form_form_versions" }

// ---- Form Field (form.form_form_fields) --------------------------------

// FormField defines a single dynamic form field within a form version.
// Table: forms.form_form_fields
type FormField struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null"`
	FormVersionID   uuid.UUID `gorm:"type:uuid;not null"`
	FieldName       string    `gorm:"type:varchar(50);not null"`
	FieldLabel      string    `gorm:"type:varchar(100);not null"`
	FieldType       int16     `gorm:"type:smallint;not null"`
	ValidationRules []byte    `gorm:"type:jsonb"`
	FieldOptions    []byte    `gorm:"type:jsonb"`
	SortOrder       int       `gorm:"default:0"`
}

func (FormField) TableName() string { return "forms.form_form_fields" }

// ---- Form Transaction Extension (form.form_transaction_extensions) -----

// TransactionExtension stores submitted form data linked to a business transaction.
// Table: forms.form_transaction_extensions
type TransactionExtension struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null"`
	ReferenceType int16      `gorm:"type:smallint;not null"`
	ReferenceID   uuid.UUID  `gorm:"type:uuid;not null"`
	FormVersionID uuid.UUID  `gorm:"type:uuid;not null"`
	ExtensionData []byte     `gorm:"type:jsonb;not null"`
	CreatedBy     *uuid.UUID `gorm:"type:uuid"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (TransactionExtension) TableName() string { return "forms.form_transaction_extensions" }
