package projection

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
)

// InventoryReceiptEvent represents the payload of the InventoryReceiptCreated event.
type InventoryReceiptEvent struct {
	TenantID        uuid.UUID `json:"tenant_id"`
	WarehouseID     uuid.UUID `json:"warehouse_id"`
	ProductID       uuid.UUID `json:"product_id"`
	BinLocationID   uuid.UUID `json:"bin_location_id"`
	InventoryStatus int16     `json:"inventory_status"`
	BatchNo         string    `json:"batch_no"`
	SerialNo        string    `json:"serial_no"`
	Qty             float64   `json:"qty"`
}

// InventoryReceiptProjection handles updating the inventory balance when a receipt movement is created.
type InventoryReceiptProjection struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewInventoryReceiptProjection(db *gorm.DB, log *zap.Logger) *InventoryReceiptProjection {
	return &InventoryReceiptProjection{
		db:  db,
		log: log,
	}
}

// Handle processes the outbox record and applies the CQRS projection.
func (p *InventoryReceiptProjection) Handle(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var event InventoryReceiptEvent
	if err := json.Unmarshal(record.EventPayload, &event); err != nil {
		p.log.Error("failed to unmarshal InventoryReceiptEvent payload", zap.Error(err))
		return err
	}

	// CQRS Projection: Update or Insert into inv_inventory_balance
	// QtyOnHand and QtyAvailable are incremented.
	query := `
		INSERT INTO inv_inventory_balance (
			tenant_id, warehouse_id, product_id, bin_location_id,
			inventory_status, batch_no, serial_no,
			qty_on_hand, qty_allocated, qty_available, updated_at
		) VALUES (
			?, ?, ?, ?,
			?, ?, ?,
			?, 0, ?, NOW()
		)
		ON CONFLICT (tenant_id, warehouse_id, product_id, bin_location_id, inventory_status, batch_no, serial_no)
		DO UPDATE SET
			qty_on_hand = inv_inventory_balance.qty_on_hand + EXCLUDED.qty_on_hand,
			qty_available = inv_inventory_balance.qty_available + EXCLUDED.qty_available,
			updated_at = NOW();
	`

	err := p.db.WithContext(ctx).Exec(query,
		event.TenantID,
		event.WarehouseID,
		event.ProductID,
		event.BinLocationID,
		event.InventoryStatus,
		event.BatchNo,
		event.SerialNo,
		event.Qty,
		event.Qty, // Both qty_on_hand and qty_available incremented
	).Error

	if err != nil {
		p.log.Error("failed to upsert inventory balance projection", zap.Error(err))
		return err
	}

	p.log.Info("inventory balance projection updated", zap.String("product_id", event.ProductID.String()))
	return nil
}
