package messaging

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.uber.org/zap"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	obs_domain "github.com/rifqyar/wms-backend/internal/observability/domain"
)

// ---- Prometheus Metrics for Outbox Processing ----

var (
	outboxProcessedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "outbox_processed_total",
			Help:      "Total number of outbox events successfully processed",
		},
		[]string{"event_type"},
	)

	outboxFailedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "outbox_failed_total",
			Help:      "Total number of outbox event processing failures",
		},
		[]string{"event_type"},
	)

	outboxDLQTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Namespace: "wms",
			Name:      "outbox_dlq_total",
			Help:      "Total number of outbox events moved to dead-letter queue",
		},
	)
)

// EventHandler processes a published outbox event payload.
type EventHandler func(ctx context.Context, record *int_domain.IntegrationOutbox) error

// DLQHandler processes records after they are moved to the dead-letter queue.
type DLQHandler func(ctx context.Context, record *obs_domain.DeadLetterQueue) error

// PublisherWorker polls the outbox table and dispatches pending events.
// It uses SKIP LOCKED to allow multiple worker instances to run concurrently
// without conflicting over the same records.
type PublisherWorker struct {
	repo        *OutboxRepository
	handlers    map[string][]EventHandler
	dlqHandlers []DLQHandler
	log         *zap.Logger
	interval    time.Duration
	batchSize   int
	workerName  string
}

// NewPublisherWorker creates a new outbox publisher worker.
func NewPublisherWorker(
	repo *OutboxRepository,
	log *zap.Logger,
	interval time.Duration,
	batchSize int,
) *PublisherWorker {
	return &PublisherWorker{
		repo:       repo,
		handlers:   make(map[string][]EventHandler),
		log:        log,
		interval:   interval,
		batchSize:  batchSize,
		workerName: "outbox_publisher",
	}
}

// RegisterHandler registers an event handler for a specific event type.
// Multiple handlers can be registered for the same event type.
func (w *PublisherWorker) RegisterHandler(eventType string, handler EventHandler) {
	w.handlers[eventType] = append(w.handlers[eventType], handler)
}

// RegisterDLQHandler registers a handler for dead-letter queue escalation.
func (w *PublisherWorker) RegisterDLQHandler(handler DLQHandler) {
	w.dlqHandlers = append(w.dlqHandlers, handler)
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
			// Mark heartbeat as inactive on shutdown
			_ = w.repo.UpsertHeartbeat(context.Background(), w.workerName, 0)
			return
		case <-ticker.C:
			// Emit heartbeat on every polling cycle
			_ = w.repo.UpsertHeartbeat(ctx, w.workerName, 1)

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

// dispatch routes a single outbox record to its registered handlers.
func (w *PublisherWorker) dispatch(ctx context.Context, record *int_domain.IntegrationOutbox) {
	handlers, ok := w.handlers[record.EventType]
	if !ok || len(handlers) == 0 {
		w.log.Debug("outbox: no handler registered; marking event published",
			zap.String("event_type", record.EventType),
			zap.String("record_id", record.ID.String()),
		)
		if err := w.repo.MarkPublished(ctx, record.ID); err != nil {
			w.log.Error("outbox: mark published failed",
				zap.String("record_id", record.ID.String()),
				zap.Error(err),
			)
		}
		return
	}

	var lastErr error
	for _, handler := range handlers {
		if err := handler(ctx, record); err != nil {
			lastErr = err
			w.log.Error("outbox: handler failed",
				zap.String("record_id", record.ID.String()),
				zap.String("event_type", record.EventType),
				zap.Int("retry_count", record.RetryCount),
				zap.Error(err),
			)
		}
	}

	if lastErr != nil {
		outboxFailedTotal.WithLabelValues(record.EventType).Inc()

		_ = w.repo.MarkFailed(ctx, record.ID, lastErr.Error())

		// DLQ escalation: if retry count was already at the limit, move to DLQ
		if record.RetryCount+1 >= 5 {
			w.escalateToDLQ(ctx, record, lastErr.Error())
		}
		return
	}

	// All handlers succeeded
	outboxProcessedTotal.WithLabelValues(record.EventType).Inc()

	if err := w.repo.MarkPublished(ctx, record.ID); err != nil {
		w.log.Error("outbox: mark published failed",
			zap.String("record_id", record.ID.String()),
			zap.Error(err),
		)
	}
}

// escalateToDLQ moves a permanently failed outbox record to the dead-letter queue.
func (w *PublisherWorker) escalateToDLQ(ctx context.Context, record *int_domain.IntegrationOutbox, errMsg string) {
	dlqPayload, _ := json.Marshal(map[string]any{
		"outbox_id":      record.ID,
		"event_type":     record.EventType,
		"aggregate_type": record.AggregateType,
		"aggregate_id":   record.AggregateID,
		"event_payload":  json.RawMessage(record.EventPayload),
		"retry_count":    record.RetryCount,
	})

	dlqRecord := &obs_domain.DeadLetterQueue{
		ID:           uuid.New(),
		SourceSystem: "outbox:" + record.EventType,
		Payload:      dlqPayload,
		ErrorMessage: errMsg,
		CreatedAt:    time.Now().UTC(),
	}

	if err := w.repo.InsertDLQ(ctx, dlqRecord); err != nil {
		w.log.Error("outbox: failed to insert into DLQ",
			zap.String("record_id", record.ID.String()),
			zap.Error(err),
		)
		return
	}

	outboxDLQTotal.Inc()
	for _, handler := range w.dlqHandlers {
		if err := handler(ctx, dlqRecord); err != nil {
			w.log.Error("outbox: dlq handler failed",
				zap.String("dlq_id", dlqRecord.ID.String()),
				zap.Error(err),
			)
		}
	}
	w.log.Warn("outbox: record moved to dead-letter queue",
		zap.String("record_id", record.ID.String()),
		zap.String("event_type", record.EventType),
	)
}
