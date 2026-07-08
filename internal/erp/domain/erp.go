package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	ERPTypeSAPBusinessOne = "SAP_BUSINESS_ONE"
	ERPTypeSAPS4          = "SAP_S4"
	ERPTypeOracle         = "ORACLE_ERP"
	ERPTypeDynamics       = "MICROSOFT_DYNAMICS"
	ERPTypeOdoo           = "ODOO"
	ERPTypeAccurate       = "ACCURATE"
	ERPTypeCustom         = "CUSTOM_ERP"

	AuthModeServiceLayer = "SERVICE_LAYER"
	AuthModeOAuth2       = "OAUTH2"
	AuthModeAPIKey       = "API_KEY"

	ConnectionConnected            = "CONNECTED"
	ConnectionDisconnected         = "DISCONNECTED"
	ConnectionAuthFailed           = "AUTHENTICATION_FAILED"
	ConnectionCompanyNotFound      = "COMPANY_NOT_FOUND"
	ConnectionTimeout              = "TIMEOUT"
	ConnectionPermissionDenied     = "PERMISSION_DENIED"
	ConnectionUnsupportedERP       = "UNSUPPORTED_ERP"
	ConnectionFeatureFlagDisabled  = "FEATURE_FLAG_DISABLED"
	ConnectionConfigurationInvalid = "CONFIGURATION_INVALID"

	SyncModeManual       = "MANUAL"
	SyncModeScheduled    = "SCHEDULED"
	SyncModeNearRealtime = "NEAR_REALTIME"
	SyncModeRealtime     = "REALTIME"
)

type ERPType struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TypeCode    string    `json:"type_code" gorm:"column:type_code;type:varchar(80);uniqueIndex;not null"`
	TypeName    string    `json:"type_name" gorm:"column:type_name;type:varchar(160);not null"`
	Description string    `json:"description" gorm:"type:text"`
	IsActive    bool      `json:"is_active" gorm:"not null;default:true"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPType) TableName() string { return "integration.erp_types" }

type ERPFeatureFlag struct {
	ID         uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   uuid.UUID  `json:"tenant_id" gorm:"type:uuid;uniqueIndex;not null"`
	Enabled    bool       `json:"enabled" gorm:"not null;default:false"`
	ERPType    string     `json:"erp_type" gorm:"column:erp_type;type:varchar(80)"`
	EnabledBy  *uuid.UUID `json:"enabled_by,omitempty" gorm:"type:uuid"`
	DisabledBy *uuid.UUID `json:"disabled_by,omitempty" gorm:"type:uuid"`
	EnabledAt  *time.Time `json:"enabled_at,omitempty" gorm:"type:timestamptz"`
	DisabledAt *time.Time `json:"disabled_at,omitempty" gorm:"type:timestamptz"`
	CreatedAt  time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPFeatureFlag) TableName() string { return "integration.erp_feature_flags" }

type ERPConnection struct {
	ID                 uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ERPType            string     `json:"erp_type" gorm:"column:erp_type;type:varchar(80);not null"`
	ConnectionName     string     `json:"connection_name" gorm:"type:varchar(160);not null"`
	BaseURL            string     `json:"base_url" gorm:"type:text;not null"`
	CompanyDatabase    string     `json:"company_database" gorm:"type:varchar(160);not null"`
	Username           string     `json:"username" gorm:"type:varchar(160);not null"`
	PasswordSecret     string     `json:"password_secret,omitempty" gorm:"type:text;not null"`
	AuthenticationMode string     `json:"authentication_mode" gorm:"type:varchar(80);not null"`
	SSL                bool       `json:"ssl" gorm:"column:ssl;not null;default:true"`
	TimeoutSeconds     int        `json:"timeout_seconds" gorm:"not null;default:30"`
	RetryPolicy        []byte     `json:"retry_policy" gorm:"type:jsonb;not null;default:'{}'::jsonb"`
	SyncMode           string     `json:"sync_mode" gorm:"type:varchar(40);not null;default:'MANUAL'"`
	Enabled            bool       `json:"enabled" gorm:"not null;default:false"`
	ConnectionStatus   string     `json:"connection_status" gorm:"type:varchar(80);not null;default:'DISCONNECTED'"`
	LastSuccess        *time.Time `json:"last_success,omitempty" gorm:"type:timestamptz"`
	LastFailure        *time.Time `json:"last_failure,omitempty" gorm:"type:timestamptz"`
	LastFailureReason  string     `json:"last_failure_reason,omitempty" gorm:"type:text"`
	CreatedBy          *uuid.UUID `json:"created_by,omitempty" gorm:"type:uuid"`
	UpdatedBy          *uuid.UUID `json:"updated_by,omitempty" gorm:"type:uuid"`
	CreatedAt          time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
	UpdatedAt          time.Time  `json:"updated_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPConnection) TableName() string { return "integration.erp_connections" }

