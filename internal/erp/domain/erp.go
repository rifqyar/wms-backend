package domain

import (
	"time"

	"github.com/google/uuid"
)

type ERPType string

const (
	ERPTypeSAPB1       ERPType = "SAP_B1"
	ERPTypeGenericREST ERPType = "GENERIC_REST"
	ERPTypeMock        ERPType = "MOCK_ERP"
)

type AuthMode string

const (
	AuthModeServiceLayer AuthMode = "service_layer"
	AuthModeOAuth2       AuthMode = "oauth2"
	AuthModeAPIKey       AuthMode = "api_key"
	AuthModeBearer       AuthMode = "bearer"
	AuthModeBasic        AuthMode = "basic"
	AuthModeNone         AuthMode = "none"
)

type SyncMode string

const (
	SyncModeManual       SyncMode = "manual"
	SyncModeScheduled    SyncMode = "scheduled"
	SyncModeNearRealtime SyncMode = "near_realtime"
	SyncModeRealtime     SyncMode = "realtime"
)

type ConnectionStatus string

const (
	ConnectionStatusConnected            ConnectionStatus = "CONNECTED"
	ConnectionStatusDisconnected         ConnectionStatus = "DISCONNECTED"
	ConnectionStatusAuthenticationFailed ConnectionStatus = "AUTHENTICATION_FAILED"
	ConnectionStatusCompanyNotFound      ConnectionStatus = "COMPANY_NOT_FOUND"
	ConnectionStatusTimeout              ConnectionStatus = "TIMEOUT"
)

type JobStatus string

const (
	JobStatusQueued JobStatus = "QUEUED"
	JobStatusRetry  JobStatus = "RETRY"
	JobStatusFailed JobStatus = "FAILED"
	JobStatusDone   JobStatus = "DONE"
)

type ERPTypeDefinition struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ERPCode    ERPType   `gorm:"column:erp_code;type:varchar(50);not null;unique" json:"erp_code"`
	ERPName    string    `gorm:"column:erp_name;type:varchar(120);not null" json:"erp_name"`
	AdapterKey string    `gorm:"type:varchar(80);not null" json:"adapter_key"`
	AuthModes  []byte    `gorm:"type:jsonb;not null;default:'[]'" json:"auth_modes"`
	IsActive   bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt  time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ERPTypeDefinition) TableName() string { return "integration.erp_types" }

type FeatureFlag struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null;unique" json:"tenant_id"`
	Enabled    bool       `gorm:"not null;default:false" json:"enabled"`
	ERPType    *ERPType   `gorm:"column:erp_type;type:varchar(50)" json:"erp_type,omitempty"`
	SyncMode   SyncMode   `gorm:"type:varchar(30);not null;default:'manual'" json:"sync_mode"`
	EnabledBy  *uuid.UUID `gorm:"type:uuid" json:"enabled_by,omitempty"`
	EnabledAt  *time.Time `gorm:"type:timestamptz" json:"enabled_at,omitempty"`
	DisabledAt *time.Time `gorm:"type:timestamptz" json:"disabled_at,omitempty"`
	CreatedAt  time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (FeatureFlag) TableName() string { return "integration.erp_feature_flags" }

