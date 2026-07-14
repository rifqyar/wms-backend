package domain

import (
	"time"

	"github.com/google/uuid"
)

type AlertType string

const (
	AlertTypeLowStock              AlertType = "LOW_STOCK"
	AlertTypeCriticalStock         AlertType = "CRITICAL_STOCK"
	AlertTypeNegativeInventory     AlertType = "NEGATIVE_INVENTORY"
	AlertTypeExpiringInventory     AlertType = "EXPIRING_INVENTORY"
	AlertTypeBackorderCreated      AlertType = "BACKORDER_CREATED"
	AlertTypeBackorderAging        AlertType = "BACKORDER_AGING"
	AlertTypeSLABreachRisk         AlertType = "SLA_BREACH_RISK"
	AlertTypeSLABreached           AlertType = "SLA_BREACHED"
	AlertTypeShipmentDelay         AlertType = "SHIPMENT_DELAY"
	AlertTypeShipmentException     AlertType = "SHIPMENT_EXCEPTION"
	AlertTypeReplenishmentRequired AlertType = "REPLENISHMENT_REQUIRED"
	AlertTypeWaveStuck             AlertType = "WAVE_STUCK"
	AlertTypePickingStuck          AlertType = "PICKING_STUCK"
	AlertTypePackingStuck          AlertType = "PACKING_STUCK"
	AlertTypeFailedIntegration     AlertType = "FAILED_INTEGRATION"
	AlertTypeFailedEvent           AlertType = "FAILED_EVENT"
	AlertTypeDLQMessage            AlertType = "DLQ_MESSAGE"
	AlertTypeWorkerOffline         AlertType = "WORKER_OFFLINE"
	AlertTypeInvoiceOverdue        AlertType = "INVOICE_OVERDUE"
	AlertTypePaymentOverdue        AlertType = "PAYMENT_OVERDUE"
	AlertTypeERPConnectionDown     AlertType = "ERP_CONNECTION_DOWN"
	AlertTypeERPAuthFailed         AlertType = "ERP_AUTH_FAILED"
	AlertTypeERPSchedulerStopped   AlertType = "ERP_SCHEDULER_STOPPED"
	AlertTypeERPSyncFailed         AlertType = "ERP_SYNC_FAILED"
	AlertTypeERPRetryOverLimit     AlertType = "ERP_RETRY_OVER_LIMIT"
	AlertTypeERPSyncLag            AlertType = "ERP_SYNC_LAG"
	AlertTypeERPQueueBacklog       AlertType = "ERP_QUEUE_BACKLOG"
	AlertTypeERPReconMismatch      AlertType = "ERP_RECONCILIATION_MISMATCH"
	AlertTypeERPUnknownResult      AlertType = "ERP_UNKNOWN_RESULT"
	AlertTypeERPDLQGrowing         AlertType = "ERP_DLQ_GROWING"
	AlertTypeERPCheckpointStalled  AlertType = "ERP_CHECKPOINT_STALLED"
	AlertTypeERPPOImportFailed     AlertType = "ERP_PO_IMPORT_FAILED"
	AlertTypeERPDOImportFailed     AlertType = "ERP_DO_IMPORT_FAILED"
	AlertTypeERPGRPostFailed       AlertType = "ERP_GR_POST_FAILED"
	AlertTypeERPPODPostFailed      AlertType = "ERP_POD_POST_FAILED"
	AlertTypeERPMappingFailed      AlertType = "ERP_MAPPING_FAILED"
	AlertTypeERPDuplicateBlocked   AlertType = "ERP_DUPLICATE_BLOCKED"
	AlertTypeERPRetryLimitExceeded AlertType = "ERP_RETRY_LIMIT_EXCEEDED"
)

type AlertSeverity string

const (
	AlertSeverityInfo     AlertSeverity = "INFO"
	AlertSeverityWarning  AlertSeverity = "WARNING"
	AlertSeverityHigh     AlertSeverity = "HIGH"
	AlertSeverityCritical AlertSeverity = "CRITICAL"
)

type AlertStatus string

const (
	AlertStatusOpen         AlertStatus = "OPEN"
	AlertStatusAcknowledged AlertStatus = "ACKNOWLEDGED"
	AlertStatusResolved     AlertStatus = "RESOLVED"
	AlertStatusDismissed    AlertStatus = "DISMISSED"
)

// Alert is the Alert Center CQRS read model.
// Table: projection.alerts
// De-duplication is enforced for active alerts by dedupe_key per tenant and warehouse.
type Alert struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null;index:idx_projection_alerts_scope_status,priority:1"`
	WarehouseID *uuid.UUID `gorm:"type:uuid;index:idx_projection_alerts_scope_status,priority:2"`

	AlertType AlertType     `gorm:"type:varchar(50);not null;index:idx_projection_alerts_type_status,priority:2"`
	Severity  AlertSeverity `gorm:"type:varchar(20);not null;index:idx_projection_alerts_scope_status,priority:4"`

	EntityType string `gorm:"type:varchar(80);not null"`
	EntityID   string `gorm:"type:varchar(120);not null"`
	DedupeKey  string `gorm:"type:varchar(220);not null"`

	Title       string `gorm:"type:varchar(180);not null"`
	Description string `gorm:"type:text;not null;default:''"`
	Metadata    []byte `gorm:"type:jsonb;not null;default:'{}'"`

	Status AlertStatus `gorm:"type:varchar(20);not null;default:'OPEN';index:idx_projection_alerts_scope_status,priority:3;index:idx_projection_alerts_type_status,priority:3"`

	CreatedAt       time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt       time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	AcknowledgedAt  *time.Time `gorm:"type:timestamptz"`
	ResolvedAt      *time.Time `gorm:"type:timestamptz"`
	DismissedAt     *time.Time `gorm:"type:timestamptz"`
	LastTriggeredAt time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	OccurrenceCount int        `gorm:"type:int;not null;default:1"`
}

func (Alert) TableName() string { return "projection.alerts" }