type ERPObjectMapping struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ConnectionID   *uuid.UUID `json:"connection_id,omitempty" gorm:"type:uuid"`
	ERPType        string     `json:"erp_type" gorm:"column:erp_type;type:varchar(80);not null"`
	ObjectType     string     `json:"object_type" gorm:"type:varchar(100);not null"`
	LocalObject    string     `json:"local_object" gorm:"type:varchar(120);not null"`
	ERPObject      string     `json:"erp_object" gorm:"column:erp_object;type:varchar(120);not null"`
	FieldMapping   []byte     `json:"field_mapping" gorm:"type:jsonb;not null;default:'{}'::jsonb"`
	TransformRules []byte     `json:"transform_rules" gorm:"type:jsonb;not null;default:'{}'::jsonb"`
	Enabled        bool       `json:"enabled" gorm:"not null;default:true"`
	CreatedBy      *uuid.UUID `json:"created_by,omitempty" gorm:"type:uuid"`
	UpdatedBy      *uuid.UUID `json:"updated_by,omitempty" gorm:"type:uuid"`
	CreatedAt      time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPObjectMapping) TableName() string { return "integration.erp_object_mapping" }

type ERPScheduler struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ConnectionID   *uuid.UUID `json:"connection_id,omitempty" gorm:"type:uuid"`
	JobCode        string     `json:"job_code" gorm:"type:varchar(120);not null"`
	ObjectType     string     `json:"object_type" gorm:"type:varchar(100);not null"`
	SyncMode       string     `json:"sync_mode" gorm:"type:varchar(40);not null;default:'MANUAL'"`
	CronExpression string     `json:"cron_expression,omitempty" gorm:"type:varchar(120)"`
	Enabled        bool       `json:"enabled" gorm:"not null;default:false"`
	LastRunAt      *time.Time `json:"last_run_at,omitempty" gorm:"type:timestamptz"`
	NextRunAt      *time.Time `json:"next_run_at,omitempty" gorm:"type:timestamptz"`
	Status         string     `json:"status" gorm:"type:varchar(80);not null;default:'IDLE'"`
	CreatedBy      *uuid.UUID `json:"created_by,omitempty" gorm:"type:uuid"`
	UpdatedBy      *uuid.UUID `json:"updated_by,omitempty" gorm:"type:uuid"`
	CreatedAt      time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPScheduler) TableName() string { return "integration.erp_scheduler" }

type ERPJobQueue struct {
	ID           uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ConnectionID *uuid.UUID `json:"connection_id,omitempty" gorm:"type:uuid"`
	JobType      string     `json:"job_type" gorm:"type:varchar(100);not null"`
	ObjectType   string     `json:"object_type" gorm:"type:varchar(100);not null"`
	ObjectID     string     `json:"object_id,omitempty" gorm:"type:varchar(160)"`
	Direction    string     `json:"direction" gorm:"type:varchar(20);not null;default:'OUTBOUND'"`
	Status       string     `json:"status" gorm:"type:varchar(60);not null;default:'PENDING'"`
	Priority     int        `json:"priority" gorm:"not null;default:5"`
	Payload      []byte     `json:"payload" gorm:"type:jsonb;not null;default:'{}'::jsonb"`
	RetryCount   int        `json:"retry_count" gorm:"not null;default:0"`
	MaxRetries   int        `json:"max_retries" gorm:"not null;default:3"`
	NextRetryAt  *time.Time `json:"next_retry_at,omitempty" gorm:"type:timestamptz"`
	ErrorMessage string     `json:"error_message,omitempty" gorm:"type:text"`
	CreatedAt    time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPJobQueue) TableName() string { return "integration.erp_job_queue" }

