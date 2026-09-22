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
	JobStatusQueued     JobStatus = "QUEUED"
	JobStatusProcessing JobStatus = "PROCESSING"
	JobStatusRetry      JobStatus = "RETRY"
	JobStatusFailed     JobStatus = "FAILED"
	JobStatusDLQ        JobStatus = "DLQ"
	JobStatusDone       JobStatus = "DONE"
)

type ReconciliationStatus string

const (
	ReconciliationStatusMatched          ReconciliationStatus = "MATCHED"
	ReconciliationStatusPartial          ReconciliationStatus = "PARTIAL"
	ReconciliationStatusQuantityMismatch ReconciliationStatus = "QUANTITY_MISMATCH"
	ReconciliationStatusStatusMismatch   ReconciliationStatus = "STATUS_MISMATCH"
	ReconciliationStatusMappingMissing   ReconciliationStatus = "MAPPING_MISSING"
	ReconciliationStatusSourceMissing    ReconciliationStatus = "SOURCE_MISSING"
	ReconciliationStatusTargetMissing    ReconciliationStatus = "TARGET_MISSING"
	ReconciliationStatusDuplicate        ReconciliationStatus = "DUPLICATE"
	ReconciliationStatusConflict         ReconciliationStatus = "CONFLICT"
	ReconciliationStatusManualReview     ReconciliationStatus = "MANUAL_REVIEW"
	ReconciliationStatusResolved         ReconciliationStatus = "RESOLVED"
)

type ConflictStatus string

const (
	ConflictStatusOpen         ConflictStatus = "OPEN"
	ConflictStatusAutoResolved ConflictStatus = "AUTO_RESOLVED"
	ConflictStatusManualReview ConflictStatus = "MANUAL_REVIEW"
	ConflictStatusResolved     ConflictStatus = "RESOLVED"
	ConflictStatusRejected     ConflictStatus = "REJECTED"
	ConflictStatusWaived       ConflictStatus = "WAIVED"
)

type ConflictResolutionStrategy string