type Connection struct {
	ID                 uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID        `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType            ERPType          `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ConnectionName     string           `gorm:"type:varchar(120);not null;default:'Default'" json:"connection_name"`
	BaseURL            string           `gorm:"type:text;not null" json:"base_url"`
	CompanyDatabase    string           `gorm:"type:varchar(120);not null" json:"company_database"`
	Username           string           `gorm:"type:varchar(120);not null" json:"username"`
	PasswordSecret     string           `gorm:"type:text;not null" json:"-"`
	AuthenticationMode AuthMode         `gorm:"type:varchar(50);not null;default:'service_layer'" json:"authentication_mode"`
	SSLEnabled         bool             `gorm:"column:ssl_enabled;not null;default:true" json:"ssl_enabled"`
	TimeoutSeconds     int              `gorm:"not null;default:30" json:"timeout_seconds"`
	RetryPolicy        []byte           `gorm:"type:jsonb;not null;default:'{}'" json:"retry_policy"`
	MockMode           bool             `gorm:"not null;default:false" json:"mock_mode"`
	EndpointMapping    []byte           `gorm:"type:jsonb;not null;default:'{}'" json:"endpoint_mapping"`
	FieldMapping       []byte           `gorm:"type:jsonb;not null;default:'{}'" json:"field_mapping"`
	PayloadTemplate    []byte           `gorm:"type:jsonb;not null;default:'{}'" json:"payload_template"`
	ObjectMapping      []byte           `gorm:"type:jsonb;not null;default:'{}'" json:"object_mapping"`
	LastTestResult     []byte           `gorm:"type:jsonb;not null;default:'{}'" json:"last_test_result"`
	Enabled            bool             `gorm:"not null;default:true" json:"enabled"`
	ConnectionStatus   ConnectionStatus `gorm:"type:varchar(40);not null;default:'DISCONNECTED'" json:"connection_status"`
	LastSuccess        *time.Time       `gorm:"type:timestamptz" json:"last_success,omitempty"`
	LastFailure        *time.Time       `gorm:"type:timestamptz" json:"last_failure,omitempty"`
	LastError          string           `gorm:"type:text" json:"last_error,omitempty"`
	CreatedBy          *uuid.UUID       `gorm:"type:uuid" json:"created_by,omitempty"`
	UpdatedBy          *uuid.UUID       `gorm:"type:uuid" json:"updated_by,omitempty"`
	CreatedAt          time.Time        `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time        `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (Connection) TableName() string { return "integration.erp_connections" }

type ObjectMapping struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType         ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ObjectType      string    `gorm:"type:varchar(80);not null" json:"object_type"`
	LocalObjectType string    `gorm:"type:varchar(120);not null" json:"local_object_type"`
	ERPObjectType   string    `gorm:"column:erp_object_type;type:varchar(120);not null" json:"erp_object_type"`
	FieldMapping    []byte    `gorm:"type:jsonb;not null;default:'{}'" json:"field_mapping"`
	TransformRules  []byte    `gorm:"type:jsonb;not null;default:'{}'" json:"transform_rules"`
	Enabled         bool      `gorm:"not null;default:true" json:"enabled"`
	CreatedBy       *uuid.UUID
	UpdatedBy       *uuid.UUID
	CreatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ObjectMapping) TableName() string { return "integration.erp_object_mapping" }

type Scheduler struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType        ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	JobName        string    `gorm:"type:varchar(120);not null" json:"job_name"`
	ObjectType     string    `gorm:"type:varchar(80);not null" json:"object_type"`
	SyncDirection  string    `gorm:"type:varchar(30);not null;default:'outbound'" json:"sync_direction"`
	SyncMode       SyncMode  `gorm:"type:varchar(30);not null;default:'manual'" json:"sync_mode"`
	CronExpression string    `gorm:"type:varchar(120)" json:"cron_expression,omitempty"`
	Enabled        bool      `gorm:"not null;default:false" json:"enabled"`
	LastRunAt      *time.Time
	NextRunAt      *time.Time
	LastStatus     string `gorm:"type:varchar(40);not null;default:'IDLE'" json:"last_status"`
	CreatedBy      *uuid.UUID
	UpdatedBy      *uuid.UUID
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (Scheduler) TableName() string { return "integration.erp_scheduler" }

