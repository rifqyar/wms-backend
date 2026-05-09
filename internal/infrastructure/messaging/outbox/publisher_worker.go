package messaging

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// EventHandler processes a published outbox event payload.
type EventHandler func(ctx context.Context, record *OutboxRecord) error

// PublisherWorker polls the outbox table and dispatches pending events.
// It uses SKIP LOCKED to allow multiple worker instances to run concurrently
// without conflicting over the same records.
type PublisherWorker struct {
	repo     *OutboxRepository
	handlers map[string]EventHandler
	log      *zap.Logger
	interval time.Duration
	batchSize int
}

// NewPublisherWorker creates a new outbox publisher worker.
func NewPublisherWorker(
	repo *OutboxRepository,
	log *zap.Logger,
	interval time.Duration,
	batchSize int,
) *PublisherWorker {
	return &PublisherWorker{
		repo:      repo,
		handlers:  make(map[string]EventHandler),
		log:       log,
		interval:  interval,
		batchSize: batchSize,
	}
}

// RegisterHandler registers an event handler for a specific event type.
func (w *PublisherWorker) RegisterHandler(eventType string, handler EventHandler) {
	w.handlers[eventType] = handler
}

// Run starts the polling loop. It blocks until ctx is cancelled.
func (w *PublisherWorker) Run(ctx context.Context) {
	w.log.Info("outbox publisher worker started",
		zap.Duration("interval", w.interval),
		zap.Int("batch_size", w.batchSize),
	)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.log.Info("outbox publisher worker stopping")
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

// processBatch fetches and dispatches a batch of pending outbox records.
func (w *PublisherWorker) processBatch(ctx context.Context) {
	records, err := w.repo.FetchPending(ctx, w.batchSize)
	if err != nil {
		w.log.Error("outbox: fetch pending failed", zap.Error(err))
		return
	}

	for _, record := range records {
		w.dispatch(ctx, record)
	}
}

// dispatch routes a single outbox record to its registered handler.
func (w *PublisherWorker) dispatch(ctx context.Context, record *OutboxRecord) {
	handler, ok := w.handlers[record.EventType]
	if !ok {
		w.log.Warn("outbox: no handler registered",
			zap.String("event_type", record.EventType),
			zap.String("record_id", record.ID),
		)
		return
	}

	if err := handler(ctx, record); err != nil {
		w.log.Error("outbox: handler failed",
			zap.String("record_id", record.ID),
			zap.String("event_type", record.EventType),
			zap.Int("retry_count", record.RetryCount),
			zap.Error(err),
		)
		_ = w.repo.MarkFailed(ctx, record.ID, err.Error())
		return
	}

	if err := w.repo.MarkPublished(ctx, record.ID); err != nil {
		w.log.Error("outbox: mark published failed",
			zap.String("record_id", record.ID),
			zap.Error(err),
		)
	}
}
