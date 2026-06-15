// Package domain contains the tenant-aware, schema-driven dynamic form engine.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// IndustryType identifies the tenant or template industry vertical.
type IndustryType string

const (
	IndustryColdStorage    IndustryType = "cold_storage"
	IndustrySteel          IndustryType = "steel"
	IndustryFood           IndustryType = "food"
	IndustryPharmaceutical IndustryType = "pharmaceutical"
	IndustryGeneral        IndustryType = "general"
)

// ProcessType identifies the warehouse execution context that needs a form.
type ProcessType string

const (
	ProcessInboundReceiving    ProcessType = "inbound_receiving"
	ProcessInboundQC           ProcessType = "inbound_qc"
	ProcessPutaway             ProcessType = "putaway"
	ProcessPicking             ProcessType = "picking"
	ProcessPacking             ProcessType = "packing"
	ProcessOutboundDispatch    ProcessType = "outbound_dispatch"
	ProcessReturnInspection    ProcessType = "return_inspection"
	ProcessInventoryAdjustment ProcessType = "inventory_adjustment"
)

// FieldType is the backend source of truth for renderer and validation behavior.
type FieldType string

const (
	FieldTypeText        FieldType = "text"
	FieldTypeNumber      FieldType = "number"
	FieldTypeDecimal     FieldType = "decimal"
	FieldTypeSelect      FieldType = "select"
	FieldTypeMultiSelect FieldType = "multi_select"
	FieldTypeDate        FieldType = "date"
	FieldTypeDateTime    FieldType = "datetime"
	FieldTypeBoolean     FieldType = "boolean"
	FieldTypeTextarea    FieldType = "textarea"
	FieldTypeBarcode     FieldType = "barcode"
	FieldTypeTemperature FieldType = "temperature"
	FieldTypeWeight      FieldType = "weight"
	FieldTypeDimension   FieldType = "dimension"
	FieldTypeFileUpload  FieldType = "file_upload"
	FieldTypeImageUpload FieldType = "image_upload"
)

// Form is the root configurable form definition.
//
// TenantID is nullable for industry templates and system defaults. Tenant forms
// should always carry TenantID; templates use IndustryType + ProcessType.
type Form struct {
	ID                 uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           *uuid.UUID   `json:"tenant_id,omitempty" gorm:"type:uuid"`
	WarehouseID        *uuid.UUID   `json:"warehouse_id,omitempty" gorm:"type:uuid"`
	ProductID          *uuid.UUID   `json:"product_id,omitempty" gorm:"type:uuid"`
	CategoryID         *uuid.UUID   `json:"category_id,omitempty" gorm:"type:uuid"`
	IndustryType       IndustryType `json:"industry_type" gorm:"type:varchar(50);not null;default:'general'"`
	ProcessType        ProcessType  `json:"process_type" gorm:"type:varchar(50);not null"`
	FormCode           string       `json:"form_code" gorm:"type:varchar(80);not null"`
	FormName           string       `json:"form_name" gorm:"type:varchar(160);not null"`
	ModuleCode         string       `json:"module_code,omitempty" gorm:"type:varchar(50)"`
	CurrentVersion     int          `json:"current_version" gorm:"type:int;not null;default:1"`
	ActiveVersionID    *uuid.UUID   `json:"active_version_id,omitempty" gorm:"type:uuid"`
	AllowUnknownFields bool         `json:"allow_unknown_fields" gorm:"not null;default:false"`
	IsActive           bool         `json:"is_active" gorm:"not null;default:true"`
	CreatedBy          *uuid.UUID   `json:"created_by,omitempty" gorm:"type:uuid"`
	UpdatedBy          *uuid.UUID   `json:"updated_by,omitempty" gorm:"type:uuid"`
	CreatedAt          time.Time    `json:"created_at" gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt          time.Time    `json:"updated_at" gorm:"type:timestamptz;not null;default:now()"`

	Versions      []FormVersion `json:"versions,omitempty" gorm:"foreignKey:FormID"`
	ActiveVersion *FormVersion  `json:"active_version,omitempty" gorm:"foreignKey:ActiveVersionID;references:ID"`
}

func (Form) TableName() string { return "forms.form_forms" }

// FormVersion stores an immutable version of a form schema once submissions exist.
type FormVersion struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    *uuid.UUID `json:"tenant_id,omitempty" gorm:"type:uuid"`
	FormID      uuid.UUID  `json:"form_id" gorm:"type:uuid;not null"`
	VersionNo   int        `json:"version_no" gorm:"type:int;not null"`
	SchemaJSON  []byte     `json:"schema_json,omitempty" gorm:"type:jsonb;not null;default:'{}'"`
	IsActive    bool       `json:"is_active" gorm:"not null;default:false"`
	ActivatedAt *time.Time `json:"activated_at,omitempty" gorm:"type:timestamptz"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty" gorm:"type:uuid"`
	CreatedAt   time.Time  `json:"created_at" gorm:"type:timestamptz;not null;default:now()"`

	Fields []FormField `json:"fields,omitempty" gorm:"foreignKey:FormVersionID"`
}

