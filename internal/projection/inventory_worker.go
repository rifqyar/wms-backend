package projection

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
)

type InventoryMovementEvent struct {
	TenantID        uuid.UUID `json:"tenant_id"`
	WarehouseID     uuid.UUID `json:"warehouse_id"`
	ProductID       uuid.UUID `json:"product_id"`
	BinLocationID   uuid.UUID `json:"bin_location_id"`
	InventoryStatus int16     `json:"inventory_status"`
	BatchNo         string    `json:"batch_no"`
	SerialNo        string    `json:"serial_no"`
	Qty             float64   `json:"qty"`
}

type InventoryMovementProjection struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewInventoryMovementProjection(db *gorm.DB, log *zap.Logger) *InventoryMovementProjection {
	return &InventoryMovementProjection{
		db:  db,
		log: log,
	}
}

func (p *InventoryMovementProjection) Handle(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var event InventoryMovementEvent
	if err := json.Unmarshal(record.EventPayload, &event); err != nil {
		p.log.Error("failed to unmarshal InventoryMovementEvent payload", zap.Error(err))
		return err
	}

	qtyAvailableDelta := float64(0)
	if event.InventoryStatus == 1 {
		qtyAvailableDelta = event.Qty
	}

	// 1. Upsert into inventory.inv_inventory_balance (schema-qualified)
	balanceQuery := `
		INSERT INTO inventory.inv_inventory_balance (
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
			qty_on_hand = inventory.inv_inventory_balance.qty_on_hand + EXCLUDED.qty_on_hand,
			qty_available = inventory.inv_inventory_balance.qty_available + EXCLUDED.qty_available,
			updated_at = NOW();
	`

	if err := p.db.WithContext(ctx).Exec(balanceQuery,
		event.TenantID,
		event.WarehouseID,
		event.ProductID,
		event.BinLocationID,
		event.InventoryStatus,
		event.BatchNo,
		event.SerialNo,
		event.Qty,
		qtyAvailableDelta,
	).Error; err != nil {
		p.log.Error("failed to upsert inventory balance projection", zap.Error(err))
		return err
	}

	// 2. Upsert into projection.stock_summary (aggregated per product)
	summaryQuery := `
		INSERT INTO projection.stock_summary (tenant_id, warehouse_id, product_id, qty_on_hand, qty_allocated, qty_available, updated_at)
		VALUES (?, ?, ?, ?, 0, ?, NOW())
		ON CONFLICT (tenant_id, warehouse_id, product_id)
		DO UPDATE SET
			qty_on_hand = projection.stock_summary.qty_on_hand + EXCLUDED.qty_on_hand,
			qty_available = projection.stock_summary.qty_available + EXCLUDED.qty_available,
			updated_at = NOW();
	`

	if err := p.db.WithContext(ctx).Exec(summaryQuery,
		event.TenantID,
		event.WarehouseID,
		event.ProductID,
		event.Qty,
		qtyAvailableDelta,
	).Error; err != nil {
		p.log.Error("failed to upsert stock summary projection", zap.Error(err), zap.String("product_id", event.ProductID.String()))
	}

	// 3. Upsert into projection.availability_read_model (available stock per product)
	availQtyOnHandDelta := event.Qty
	availAllocatableDelta := qtyAvailableDelta

	availQuery := `
		INSERT INTO projection.availability_read_model (tenant_id, warehouse_id, product_id, total_qty_on_hand, total_qty_allocated, allocatable_qty, last_calculated_at)
		VALUES (?, ?, ?, ?, 0, ?, NOW())
		ON CONFLICT (tenant_id, warehouse_id, product_id)
		DO UPDATE SET
			total_qty_on_hand = projection.availability_read_model.total_qty_on_hand + EXCLUDED.total_qty_on_hand,
			allocatable_qty = projection.availability_read_model.allocatable_qty + EXCLUDED.allocatable_qty,
			last_calculated_at = NOW();
	`

	if err := p.db.WithContext(ctx).Exec(availQuery,
		event.TenantID,
		event.WarehouseID,
		event.ProductID,
		availQtyOnHandDelta,
		availAllocatableDelta,
	).Error; err != nil {
		p.log.Error("failed to upsert availability read model projection", zap.Error(err), zap.String("product_id", event.ProductID.String()))
	}

	p.log.Info("inventory balance projection updated", zap.String("product_id", event.ProductID.String()))
	return nil
}