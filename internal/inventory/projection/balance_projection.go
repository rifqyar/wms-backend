// Package projection contains the inventory CQRS projection updater.
// It maintains the inv_balance_projections read model from movement events.
package projection

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/shared"
)

// BalanceProjectionUpdater rebuilds the balance projection read model
// from the movement ledger. Called by the projection worker after each batch.
type BalanceProjectionUpdater struct {
	db  *gorm.DB
	log *zap.Logger
}

// NewBalanceProjectionUpdater creates a new updater.
func NewBalanceProjectionUpdater(db *gorm.DB, log *zap.Logger) *BalanceProjectionUpdater {
	return &BalanceProjectionUpdater{db: db, log: log}
}

// UpdateForStock recalculates and upserts the balance projection for a given stock record.
// This is an idempotent operation — safe to retry on failure.
func (u *BalanceProjectionUpdater) UpdateForStock(
	ctx context.Context,
	stock *domain.Stock,
) error {
	proj := domain.BalanceProjection{
		ID:           stock.ID.String(),
		TenantID:     stock.TenantID,
		WarehouseID:  stock.WarehouseID,
		SKU:          stock.SKU,
		ProductID:    stock.ProductID,
		LocationID:   stock.LocationID,
		LotNumber:    stock.LotNumber,
		QtyOnHand:    stock.QtyOnHand,
		QtyAvailable: stock.QtyAvailable,
		QtyReserved:  stock.QtyReserved,
		QtyAllocated: stock.QtyAllocated,
		UOM:          stock.UOM,
		ProjectedAt:  time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	// UPSERT — insert or update on conflict (idempotent).
	return u.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"qty_on_hand", "qty_available", "qty_reserved",
				"qty_allocated", "projected_at", "updated_at",
			}),
		}).
		Create(&proj).Error
}

// RebuildForWarehouseSKU fully recomputes the balance projection by summing
// all stock records for a given warehouse+SKU. Used for repair/reconciliation.
func (u *BalanceProjectionUpdater) RebuildForWarehouseSKU(
	ctx context.Context,
	tenantID shared.TenantID,
	warehouseID, sku string,
) error {
	type sums struct {
		QtyOnHand    float64
		QtyAvailable float64
		QtyReserved  float64
		QtyAllocated float64
		UOM          string
		ProductID    string
	}

	var s sums
	err := u.db.WithContext(ctx).
		Model(&domain.Stock{}).
		Select(`
			SUM(qty_on_hand)    AS qty_on_hand,
			SUM(qty_available)  AS qty_available,
			SUM(qty_reserved)   AS qty_reserved,
			SUM(qty_allocated)  AS qty_allocated,
			MAX(uom)            AS uom,
			MAX(product_id)     AS product_id
		`).
		Where("tenant_id = ? AND warehouse_id = ? AND sku = ?", tenantID, warehouseID, sku).
		Scan(&s).Error
	if err != nil {
		return err
	}

	proj := domain.BalanceProjection{
		TenantID:     tenantID,
		WarehouseID:  shared.WarehouseID(warehouseID),
		SKU:          sku,
		ProductID:    s.ProductID,
		QtyOnHand:    s.QtyOnHand,
		QtyAvailable: s.QtyAvailable,
		QtyReserved:  s.QtyReserved,
		QtyAllocated: s.QtyAllocated,
		UOM:          s.UOM,
		ProjectedAt:  time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	return u.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "sku"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"qty_on_hand", "qty_available", "qty_reserved",
				"qty_allocated", "projected_at", "updated_at",
			}),
		}).
		Create(&proj).Error
}
