// Package messaging provides the outbox pattern models for reliable event delivery.
package messaging

import (
	"time"
)

// OutboxStatus represents the delivery state of an outbox record.
type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "pending"
	OutboxStatusPublished OutboxStatus = "published"
	OutboxStatusFailed    OutboxStatus = "failed"
	OutboxStatusDead      OutboxStatus = "dead" // exceeded max retries
)

// OutboxRecord represents a transactional outbox entry.
// It is persisted in the same transaction as the domain write,
// guaranteeing at-least-once delivery of domain events.
type OutboxRecord struct {
	ID            string       `gorm:"type:uuid;primaryKey"`
	TenantID      string       `gorm:"type:uuid;not null;index"`
	AggregateType string       `gorm:"type:varchar(100);not null"`
	AggregateID   string       `gorm:"type:uuid;not null"`
	EventType     string       `gorm:"type:varchar(150);not null"`
	Payload       []byte       `gorm:"type:jsonb;not null"`
	CorrelationID string       `gorm:"type:varchar(100)"`
	CausationID   string       `gorm:"type:varchar(100)"`
	Status        OutboxStatus `gorm:"type:varchar(20);not null;default:'pending';index"`
	RetryCount    int          `gorm:"default:0"`
	MaxRetries    int          `gorm:"default:5"`
	LastError     string       `gorm:"type:text"`
	PublishedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// TableName sets the table name for GORM.
func (OutboxRecord) TableName() string { return "outbox_records" }

// CanRetry returns true if the record has not exceeded its retry limit.
func (r *OutboxRecord) CanRetry() bool {
	return r.RetryCount < r.MaxRetries
}

// IsDead returns true if the record is in the dead-letter state.
func (r *OutboxRecord) IsDead() bool {
	return r.Status == OutboxStatusDead
}
