// Package domain contains the event sourcing and event bus domain models.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Consume / Delivery Status -----------------------------------------

type ConsumeStatus int16

const (
	ConsumeStatusPending  ConsumeStatus = 0
	ConsumeStatusConsumed ConsumeStatus = 1
	ConsumeStatusFailed   ConsumeStatus = 2
)

type DeliveryStatus int16

const (
	DeliveryStatusPending   DeliveryStatus = 0
	DeliveryStatusDelivered DeliveryStatus = 1
	DeliveryStatusFailed    DeliveryStatus = 2
)

type RetryStatus int16

const (
	RetryStatusPending  RetryStatus = 0
	RetryStatusRetried  RetryStatus = 1
	RetryStatusExhausted RetryStatus = 2
)

// EventStoreEntry represents an event in the event store (event sourcing).
// Table: event.event_store
type EventStoreEntry struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID         *uuid.UUID `gorm:"type:uuid"`
	EventID          uuid.UUID  `gorm:"type:uuid;not null;default:gen_random_uuid();uniqueIndex"`
	EventType        string     `gorm:"type:varchar(150);not null"`
	AggregateType    string     `gorm:"type:varchar(100);not null"`
	AggregateID      uuid.UUID  `gorm:"type:uuid;not null"`
	AggregateVersion int64      `gorm:"default:1"`
	CorrelationID    *uuid.UUID `gorm:"type:uuid"`
	CausationID      *uuid.UUID `gorm:"type:uuid"`
	EventPayload     []byte     `gorm:"type:jsonb;not null"`
	Metadata         []byte     `gorm:"type:jsonb"`
	OccurredAt       time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	CreatedBy        *uuid.UUID `gorm:"type:uuid"`
}

func (EventStoreEntry) TableName() string { return "event.event_store" }

// OutboxEvent is the event-schema-level outbox for publishing.
// Table: event.outbox_events
type OutboxEvent struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      *uuid.UUID `gorm:"type:uuid"`
	EventType     string    `gorm:"type:varchar(150);not null"`
	AggregateType string    `gorm:"type:varchar(100)"`
	AggregateID   *uuid.UUID `gorm:"type:uuid"`
	Payload       []byte    `gorm:"type:jsonb;not null"`
	PublishStatus int16     `gorm:"type:smallint;not null;default:0"`
	RetryCount    int       `gorm:"default:0"`
	NextRetryAt   *time.Time `gorm:"type:timestamptz"`
	PublishedAt   *time.Time `gorm:"type:timestamptz"`
	CreatedAt     time.Time  `gorm:"type:timestamptz;not null;default:now()"`
}

func (OutboxEvent) TableName() string { return "event.outbox_events" }

// EventSubscription registers a subscriber for specific event types.
// Table: event.event_subscriptions
type EventSubscription struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SubscriberName string    `gorm:"type:varchar(100);not null"`
	EventType      string    `gorm:"type:varchar(150);not null"`
	IsActive       bool      `gorm:"default:true"`
	CreatedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (EventSubscription) TableName() string { return "event.event_subscriptions" }

// EventConsumer tracks event consumption by each consumer.
// Table: event.event_consumers
type EventConsumer struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ConsumerName  string        `gorm:"type:varchar(100);not null"`
	EventID       uuid.UUID     `gorm:"type:uuid;not null"`
	ConsumeStatus ConsumeStatus `gorm:"type:smallint;default:0"`
	ConsumedAt    *time.Time    `gorm:"type:timestamptz"`
	RetryCount    int           `gorm:"default:0"`
	ErrorMessage  string        `gorm:"type:text"`
}

func (EventConsumer) TableName() string { return "event.event_consumers" }

// EventDeliveryLog records event delivery to target services.
// Table: event.event_delivery_logs
type EventDeliveryLog struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID         uuid.UUID      `gorm:"type:uuid;not null"`
	TargetService   string         `gorm:"type:varchar(100)"`
	DeliveryStatus  DeliveryStatus `gorm:"type:smallint;default:0"`
	ResponsePayload []byte         `gorm:"type:jsonb"`
	DeliveredAt     *time.Time     `gorm:"type:timestamptz"`
	CreatedAt       time.Time      `gorm:"type:timestamptz;default:now()"`
}

func (EventDeliveryLog) TableName() string { return "event.event_delivery_logs" }

// EventFailure records event processing failures for debugging.
// Table: event.event_failures
type EventFailure struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID       uuid.UUID `gorm:"type:uuid;not null"`
	ConsumerName  string    `gorm:"type:varchar(100)"`
	FailureReason string    `gorm:"type:text"`
	Payload       []byte    `gorm:"type:jsonb"`
	FailedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (EventFailure) TableName() string { return "event.event_failures" }

// EventRetry records retry attempts for failed events.
// Table: event.event_retries
type EventRetry struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID     uuid.UUID   `gorm:"type:uuid;not null"`
	RetryNo     int         `gorm:"default:0"`
	NextRetryAt *time.Time  `gorm:"type:timestamptz"`
	RetryStatus RetryStatus `gorm:"type:smallint;default:0"`
	CreatedAt   time.Time   `gorm:"type:timestamptz;default:now()"`
}

func (EventRetry) TableName() string { return "event.event_retries" }

// EventSnapshot stores aggregate snapshots for replay optimization.
// Table: event.event_snapshots
type EventSnapshot struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AggregateType    string    `gorm:"type:varchar(100);not null"`
	AggregateID      uuid.UUID `gorm:"type:uuid;not null"`
	AggregateVersion int64     `gorm:"not null"`
	SnapshotData     []byte    `gorm:"type:jsonb;not null"`
	CreatedAt        time.Time `gorm:"type:timestamptz;default:now()"`
}

func (EventSnapshot) TableName() string { return "event.event_snapshots" }
