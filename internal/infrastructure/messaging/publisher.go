package messaging

import (
	"context"
)

// Event merepresentasikan base domain event
type Event interface {
	EventName() string
	AggregateID() string
	Payload() interface{}
}

// Publisher mendefinisikan kontrak untuk mengirim event.
// Nantinya bisa diimplementasikan oleh InProcessBus, Outbox Pattern, atau RabbitMQ/Kafka.
type Publisher interface {
	Publish(ctx context.Context, events ...Event) error
}
