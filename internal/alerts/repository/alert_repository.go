package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
	"gorm.io/gorm"
)

type AlertFilter struct {
	TenantID    uuid.UUID
	WarehouseID *uuid.UUID
	Severity    string
	AlertType   string
	Status      string
	Limit       int
}

type RaiseAlertInput struct {
	TenantID    uuid.UUID
	WarehouseID *uuid.UUID
	AlertType   projection_domain.AlertType
	Severity    projection_domain.AlertSeverity
	EntityType  string
	EntityID    string
	DedupeKey   string
	Title       string
	Description string
	Metadata    []byte
}

type AlertRepository struct {
	db *gorm.DB
}

func NewAlertRepository(db *gorm.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) List(ctx context.Context, filter AlertFilter) ([]projection_domain.Alert, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	q := r.db.WithContext(ctx).Where("tenant_id = ?", filter.TenantID)
	if filter.WarehouseID != nil {
		q = q.Where("(warehouse_id = ? OR warehouse_id IS NULL)", *filter.WarehouseID)
	}
	if filter.Severity != "" {
		q = q.Where("severity = ?", filter.Severity)
	}
	if filter.AlertType != "" {
		q = q.Where("alert_type = ?", filter.AlertType)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}

	var alerts []projection_domain.Alert
	err := q.Order("created_at DESC").Limit(limit).Find(&alerts).Error
	return alerts, err
}

func (r *AlertRepository) Get(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) (*projection_domain.Alert, error) {
	q := r.db.WithContext(ctx).Where("id = ? AND tenant_id = ?", id, tenantID)
	if warehouseID != nil {
		q = q.Where("(warehouse_id = ? OR warehouse_id IS NULL)", *warehouseID)
	}

	var alert projection_domain.Alert
	if err := q.First(&alert).Error; err != nil {
		return nil, err
	}
	return &alert, nil
}

func (r *AlertRepository) ChangeStatus(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID, status projection_domain.AlertStatus) (*projection_domain.Alert, error) {
	now := time.Now().UTC()
	updates := map[string]any{
		"status":     status,
		"updated_at": now,
	}
	switch status {
	case projection_domain.AlertStatusAcknowledged:
		updates["acknowledged_at"] = now
	case projection_domain.AlertStatusResolved:
		updates["resolved_at"] = now
	case projection_domain.AlertStatusDismissed:
		updates["dismissed_at"] = now
	}

	q := r.db.WithContext(ctx).Model(&projection_domain.Alert{}).
		Where("id = ? AND tenant_id = ?", id, tenantID)
	if warehouseID != nil {
		q = q.Where("(warehouse_id = ? OR warehouse_id IS NULL)", *warehouseID)
	}

	if err := q.Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.Get(ctx, tenantID, warehouseID, id)
}

func (r *AlertRepository) RaiseOrTouch(ctx context.Context, input RaiseAlertInput) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Exec(`
INSERT INTO projection.alerts (
	id, tenant_id, warehouse_id, alert_type, severity,
	entity_type, entity_id, dedupe_key, title, description, metadata,
	status, created_at, updated_at, last_triggered_at, occurrence_count
) VALUES (
	?, ?, ?, ?, ?,
	?, ?, ?, ?, ?, ?::jsonb,
	?, ?, ?, ?, 1
)
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key)
WHERE status IN ('OPEN', 'ACKNOWLEDGED')
DO UPDATE SET
	severity = EXCLUDED.severity,
	title = EXCLUDED.title,
	description = EXCLUDED.description,
	metadata = EXCLUDED.metadata,
	updated_at = EXCLUDED.updated_at,
	last_triggered_at = EXCLUDED.last_triggered_at,
	occurrence_count = projection.alerts.occurrence_count + 1
`,
		uuid.New(),
		input.TenantID,
		input.WarehouseID,
		input.AlertType,
		input.Severity,
		input.EntityType,
		input.EntityID,
		input.DedupeKey,
		input.Title,
		input.Description,
		string(defaultJSON(input.Metadata)),
		projection_domain.AlertStatusOpen,
		now,
		now,
		now,
	).Error
}

func (r *AlertRepository) ResolveActive(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, dedupeKey string) error {
	now := time.Now().UTC()
	q := r.db.WithContext(ctx).Model(&projection_domain.Alert{}).
		Where("tenant_id = ? AND dedupe_key = ? AND status IN ?", tenantID, dedupeKey, []string{
			string(projection_domain.AlertStatusOpen),
			string(projection_domain.AlertStatusAcknowledged),
		})
	if warehouseID == nil {
		q = q.Where("warehouse_id IS NULL")
	} else {
		q = q.Where("warehouse_id = ?", *warehouseID)
	}
	return q.Updates(map[string]any{
		"status":      projection_domain.AlertStatusResolved,
		"resolved_at": now,
		"updated_at":  now,
	}).Error
}

func defaultJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}
