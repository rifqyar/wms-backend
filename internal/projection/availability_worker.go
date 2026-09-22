package projection

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// AvailabilityProjectionUpdater handles updating the highly-optimized CQRS
// availability read model. It strictly only considers inventory in Storage Racks
// (completed putaway) and in AVAILABLE status.
type AvailabilityProjectionUpdater struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewAvailabilityProjectionUpdater(db *gorm.DB, log *zap.Logger) *AvailabilityProjectionUpdater {
	return &AvailabilityProjectionUpdater{
		db:  db,
		log: log,
	}
}

func (p *AvailabilityProjectionUpdater) Handle(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var event InventoryMovementEvent
	if err := json.Unmarshal(record.EventPayload, &event); err != nil {
		p.log.Error("failed to unmarshal InventoryMovementEvent payload for availability", zap.Error(err))
		return err
	}

	// 1. Only AVAILABLE inventory is considered for allocation
	if event.InventoryStatus != 1 {
		return nil
	}

	// 2. Fetch Bin Location to check its type (is it a Storage Bin = 2?)
	// If it's a Dock (1) or unknown, we DO NOT allocate it.
	var bin shared_domain.BinLocation
	err := p.db.WithContext(ctx).First(&bin, "id = ?", event.BinLocationID).Error
	if err != nil {
		p.log.Warn("availability projection skipped: bin not found", zap.String("bin_id", event.BinLocationID.String()))
		return nil
	}

	if bin.BinType != 2 { // 2 = Storage Bin
		return nil
	}

	// 3. CQRS UPSERT
	// We increment allocatable_qty. If negative (debit movement), it naturally subtracts.
	query := `
		INSERT INTO projection.availability_read_model (
			tenant_id, warehouse_id, product_id,
			total_qty_on_hand, total_qty_allocated, allocatable_qty, last_calculated_at
		) VALUES (
			?, ?, ?,
			?, 0, ?, NOW()
		)
		ON CONFLICT (tenant_id, warehouse_id, product_id)
		DO UPDATE SET
			total_qty_on_hand = projection.availability_read_model.total_qty_on_hand + EXCLUDED.total_qty_on_hand,
			allocatable_qty = projection.availability_read_model.allocatable_qty + EXCLUDED.allocatable_qty,
			last_calculated_at = NOW();
	`

	err = p.db.WithContext(ctx).Exec(query,
		event.TenantID,
		event.WarehouseID,
		event.ProductID,
		event.Qty,
		event.Qty,
	).Error

	if err != nil {
		p.log.Error("failed to upsert availability read model", zap.Error(err))
		return err
	}

	// 4. Emit Domain Event if quantity increased
	// This event tells the OMS module that stock is physically ready for allocation backorders.
	if event.Qty > 0 {
		payload, _ := json.Marshal(map[string]any{
			"tenant_id":    event.TenantID,
			"warehouse_id": event.WarehouseID,
			"product_id":   event.ProductID,
			"qty_added":    event.Qty,
		})
		if err := p.db.WithContext(ctx).Exec(`
			INSERT INTO integration.integration_outbox
				(id, tenant_id, aggregate_type, aggregate_id, event_type, event_payload, publish_status, retry_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?::jsonb, ?, 0, NOW())`,
			uuid.New(), event.TenantID, "InventoryAvailability", event.ProductID, "InventoryAvailable", string(payload), int_domain.PublishStatusPending,
		).Error; err != nil {
			p.log.Error("failed to emit InventoryAvailable event", zap.Error(err))
			return err
		}
	}

	return nil
}
