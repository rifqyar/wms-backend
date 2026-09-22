// Package domain contains the integration messaging domain models.
package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// ---- Publish Status ----------------------------------------------------

type PublishStatus int16

const (
	PublishStatusPending   PublishStatus = 0
	PublishStatusPublished PublishStatus = 1
	PublishStatusFailed    PublishStatus = 2
)

// ---- Process Status ----------------------------------------------------

type ProcessStatus int16

const (
	ProcessStatusPending   ProcessStatus = 0
	ProcessStatusProcessed ProcessStatus = 1
	ProcessStatusFailed    ProcessStatus = 2
)

// IntegrationOutbox is the transactional outbox for guaranteed event delivery.
// Table: integration.integration_outbox
type IntegrationOutbox struct {
	ID            uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID    `gorm:"type:uuid;not null"`
	AggregateType string       `gorm:"type:varchar(50);not null"`
	AggregateID   uuid.UUID    `gorm:"type:uuid;not null"`
	EventType     string       `gorm:"type:varchar(100);not null"`
	EventPayload  shared.JSONB `gorm:"type:jsonb;not null"`
	PublishStatus PublishStatus `gorm:"type:smallint;default:0"`
	RetryCount    int          `gorm:"default:0"`
	CreatedAt     time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (IntegrationOutbox) TableName() string { return "integration.integration_outbox" }

// IntegrationInbox stores inbound messages from external systems.
// Table: integration.integration_inbox
type IntegrationInbox struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SourceSystem  string        `gorm:"type:varchar(100)"`
	MessageType   string        `gorm:"type:varchar(100)"`
	Payload       shared.JSONB  `gorm:"type:jsonb;not null"`
	ProcessStatus ProcessStatus `gorm:"type:smallint;default:0"`
	ReceivedAt    time.Time     `gorm:"type:timestamptz;default:now()"`
}

func (IntegrationInbox) TableName() string { return "integration.integration_inbox" }

// WebhookLog records outbound webhook delivery attempts.
// Table: integration.integration_webhook_logs
type WebhookLog struct {
	ID              uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WebhookURL      string       `gorm:"type:text;not null"`
	RequestPayload  shared.JSONB `gorm:"type:jsonb"`
	ResponsePayload shared.JSONB `gorm:"type:jsonb"`
	ResponseStatus  int          `gorm:"type:int"`
	CreatedAt       time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (WebhookLog) TableName() string { return "integration.integration_webhook_logs" }
