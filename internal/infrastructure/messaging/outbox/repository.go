package messaging

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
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
	return transaction.GetTx(ctx, r.db).Create(record).Error
}

// SaveBatch persists multiple outbox records in one INSERT.
func (r *OutboxRepository) SaveBatch(ctx context.Context, records []*int_domain.IntegrationOutbox) error {
	if len(records) == 0 {
		return nil
	}
	return transaction.GetTx(ctx, r.db).Create(records).Error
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
	// Since IntegrationOutbox doesn't have last_error, we just increment retry count and update status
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
