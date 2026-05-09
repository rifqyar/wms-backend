package messaging

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Handler adalah fungsi yang akan mengeksekusi event
type Handler func(ctx context.Context, event Event) error

// InProcessBus adalah event bus sederhana di dalam memory yang thread-safe
type InProcessBus struct {
	handlers map[string][]Handler
	mu       sync.RWMutex
	log      *zap.Logger
}

// NewInProcessBus membuat instance baru InProcessBus
func NewInProcessBus(log *zap.Logger) *InProcessBus {
	return &InProcessBus{
		handlers: make(map[string][]Handler),
		log:      log,
	}
}

// Subscribe mendaftarkan handler untuk mendengarkan event tertentu
func (b *InProcessBus) Subscribe(eventName string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventName] = append(b.handlers[eventName], handler)
	b.log.Debug("Subscribed to event", zap.String("event", eventName))
}

// Publish mem-broadcast event ke semua handler yang terdaftar
func (b *InProcessBus) Publish(ctx context.Context, events ...Event) error {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, event := range events {
		handlers, exists := b.handlers[event.EventName()]
		if !exists {
			b.log.Debug("No handlers registered for event", zap.String("event", event.EventName()))
			continue
		}

		for _, handle := range handlers {
			// Eksekusi handler
			if err := handle(ctx, event); err != nil {
				b.log.Error("Failed to handle event",
					zap.String("event", event.EventName()),
					zap.Error(err),
				)
				return fmt.Errorf("handler failed for event %s: %w", event.EventName(), err)
			}
		}
	}

	return nil
}