type ERPSyncLog struct {
	ID           uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ConnectionID *uuid.UUID `json:"connection_id,omitempty" gorm:"type:uuid"`
	ObjectType   string     `json:"object_type,omitempty" gorm:"type:varchar(100)"`
	Direction    string     `json:"direction,omitempty" gorm:"type:varchar(20)"`
	SyncMode     string     `json:"sync_mode,omitempty" gorm:"type:varchar(40)"`
	Status       string     `json:"status" gorm:"type:varchar(60);not null"`
	Message      string     `json:"message,omitempty" gorm:"type:text"`
	StartedAt    time.Time  `json:"started_at" gorm:"type:timestamptz;default:now()"`
	FinishedAt   *time.Time `json:"finished_at,omitempty" gorm:"type:timestamptz"`
}

func (ERPSyncLog) TableName() string { return "integration.erp_sync_logs" }

type ERPErrorLog struct {
	ID           uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ConnectionID *uuid.UUID `json:"connection_id,omitempty" gorm:"type:uuid"`
	JobID        *uuid.UUID `json:"job_id,omitempty" gorm:"type:uuid"`
	ErrorCode    string     `json:"error_code,omitempty" gorm:"type:varchar(120)"`
	ErrorType    string     `json:"error_type,omitempty" gorm:"type:varchar(120)"`
	ErrorMessage string     `json:"error_message" gorm:"type:text;not null"`
	Context      []byte     `json:"context" gorm:"type:jsonb;not null;default:'{}'::jsonb"`
	Resolved     bool       `json:"resolved" gorm:"not null;default:false"`
	CreatedAt    time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPErrorLog) TableName() string { return "integration.erp_error_logs" }

type ERPPayloadLog struct {
	ID              uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ConnectionID    *uuid.UUID `json:"connection_id,omitempty" gorm:"type:uuid"`
	JobID           *uuid.UUID `json:"job_id,omitempty" gorm:"type:uuid"`
	Direction       string     `json:"direction" gorm:"type:varchar(20);not null"`
	Endpoint        string     `json:"endpoint,omitempty" gorm:"type:text"`
	RequestPayload  []byte     `json:"request_payload,omitempty" gorm:"type:jsonb"`
	ResponsePayload []byte     `json:"response_payload,omitempty" gorm:"type:jsonb"`
	ResponseStatus  int        `json:"response_status,omitempty" gorm:"type:int"`
	DurationMs      int64      `json:"duration_ms,omitempty" gorm:"type:bigint"`
	CreatedAt       time.Time  `json:"created_at" gorm:"type:timestamptz;default:now()"`
}

func (ERPPayloadLog) TableName() string { return "integration.erp_payload_logs" }

type ERPHealth struct {
	TenantID         uuid.UUID  `json:"tenant_id"`
	FeatureEnabled   bool       `json:"feature_enabled"`
	ERPType          string     `json:"erp_type"`
	ConnectionID     *uuid.UUID `json:"connection_id,omitempty"`
	ConnectionStatus string     `json:"connection_status"`
	LastSuccess      *time.Time `json:"last_success,omitempty"`
	LastFailure      *time.Time `json:"last_failure,omitempty"`
	FailedJobs       int64      `json:"failed_jobs"`
	RetryQueue       int64      `json:"retry_queue"`
	HealthStatus     string     `json:"health_status"`
	SchedulerStatus  string     `json:"scheduler_status"`
}
type AuthMode string

const (
	AuthModeBearer AuthMode = "bearer"
	AuthModeBasic  AuthMode = "basic"
	AuthModeNone   AuthMode = "none"
)

type SyncMode string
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
	Direction          string     `gorm:"type:varchar(30);not null" json:"direction"`
	Status             string     `gorm:"type:varchar(40);not null;default:'IMPORTED'" json:"status"`
	LocalObjectType    string     `gorm:"type:varchar(120)" json:"local_object_type,omitempty"`
	LocalObjectID      *uuid.UUID `gorm:"type:uuid" json:"local_object_id,omitempty"`
	Payload            []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ImportedDocument) TableName() string { return "integration.erp_imported_documents" }