const (
	ConflictResolutionAcceptERPVersion        ConflictResolutionStrategy = "ACCEPT_ERP_VERSION"
	ConflictResolutionKeepAvolexVersion       ConflictResolutionStrategy = "KEEP_AVOLEX_EXECUTION_VERSION"
	ConflictResolutionCancelRemainingQuantity ConflictResolutionStrategy = "CANCEL_REMAINING_QUANTITY"
	ConflictResolutionCreateAdjustment        ConflictResolutionStrategy = "CREATE_ADJUSTMENT"
	ConflictResolutionCompensatingDocument    ConflictResolutionStrategy = "CREATE_COMPENSATING_DOCUMENT"
	ConflictResolutionRetrySynchronization    ConflictResolutionStrategy = "RETRY_SYNCHRONIZATION"
	ConflictResolutionSupervisorWaiver        ConflictResolutionStrategy = "SUPERVISOR_WAIVER"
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
	ID                   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	ERPType              ERPType   `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ObjectType           string    `gorm:"type:varchar(80);not null" json:"object_type"`
	Operation            string    `gorm:"type:varchar(50);not null" json:"operation"`
	ReferenceType        string    `gorm:"type:varchar(120)" json:"reference_type,omitempty"`
	ReferenceID          *uuid.UUID
	Payload              []byte    `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`
	JobStatus            JobStatus `gorm:"type:varchar(40);not null;default:'QUEUED'" json:"job_status"`
	Priority             int       `gorm:"not null;default:100" json:"priority"`
	RetryCount           int       `gorm:"not null;default:0" json:"retry_count"`
	MaxRetries           int       `gorm:"not null;default:3" json:"max_retries"`
	NextRetryAt          *time.Time
	LockedBy             string
	LockedAt             *time.Time
	IdempotencyKey       string     `gorm:"type:varchar(255)" json:"idempotency_key,omitempty"`
	ProcessingLeaseUntil *time.Time `gorm:"type:timestamptz" json:"processing_lease_until,omitempty"`
	LastAttemptAt        *time.Time `gorm:"type:timestamptz" json:"last_attempt_at,omitempty"`
	DLQReason            string     `gorm:"type:text" json:"dlq_reason,omitempty"`
	ReplayedFromJobID    *uuid.UUID `gorm:"type:uuid" json:"replayed_from_job_id,omitempty"`
	ReplayedBy           *uuid.UUID `gorm:"type:uuid" json:"replayed_by,omitempty"`
	ReplayedAt           *time.Time `gorm:"type:timestamptz" json:"replayed_at,omitempty"`
	LastError            string
	CreatedAt            time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt            time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (Job) TableName() string { return "integration.erp_job_queue" }

type ReplayAuditLog struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	SourceJobID    *uuid.UUID `gorm:"type:uuid" json:"source_job_id,omitempty"`
	ReplayJobID    *uuid.UUID `gorm:"type:uuid" json:"replay_job_id,omitempty"`
	SourceErrorID  *uuid.UUID `gorm:"type:uuid" json:"source_error_id,omitempty"`
	Operation      string     `gorm:"type:varchar(80);not null" json:"operation"`
	ObjectType     string     `gorm:"type:varchar(80)" json:"object_type,omitempty"`
	IdempotencyKey string     `gorm:"type:varchar(255)" json:"idempotency_key,omitempty"`
	ReplayReason   string     `gorm:"type:text" json:"replay_reason,omitempty"`
	ReplayedBy     *uuid.UUID `gorm:"type:uuid" json:"replayed_by,omitempty"`
	ReplayedAt     time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"replayed_at"`
	Payload        []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"payload"`
}

func (ReplayAuditLog) TableName() string { return "integration.erp_replay_audit_logs" }

type SyncLog struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID    *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	ERPType        ERPType    `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ObjectType     string     `gorm:"type:varchar(80)" json:"object_type,omitempty"`
	Direction      string     `gorm:"type:varchar(30)" json:"direction,omitempty"`
	ReferenceType  string     `gorm:"type:varchar(120)" json:"reference_type,omitempty"`
	ReferenceID    *uuid.UUID
	ExternalDocNo  string    `gorm:"type:varchar(120)" json:"external_doc_no,omitempty"`
	LocalDocNo     string    `gorm:"type:varchar(120)" json:"local_doc_no,omitempty"`
	CorrelationID  string    `gorm:"type:varchar(120)" json:"correlation_id,omitempty"`
	IdempotencyKey string    `gorm:"type:varchar(255)" json:"idempotency_key,omitempty"`
	Status         string    `gorm:"type:varchar(40);not null" json:"status"`
	StartedAt      time.Time `gorm:"type:timestamptz;not null;default:now()" json:"started_at"`
	FinishedAt     *time.Time
	DurationMS     *int64
	Summary        []byte `gorm:"type:jsonb;not null;default:'{}'" json:"summary"`
	ErrorMessage   string
}

func (SyncLog) TableName() string { return "integration.erp_sync_logs" }

type ErrorLog struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID   *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	ERPType       ERPType    `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ConnectionID  *uuid.UUID
	JobID         *uuid.UUID
	ObjectType    string `gorm:"type:varchar(80)" json:"object_type,omitempty"`
	Direction     string `gorm:"type:varchar(30)" json:"direction,omitempty"`
	ExternalDocNo string `gorm:"type:varchar(120)" json:"external_doc_no,omitempty"`
	LocalDocNo    string `gorm:"type:varchar(120)" json:"local_doc_no,omitempty"`
	CorrelationID string `gorm:"type:varchar(120)" json:"correlation_id,omitempty"`
	ErrorCode     string
	ErrorType     string `gorm:"type:varchar(80);not null" json:"error_type"`
	ErrorMessage  string `gorm:"type:text;not null" json:"error_message"`
	ErrorPayload  []byte `gorm:"type:jsonb;not null;default:'{}'" json:"error_payload"`
	Resolved      bool   `gorm:"not null;default:false" json:"resolved"`
	ResolvedBy    *uuid.UUID
	ResolvedAt    *time.Time
	CreatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ErrorLog) TableName() string { return "integration.erp_error_logs" }

type PayloadLog struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID     *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	ERPType         ERPType    `gorm:"column:erp_type;type:varchar(50);not null" json:"erp_type"`
	ConnectionID    *uuid.UUID
	JobID           *uuid.UUID
	ObjectType      string `gorm:"type:varchar(80)" json:"object_type,omitempty"`
	Direction       string `gorm:"type:varchar(30);not null" json:"direction"`
	ExternalDocNo   string `gorm:"type:varchar(120)" json:"external_doc_no,omitempty"`
	LocalDocNo      string `gorm:"type:varchar(120)" json:"local_doc_no,omitempty"`
	CorrelationID   string `gorm:"type:varchar(120)" json:"correlation_id,omitempty"`
	IdempotencyKey  string `gorm:"type:varchar(255)" json:"idempotency_key,omitempty"`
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
	WarehouseID        *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	AdapterType        ERPType    `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	ExternalObjectType string     `gorm:"type:varchar(80);not null" json:"external_object_type"`
	ExternalDocEntry   string     `gorm:"type:varchar(120)" json:"external_doc_entry,omitempty"`
	ExternalDocNo      string     `gorm:"type:varchar(120);not null" json:"external_doc_no"`
	ExternalDocNum     string     `gorm:"type:varchar(120)" json:"external_doc_num,omitempty"`
	ExternalLineNum    *int       `gorm:"type:int" json:"external_line_num,omitempty"`
	SourceDocumentNo   string     `gorm:"type:varchar(120)" json:"source_document_no,omitempty"`
	TargetDocumentNo   string     `gorm:"type:varchar(120)" json:"target_document_no,omitempty"`
	Direction          string     `gorm:"type:varchar(30);not null" json:"direction"`
	CorrelationID      string     `gorm:"type:varchar(120)" json:"correlation_id,omitempty"`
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

