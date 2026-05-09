// Package projection contains the inventory CQRS projection updater.
// It maintains the stock_summary read model from movement events.
package projection

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	inv_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
)

// StockSummaryUpdater rebuilds the stock_summary projection read model
// from the inventory_balance updates.
type StockSummaryUpdater struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewStockSummaryUpdater(db *gorm.DB, log *zap.Logger) *StockSummaryUpdater {
	return &StockSummaryUpdater{db: db, log: log}
}

// RebuildForProduct fully recomputes the stock summary by summing
// all inventory balance records for a given warehouse+product.
func (u *StockSummaryUpdater) RebuildForProduct(
	ctx context.Context,
	tenantID, warehouseID, productID uuid.UUID,
) error {
	type sums struct {
		QtyOnHand    float64
		QtyAvailable float64
		QtyAllocated float64
	}

	var s sums
	err := u.db.WithContext(ctx).
		Model(&inv_domain.InventoryBalance{}).
		Select(`
			SUM(qty_on_hand)    AS qty_on_hand,
			SUM(qty_available)  AS qty_available,
			SUM(qty_allocated)  AS qty_allocated
		`).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", tenantID, warehouseID, productID).
		Scan(&s).Error
	if err != nil {
		return err
	}

	proj := projection_domain.StockSummary{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		ProductID:    productID,
		QtyOnHand:    s.QtyOnHand,
		QtyAvailable: s.QtyAvailable,
		QtyAllocated: s.QtyAllocated,
		UpdatedAt:    time.Now().UTC(),
	}

	// UPSERT — insert or update on conflict on the unique index (tenant_id, warehouse_id, product_id)
	return u.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "product_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"qty_on_hand", "qty_available", "qty_allocated", "updated_at",
			}),
		}).
		Create(&proj).Error
}
