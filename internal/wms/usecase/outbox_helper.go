package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

func emitWMSOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payload map[string]any) error {
	eventPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal outbox event payload: %w", err)
	}
	tx := transaction.GetTx(ctx, nil)
	if tx == nil {
		return nil
	}
	if err := tx.Exec(`
		INSERT INTO integration.integration_outbox
			(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, 0, 0, NOW())`,
		uuid.New(), tenantID, aggregateType, aggregateID, eventType, string(eventPayload),
	).Error; err != nil {
		return fmt.Errorf("failed to persist outbox event %s: %w", eventType, err)
	}
	return nil
}
