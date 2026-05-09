package event

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Handler processes a domain event.
type Handler func(ctx context.Context, event DomainEvent) error

// Bus defines the in-process event bus interface.
type Bus interface {
	// Publish dispatches a domain event to all registered handlers.
	Publish(ctx context.Context, event DomainEvent) error
	// Subscribe registers a handler for a specific event type.
	Subscribe(eventType string, handler Handler)
}

// InProcessDispatcher is a synchronous, in-process event dispatcher.
// For a modular monolith, this is the primary event bus.
// Handlers run in the same goroutine as the publisher (synchronous delivery).
// For async delivery, wrap handler calls in goroutines or use the outbox pattern.
type InProcessDispatcher struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	log      *zap.Logger
}

// NewInProcessDispatcher creates a new synchronous event dispatcher.
func NewInProcessDispatcher(log *zap.Logger) *InProcessDispatcher {
	return &InProcessDispatcher{
		handlers: make(map[string][]Handler),
		log:      log,
	}
}

// Subscribe registers a handler for the given event type.
// Multiple handlers can be registered for the same event type.
func (d *InProcessDispatcher) Subscribe(eventType string, handler Handler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[eventType] = append(d.handlers[eventType], handler)
	d.log.Info("event handler registered", zap.String("event_type", eventType))
}

// Publish dispatches the event to all registered handlers synchronously.
// If any handler returns an error, publishing continues but errors are collected.
func (d *InProcessDispatcher) Publish(ctx context.Context, evt DomainEvent) error {
	d.mu.RLock()
	handlers := d.handlers[evt.EventType()]
	d.mu.RUnlock()

	if len(handlers) == 0 {
		d.log.Debug("event published with no handlers",
			zap.String("event_type", evt.EventType()),
		)
		return nil
	}

	var errs []error
	for _, h := range handlers {
		if err := h(ctx, evt); err != nil {
			d.log.Error("event handler error",
				zap.String("event_type", evt.EventType()),
				zap.String("event_id", evt.EventID()),
				zap.Error(err),
			)
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("event dispatch errors (%d/%d handlers failed): %v",
			len(errs), len(handlers), errs[0])
	}
	return nil
}
