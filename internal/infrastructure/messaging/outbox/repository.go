package messaging

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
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
func (r *OutboxRepository) Save(ctx context.Context, record *OutboxRecord) error {
	return transaction.GetTxOrDB(ctx, r.db).Create(record).Error
}

// SaveBatch persists multiple outbox records in one INSERT.
func (r *OutboxRepository) SaveBatch(ctx context.Context, records []*OutboxRecord) error {
	if len(records) == 0 {
		return nil
	}
	return transaction.GetTxOrDB(ctx, r.db).Create(records).Error
}

// FetchPending retrieves up to limit pending records, locking them for
// exclusive processing using SELECT FOR UPDATE SKIP LOCKED.
func (r *OutboxRepository) FetchPending(ctx context.Context, limit int) ([]*OutboxRecord, error) {
	var records []*OutboxRecord
	err := r.db.WithContext(ctx).
		Where("status = ? AND retry_count < max_retries", OutboxStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Set("gorm:query_option", "FOR UPDATE SKIP LOCKED").
		Find(&records).Error
	return records, err
}

// MarkPublished marks an outbox record as successfully published.
func (r *OutboxRepository) MarkPublished(ctx context.Context, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&OutboxRecord{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":       OutboxStatusPublished,
			"published_at": now,
		}).Error
}

// MarkFailed increments retry count and records the last error.
// If max retries is exceeded, moves the record to dead-letter.
func (r *OutboxRepository) MarkFailed(ctx context.Context, id, errMsg string) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE outbox_records SET
			retry_count = retry_count + 1,
			last_error = ?,
			status = CASE
				WHEN retry_count + 1 >= max_retries THEN 'dead'
				ELSE 'pending'
			END,
			updated_at = NOW()
		WHERE id = ?
	`, errMsg, id).Error
}

// FetchDeadLetters returns all dead-letter outbox records for monitoring.
func (r *OutboxRepository) FetchDeadLetters(ctx context.Context, limit int) ([]*OutboxRecord, error) {
	var records []*OutboxRecord
	err := r.db.WithContext(ctx).
		Where("status = ?", OutboxStatusDead).
		Order("updated_at DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}