func (FormVersion) TableName() string { return "forms.form_form_versions" }

// FormField defines one backend-owned dynamic field within a form version.
type FormField struct {
	ID              uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        *uuid.UUID `json:"tenant_id,omitempty" gorm:"type:uuid"`
	FormID          uuid.UUID  `json:"form_id" gorm:"type:uuid;not null"`
	FormVersionID   uuid.UUID  `json:"form_version_id" gorm:"type:uuid;not null"`
	FieldKey        string     `json:"field_key" gorm:"type:varchar(100);not null"`
	FieldName       string     `json:"-" gorm:"column:field_name;type:varchar(100)"`
	FieldLabel      string     `json:"field_label" gorm:"type:varchar(160);not null"`
	FieldType       FieldType  `json:"field_type" gorm:"type:varchar(40);not null"`
	IsRequired      bool       `json:"is_required" gorm:"not null;default:false"`
	SortOrder       int        `json:"sort_order" gorm:"not null;default:0"`
	DefaultValue    *string    `json:"default_value,omitempty" gorm:"type:text"`
	Placeholder     string     `json:"placeholder,omitempty" gorm:"type:varchar(200)"`
	HelpText        string     `json:"help_text,omitempty" gorm:"type:text"`
	Options         []byte     `json:"options,omitempty" gorm:"type:jsonb;not null;default:'[]'"`
	ValidationRules []byte     `json:"validation_rules,omitempty" gorm:"type:jsonb;not null;default:'{}'"`
	VisibilityRules []byte     `json:"visibility_rules,omitempty" gorm:"type:jsonb;not null;default:'{}'"`
	Unit            string     `json:"unit,omitempty" gorm:"type:varchar(30)"`
	GroupName       string     `json:"group_name,omitempty" gorm:"type:varchar(100)"`
	SectionName     string     `json:"section_name,omitempty" gorm:"type:varchar(100)"`
	CreatedAt       time.Time  `json:"created_at" gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"type:timestamptz;not null;default:now()"`
}

func (FormField) TableName() string { return "forms.form_form_fields" }

// FormSubmission stores submitted dynamic form values linked to a transaction.
type FormSubmission struct {
	ID            uuid.UUID   `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID   `json:"tenant_id" gorm:"type:uuid;not null"`
	WarehouseID   *uuid.UUID  `json:"warehouse_id,omitempty" gorm:"type:uuid"`
	FormID        uuid.UUID   `json:"form_id" gorm:"type:uuid;not null"`
	FormVersionID uuid.UUID   `json:"form_version_id" gorm:"type:uuid;not null"`
	ProcessType   ProcessType `json:"process_type" gorm:"type:varchar(50);not null"`
	ReferenceType string      `json:"reference_type" gorm:"type:varchar(80);not null"`
	ReferenceID   uuid.UUID   `json:"reference_id" gorm:"type:uuid;not null"`
	DynamicData   []byte      `json:"dynamic_data" gorm:"type:jsonb;not null"`
	SubmittedBy   *uuid.UUID  `json:"submitted_by,omitempty" gorm:"type:uuid"`
	SubmittedAt   time.Time   `json:"submitted_at" gorm:"type:timestamptz;not null;default:now()"`
	CreatedAt     time.Time   `json:"created_at" gorm:"type:timestamptz;not null;default:now()"`
}

func (FormSubmission) TableName() string { return "forms.form_submissions" }

// TransactionExtension stores legacy dynamic data linked to a business record.
// New form submissions should use FormSubmission; this remains for existing
// receiving code until the submission engine is integrated in Batch 3.
type TransactionExtension struct {
	ID            uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null"`
	ReferenceType int16      `json:"reference_type" gorm:"type:smallint;not null"`
	ReferenceID   uuid.UUID  `json:"reference_id" gorm:"type:uuid;not null"`
	FormVersionID uuid.UUID  `json:"form_version_id" gorm:"type:uuid;not null"`
	ExtensionData []byte     `json:"extension_data" gorm:"type:jsonb;not null"`
	CreatedBy     *uuid.UUID `json:"created_by,omitempty" gorm:"type:uuid"`
	CreatedAt     time.Time  `json:"created_at" gorm:"type:timestamptz;not null;default:now()"`
}

func (TransactionExtension) TableName() string { return "forms.form_transaction_extensions" }
