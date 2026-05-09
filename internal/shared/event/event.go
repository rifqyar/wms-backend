// Package event provides the domain event abstractions for the WMS platform.
// All domain events must implement the DomainEvent interface.
package event

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent is the base interface for all domain events.
// Events are immutable value objects — they describe something that happened.
type DomainEvent interface {
	// EventID returns the unique event identifier.
	EventID() string
	// EventType returns the event type name (e.g. "inventory.stock_reserved").
	EventType() string
	// OccurredAt returns the UTC timestamp when the event occurred.
	OccurredAt() time.Time
	// AggregateID returns the ID of the originating aggregate.
	AggregateID() string
	// AggregateType returns the type name of the originating aggregate.
	AggregateType() string
	// Metadata returns correlation and causation metadata.
	Metadata() Metadata
}

// BaseEvent provides a default implementation of DomainEvent fields.
// Embed this in concrete event structs.
type BaseEvent struct {
	id            string
	eventType     string
	occurredAt    time.Time
	aggregateID   string
	aggregateType string
	metadata      Metadata
}

// NewBaseEvent constructs a BaseEvent with a new UUID and current timestamp.
func NewBaseEvent(
	eventType, aggregateType, aggregateID string,
	meta Metadata,
) BaseEvent {
	return BaseEvent{
		id:            uuid.NewString(),
		eventType:     eventType,
		occurredAt:    time.Now().UTC(),
		aggregateID:   aggregateID,
		aggregateType: aggregateType,
		metadata:      meta,
	}
}

func (e BaseEvent) EventID() string       { return e.id }
func (e BaseEvent) EventType() string     { return e.eventType }
func (e BaseEvent) OccurredAt() time.Time { return e.occurredAt }
func (e BaseEvent) AggregateID() string   { return e.aggregateID }
func (e BaseEvent) AggregateType() string { return e.aggregateType }
func (e BaseEvent) Metadata() Metadata    { return e.metadata }

// ---- Event Store Abstraction -------------------------------------------

// Store defines the interface for persisting and replaying domain events.
// Enables event sourcing patterns when needed.
type Store interface {
	// Append persists one or more domain events atomically.
	Append(events ...DomainEvent) error
	// Load retrieves all events for a specific aggregate.
	Load(aggregateType, aggregateID string) ([]DomainEvent, error)
}