type Job struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType       ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ObjectType    string    `gorm:"type:varchar(80);not null" json:"object_type"`
	Operation     string    `gorm:"type:varchar(50);not null" json:"operation"`
	ReferenceType string    `gorm:"type:varchar(120)" json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID
	Payload       []byte    `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`
	JobStatus     JobStatus `gorm:"type:varchar(40);not null;default:'QUEUED'" json:"job_status"`
	Priority      int       `gorm:"not null;default:100" json:"priority"`
	RetryCount    int       `gorm:"not null;default:0" json:"retry_count"`
	MaxRetries    int       `gorm:"not null;default:3" json:"max_retries"`
	NextRetryAt   *time.Time
	LockedBy      string
	LockedAt      *time.Time
	LastError     string
	CreatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (Job) TableName() string { return "integration.erp_job_queue" }

type SyncLog struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType       ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ObjectType    string    `gorm:"type:varchar(80)" json:"object_type,omitempty"`
	Direction     string    `gorm:"type:varchar(30)" json:"direction,omitempty"`
	ReferenceType string    `gorm:"type:varchar(120)" json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID
	Status        string    `gorm:"type:varchar(40);not null" json:"status"`
	StartedAt     time.Time `gorm:"type:timestamptz;not null;default:now()" json:"started_at"`
	FinishedAt    *time.Time
	DurationMS    *int64
	Summary       []byte `gorm:"type:jsonb;not null;default:'{}'" json:"summary"`
	ErrorMessage  string
}

func (SyncLog) TableName() string { return "integration.erp_sync_logs" }

type ErrorLog struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType      ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ConnectionID *uuid.UUID
	JobID        *uuid.UUID
	ErrorCode    string
	ErrorType    string `gorm:"type:varchar(80);not null" json:"error_type"`
	ErrorMessage string `gorm:"type:text;not null" json:"error_message"`
	ErrorPayload []byte `gorm:"type:jsonb;not null;default:'{}'" json:"error_payload"`
	Resolved     bool   `gorm:"not null;default:false" json:"resolved"`
	ResolvedBy   *uuid.UUID
	ResolvedAt   *time.Time
	CreatedAt    time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ErrorLog) TableName() string { return "integration.erp_error_logs" }

type PayloadLog struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType         ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ConnectionID    *uuid.UUID
	JobID           *uuid.UUID
	Direction       string `gorm:"type:varchar(30);not null" json:"direction"`
	Endpoint        string `gorm:"type:text" json:"endpoint,omitempty"`
	RequestPayload  []byte `gorm:"type:jsonb" json:"request_payload,omitempty"`
	ResponsePayload []byte `gorm:"type:jsonb" json:"response_payload,omitempty"`
	ResponseStatus  *int
	DurationMS      *int64
	CreatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (PayloadLog) TableName() string { return "integration.erp_payload_logs" }

type ImportedDocument struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	AdapterType        ERPType    `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	ExternalObjectType string     `gorm:"type:varchar(80);not null" json:"external_object_type"`
	ExternalDocEntry   string     `gorm:"type:varchar(120)" json:"external_doc_entry,omitempty"`
	ExternalDocNo      string     `gorm:"type:varchar(120);not null" json:"external_doc_no"`
	ExternalDocNum     string     `gorm:"type:varchar(120)" json:"external_doc_num,omitempty"`
	ExternalLineNum    *int       `gorm:"type:int" json:"external_line_num,omitempty"`
	Direction          string     `gorm:"type:varchar(30);not null" json:"direction"`
	Status             string     `gorm:"type:varchar(40);not null;default:'IMPORTED'" json:"status"`
	LocalObjectType    string     `gorm:"type:varchar(120)" json:"local_object_type,omitempty"`
	LocalObjectID      *uuid.UUID `gorm:"type:uuid" json:"local_object_id,omitempty"`
	AvolexEntityType   string     `gorm:"type:varchar(120)" json:"avolex_entity_type,omitempty"`
	AvolexEntityID     *uuid.UUID `gorm:"type:uuid" json:"avolex_entity_id,omitempty"`
	IdempotencyKey     string     `gorm:"type:varchar(255)" json:"idempotency_key,omitempty"`
	FailedField        string     `gorm:"type:varchar(120)" json:"failed_field,omitempty"`
	ErrorCode          string     `gorm:"type:varchar(80)" json:"error_code,omitempty"`
	Payload            []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ImportedDocument) TableName() string { return "integration.erp_imported_documents" }