type ReconciliationRun struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID   *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	AdapterType   ERPType    `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	Scope         string     `gorm:"type:varchar(40);not null" json:"scope"`
	Status        string     `gorm:"type:varchar(40);not null" json:"status"`
	StartedAt     time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"started_at"`
	FinishedAt    *time.Time `gorm:"type:timestamptz" json:"finished_at,omitempty"`
	TotalItems    int        `gorm:"not null;default:0" json:"total_items"`
	MismatchCount int        `gorm:"not null;default:0" json:"mismatch_count"`
	ErrorMessage  string     `gorm:"type:text" json:"error_message,omitempty"`
	TriggeredBy   *uuid.UUID `gorm:"type:uuid" json:"triggered_by,omitempty"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ReconciliationRun) TableName() string { return "integration.erp_reconciliation_runs" }

type ReconciliationItem struct {
	ID                 uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RunID              uuid.UUID            `gorm:"type:uuid;not null" json:"run_id"`
	TenantID           uuid.UUID            `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID        *uuid.UUID           `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	AdapterType        ERPType              `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	ReconciliationType string               `gorm:"type:varchar(80);not null" json:"reconciliation_type"`
	Status             ReconciliationStatus `gorm:"type:varchar(40);not null" json:"status"`
	Severity           string               `gorm:"type:varchar(20);not null;default:'INFO'" json:"severity"`
	ExternalObjectType string               `gorm:"type:varchar(80)" json:"external_object_type,omitempty"`
	ExternalDocNo      string               `gorm:"type:varchar(120)" json:"external_doc_no,omitempty"`
	ExternalLineNo     *int                 `gorm:"type:int" json:"external_line_no,omitempty"`
	SourceDocumentNo   string               `gorm:"type:varchar(120)" json:"source_document_no,omitempty"`
	TargetDocumentNo   string               `gorm:"type:varchar(120)" json:"target_document_no,omitempty"`
	LocalObjectType    string               `gorm:"type:varchar(120)" json:"local_object_type,omitempty"`
	LocalObjectID      *uuid.UUID           `gorm:"type:uuid" json:"local_object_id,omitempty"`
	AvolexEntityType   string               `gorm:"type:varchar(120)" json:"avolex_entity_type,omitempty"`
	AvolexEntityID     *uuid.UUID           `gorm:"type:uuid" json:"avolex_entity_id,omitempty"`
	ExpectedQuantity   *float64             `gorm:"type:numeric(18,4)" json:"expected_quantity,omitempty"`
	ActualQuantity     *float64             `gorm:"type:numeric(18,4)" json:"actual_quantity,omitempty"`
	DeltaQuantity      *float64             `gorm:"type:numeric(18,4)" json:"delta_quantity,omitempty"`
	Message            string               `gorm:"type:text" json:"message,omitempty"`
	Details            []byte               `gorm:"type:jsonb;not null;default:'{}'" json:"details"`
	ResolvedBy         *uuid.UUID           `gorm:"type:uuid" json:"resolved_by,omitempty"`
	ResolvedAt         *time.Time           `gorm:"type:timestamptz" json:"resolved_at,omitempty"`
	ResolutionNotes    string               `gorm:"type:text" json:"resolution_notes,omitempty"`
	CreatedAt          time.Time            `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time            `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ReconciliationItem) TableName() string { return "integration.erp_reconciliation_items" }

