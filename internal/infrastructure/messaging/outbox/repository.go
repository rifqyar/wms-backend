package messaging

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	obs_domain "github.com/rifqyar/wms-backend/internal/observability/domain"
)

// OutboxRepository handles persistence of outbox records.
type OutboxRepository struct {
	db *gorm.DB
}

// NewOutboxRepository creates a new OutboxRepository.
func NewOutboxRepository(db *gorm.DB) *OutboxRepository {
	return &OutboxRepository{db: db}
}

// Save persists an outbox record. Must be called within the same transaction
// as the originating domain write to guarantee atomicity.
func (r *OutboxRepository) Save(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	if record == nil {
		return nil
	}
	if record.ID == uuid.Nil {
		record.ID = uuid.New()
	}
	payload := string(record.EventPayload)
	if payload == "" {
		payload = "{}"
	}
	return transaction.GetTx(ctx, r.db).Exec(`
		INSERT INTO integration.integration_outbox
			(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, ?, ?, NOW())`,
		record.ID, record.TenantID, record.AggregateType, record.AggregateID, record.EventType, payload, record.PublishStatus, record.RetryCount,
	).Error
}

// SaveBatch persists multiple outbox records in one INSERT.
func (r *OutboxRepository) SaveBatch(ctx context.Context, records []*int_domain.IntegrationOutbox) error {
	for _, record := range records {
		if err := r.Save(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

// FetchPending retrieves up to limit pending records, locking them for
// exclusive processing using SELECT FOR UPDATE SKIP LOCKED.
func (r *OutboxRepository) FetchPending(ctx context.Context, limit int) ([]*int_domain.IntegrationOutbox, error) {
	var records []*int_domain.IntegrationOutbox
	err := r.db.WithContext(ctx).
		Where("publish_status = ? AND retry_count < 5", int_domain.PublishStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Set("gorm:query_option", "FOR UPDATE SKIP LOCKED").
		Find(&records).Error
	return records, err
}

// MarkPublished marks an outbox record as successfully published.
func (r *OutboxRepository) MarkPublished(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&int_domain.IntegrationOutbox{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"publish_status": int_domain.PublishStatusPublished,
		}).Error
}

// MarkFailed increments retry count and records the last error.
// If max retries is exceeded, moves the record to dead-letter (Failed).
func (r *OutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE integration.integration_outbox SET
			retry_count = retry_count + 1,
			publish_status = CASE
				WHEN retry_count + 1 >= 5 THEN 2
				ELSE 0
			END
		WHERE id = ?
	`, id).Error
}

// ---- DLQ Operations ----

// FetchFailed retrieves outbox records that have permanently failed (publish_status = 2).
func (r *OutboxRepository) FetchFailed(ctx context.Context, limit int) ([]*int_domain.IntegrationOutbox, error) {
	var records []*int_domain.IntegrationOutbox
	err := r.db.WithContext(ctx).
		Where("publish_status = ?", int_domain.PublishStatusFailed).
		Order("created_at DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

// RetryFailed resets a failed outbox record back to Pending with retry_count = 0.
func (r *OutboxRepository) RetryFailed(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&int_domain.IntegrationOutbox{}).
		Where("id = ? AND publish_status = ?", id, int_domain.PublishStatusFailed).
		Updates(map[string]any{
			"publish_status": int_domain.PublishStatusPending,
			"retry_count":    0,
		}).Error
}

// InsertDLQ inserts a record into the dead-letter queue for manual inspection.
func (r *OutboxRepository) InsertDLQ(ctx context.Context, record *obs_domain.DeadLetterQueue) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// FetchDLQ retrieves records from the dead-letter queue.
func (r *OutboxRepository) FetchDLQ(ctx context.Context, limit int) ([]obs_domain.DeadLetterQueue, error) {
	var records []obs_domain.DeadLetterQueue
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

// FetchDLQByID retrieves a specific record from the dead-letter queue.
func (r *OutboxRepository) FetchDLQByID(ctx context.Context, id uuid.UUID) (*obs_domain.DeadLetterQueue, error) {
	var record obs_domain.DeadLetterQueue
	err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error
	return &record, err
}

// ---- Heartbeat Operations ----

// UpsertHeartbeat updates or inserts the worker heartbeat record.
func (r *OutboxRepository) UpsertHeartbeat(ctx context.Context, workerName string, status int16) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO observability.obs_worker_heartbeat (worker_name, last_heartbeat, worker_status)
		VALUES (?, NOW(), ?)
		ON CONFLICT (worker_name) DO UPDATE SET
			last_heartbeat = NOW(),
			worker_status = EXCLUDED.worker_status
	`, workerName, status).Error
}

// FetchHeartbeats retrieves all worker heartbeat records.
func (r *OutboxRepository) FetchHeartbeats(ctx context.Context) ([]obs_domain.WorkerHeartbeat, error) {
	var records []obs_domain.WorkerHeartbeat
	err := r.db.WithContext(ctx).Find(&records).Error
	return records, err
}

// CountPending returns the count of pending outbox records.
func (r *OutboxRepository) CountPending(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&int_domain.IntegrationOutbox{}).
		Where("publish_status = ?", int_domain.PublishStatusPending).
		Count(&count).Error
	return count, err
}

// CountFailed returns the count of permanently failed outbox records.
func (r *OutboxRepository) CountFailed(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&int_domain.IntegrationOutbox{}).
		Where("publish_status = ?", int_domain.PublishStatusFailed).
		Count(&count).Error
	return count, err
}

// CountDLQ returns the count of dead-letter queue records.
func (r *OutboxRepository) CountDLQ(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&obs_domain.DeadLetterQueue{}).
		Count(&count).Error
	return count, err
}

// DeleteDLQ removes a record from the dead-letter queue (after successful retry).
func (r *OutboxRepository) DeleteDLQ(ctx context.Context, outboxID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("payload->>'outbox_id' = ?", outboxID.String()).
		Delete(&obs_domain.DeadLetterQueue{}).Error
}