type ERPConflict struct {
	ID                 uuid.UUID                  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID                  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID        *uuid.UUID                 `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	AdapterType        ERPType                    `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	ConflictType       string                     `gorm:"type:varchar(100);not null" json:"conflict_type"`
	Status             ConflictStatus             `gorm:"type:varchar(40);not null;default:'OPEN'" json:"status"`
	Severity           string                     `gorm:"type:varchar(20);not null;default:'HIGH'" json:"severity"`
	DedupeKey          string                     `gorm:"type:varchar(300);not null" json:"dedupe_key"`
	ExternalObjectType string                     `gorm:"type:varchar(80)" json:"external_object_type,omitempty"`
	ExternalDocNo      string                     `gorm:"type:varchar(120)" json:"external_doc_no,omitempty"`
	ExternalLineNo     *int                       `gorm:"type:int" json:"external_line_no,omitempty"`
	SourceDocumentNo   string                     `gorm:"type:varchar(120)" json:"source_document_no,omitempty"`
	TargetDocumentNo   string                     `gorm:"type:varchar(120)" json:"target_document_no,omitempty"`
	LocalObjectType    string                     `gorm:"type:varchar(120)" json:"local_object_type,omitempty"`
	LocalObjectID      *uuid.UUID                 `gorm:"type:uuid" json:"local_object_id,omitempty"`
	AvolexEntityType   string                     `gorm:"type:varchar(120)" json:"avolex_entity_type,omitempty"`
	AvolexEntityID     *uuid.UUID                 `gorm:"type:uuid" json:"avolex_entity_id,omitempty"`
	Reason             string                     `gorm:"type:text;not null" json:"reason"`
	ResolutionStrategy ConflictResolutionStrategy `gorm:"type:varchar(80)" json:"resolution_strategy,omitempty"`
	ResolutionNotes    string                     `gorm:"type:text" json:"resolution_notes,omitempty"`
	BeforeSnapshot     []byte                     `gorm:"type:jsonb;not null;default:'{}'" json:"before_snapshot"`
	AfterSnapshot      []byte                     `gorm:"type:jsonb;not null;default:'{}'" json:"after_snapshot"`
	ResolvedBy         *uuid.UUID                 `gorm:"type:uuid" json:"resolved_by,omitempty"`
	ResolvedAt         *time.Time                 `gorm:"type:timestamptz" json:"resolved_at,omitempty"`
	CreatedAt          time.Time                  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time                  `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ERPConflict) TableName() string { return "integration.erp_conflicts" }

type ERPConflictAuditLog struct {
	ID                 uuid.UUID                  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID                  `gorm:"type:uuid;not null" json:"tenant_id"`
	ConflictID         uuid.UUID                  `gorm:"type:uuid;not null" json:"conflict_id"`
	Action             string                     `gorm:"type:varchar(80);not null" json:"action"`
	FromStatus         ConflictStatus             `gorm:"type:varchar(40)" json:"from_status,omitempty"`
	ToStatus           ConflictStatus             `gorm:"type:varchar(40)" json:"to_status,omitempty"`
	ResolutionStrategy ConflictResolutionStrategy `gorm:"type:varchar(80)" json:"resolution_strategy,omitempty"`
	Notes              string                     `gorm:"type:text" json:"notes,omitempty"`
	ActorID            *uuid.UUID                 `gorm:"type:uuid" json:"actor_id,omitempty"`
	BeforeSnapshot     []byte                     `gorm:"type:jsonb;not null;default:'{}'" json:"before_snapshot"`
	AfterSnapshot      []byte                     `gorm:"type:jsonb;not null;default:'{}'" json:"after_snapshot"`
	CreatedAt          time.Time                  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ERPConflictAuditLog) TableName() string { return "integration.erp_conflict_audit_logs" }

type SyncCheckpoint struct {
	ID                       uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID                 uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID              *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	AdapterType              ERPType    `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	ObjectType               string     `gorm:"type:varchar(80);not null" json:"object_type"`
	SyncDirection            string     `gorm:"type:varchar(30);not null;default:'inbound'" json:"sync_direction"`
	LastSuccessfulSyncAt     *time.Time `gorm:"type:timestamptz" json:"last_successful_sync_at,omitempty"`
	ExternalHighWaterMark    *time.Time `gorm:"type:timestamptz" json:"external_high_water_mark,omitempty"`
	PaginationCursor         string     `gorm:"type:text" json:"pagination_cursor,omitempty"`
	ContinuationToken        string     `gorm:"type:text" json:"continuation_token,omitempty"`
	PendingHighWaterMark     *time.Time `gorm:"type:timestamptz" json:"pending_high_water_mark,omitempty"`
	PendingCursor            string     `gorm:"type:text" json:"pending_cursor,omitempty"`
	PendingContinuationToken string     `gorm:"type:text" json:"pending_continuation_token,omitempty"`
	LastStartedAt            *time.Time `gorm:"type:timestamptz" json:"last_started_at,omitempty"`
	LastCompletedAt          *time.Time `gorm:"type:timestamptz" json:"last_completed_at,omitempty"`
	LastStatus               string     `gorm:"type:varchar(40);not null;default:'IDLE'" json:"last_status"`
	LastError                string     `gorm:"type:text" json:"last_error,omitempty"`
	ProcessedCount           int        `gorm:"not null;default:0" json:"processed_count"`
	DuplicateCount           int        `gorm:"not null;default:0" json:"duplicate_count"`
	CreatedAt                time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt                time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (SyncCheckpoint) TableName() string { return "integration.erp_sync_checkpoints" }

type SyncSetting struct {
	ID                      uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID                uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	WarehouseID             *uuid.UUID `gorm:"type:uuid" json:"warehouse_id,omitempty"`
	AdapterType             ERPType    `gorm:"column:adapter_type;type:varchar(50);not null" json:"adapter_type"`
	ObjectType              string     `gorm:"type:varchar(80);not null" json:"object_type"`
	SyncBatchSize           int        `gorm:"not null;default:100" json:"sync_batch_size"`
	SyncOverlapMinutes      int        `gorm:"not null;default:10" json:"sync_overlap_minutes"`
	SyncTimeoutSeconds      int        `gorm:"not null;default:60" json:"sync_timeout_seconds"`
	SyncMaxPages            int        `gorm:"not null;default:10" json:"sync_max_pages"`
	SyncObjectEnabled       bool       `gorm:"not null;default:true" json:"sync_object_enabled"`
	CancellationSyncPolicy  string     `gorm:"type:varchar(40);not null;default:'MARK_CANCELLED'" json:"cancellation_sync_policy"`
	ManualFullResyncAllowed bool       `gorm:"not null;default:true" json:"manual_full_resync_allowed"`
	CreatedAt               time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt               time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (SyncSetting) TableName() string { return "integration.erp_sync_settings" }

type OperationalMetrics struct {
	TenantID                    uuid.UUID  `json:"tenant_id"`
	AdapterType                 ERPType    `json:"adapter_type"`
	SyncSuccessCount            int64      `json:"sync_success_count"`
	SyncFailureCount            int64      `json:"sync_failure_count"`
	SyncSuccessRate             float64    `json:"sync_success_rate"`
	SyncFailureRate             float64    `json:"sync_failure_rate"`
	AverageLatencyMS            float64    `json:"average_latency_ms"`
	P95LatencyMS                float64    `json:"p95_latency_ms"`
	P99LatencyMS                float64    `json:"p99_latency_ms"`
	QueueDepth                  int64      `json:"queue_depth"`
	OldestQueuedJobAgeSeconds   float64    `json:"oldest_queued_job_age_seconds"`
	RetryCount                  int64      `json:"retry_count"`
	DLQCount                    int64      `json:"dlq_count"`
	ReconciliationMismatchCount int64      `json:"reconciliation_mismatch_count"`
	UnknownResultCount          int64      `json:"unknown_result_count"`
	CheckpointLagSeconds        float64    `json:"checkpoint_lag_seconds"`
	DocumentsProcessedPerMinute float64    `json:"documents_processed_per_minute"`
	AdapterHealth               string     `json:"adapter_health"`
	LastSuccessfulPullAt        *time.Time `json:"last_successful_pull_at,omitempty"`
	LastSuccessfulPushAt        *time.Time `json:"last_successful_push_at,omitempty"`
	SchedulerHealth             string     `json:"scheduler_health"`
	WorkerHeartbeatHealth       string     `json:"worker_heartbeat_health"`
	QueueHealth                 string     `json:"queue_health"`
	ERPConnectivityHealth       string     `json:"erp_connectivity_health"`
	GeneratedAt                 time.Time  `json:"generated_at"`
}
