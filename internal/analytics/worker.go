package analytics

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AnalyticsBatchWorker handles scheduled batch jobs for heavy analytical processing.
type AnalyticsBatchWorker struct {
	db       *gorm.DB
	log      *zap.Logger
	interval time.Duration
}

func NewAnalyticsBatchWorker(db *gorm.DB, log *zap.Logger, interval time.Duration) *AnalyticsBatchWorker {
	return &AnalyticsBatchWorker{
		db:       db,
		log:      log,
		interval: interval,
	}
}

// Run starts the batch worker loop.
func (w *AnalyticsBatchWorker) Run(ctx context.Context) {
	w.log.Info("analytics batch worker started", zap.Duration("interval", w.interval))

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.log.Info("analytics batch worker stopping")
			return
		case <-ticker.C:
			w.processABCAnalysis(ctx)
			w.processInventoryAging(ctx)
			w.processSupplierPerformance(ctx)
		}
	}
}

func (w *AnalyticsBatchWorker) processABCAnalysis(ctx context.Context) {
	w.log.Info("starting ABC analysis batch job")

	query := `
		WITH product_stats AS (
			SELECT tenant_id, warehouse_id, product_id,
				   COUNT(*) as freq,
				   SUM(ABS(qty)) as vol
			FROM inventory.inv_inventory_movements
			WHERE movement_date >= NOW() - INTERVAL '30 days'
			GROUP BY tenant_id, warehouse_id, product_id
		),
		ranked AS (
			SELECT *,
				   PERCENT_RANK() OVER (PARTITION BY tenant_id, warehouse_id ORDER BY freq DESC) as pct
			FROM product_stats
		)
		INSERT INTO projection.product_abc_analysis (tenant_id, warehouse_id, product_id, movement_frequency, volume_turnover, category_class, calculated_at)
		SELECT tenant_id, warehouse_id, product_id, freq, vol,
			   CASE WHEN pct <= 0.2 THEN 'A' WHEN pct <= 0.5 THEN 'B' ELSE 'C' END,
			   NOW()
		FROM ranked
		ON CONFLICT (tenant_id, warehouse_id, product_id)
		DO UPDATE SET
			movement_frequency = EXCLUDED.movement_frequency,
			volume_turnover = EXCLUDED.volume_turnover,
			category_class = EXCLUDED.category_class,
			calculated_at = NOW();
	`

	if err := w.db.WithContext(ctx).Exec(query).Error; err != nil {
		w.log.Error("failed to process ABC analysis", zap.Error(err))
	} else {
		w.log.Info("ABC analysis batch job completed")
	}
}

func (w *AnalyticsBatchWorker) processInventoryAging(ctx context.Context) {
	w.log.Info("starting inventory aging batch job")

	query := `
		INSERT INTO projection.inventory_aging (tenant_id, warehouse_id, product_id, qty_0_to_30_days, qty_31_to_60_days, qty_61_to_90_days, qty_over_90_days, calculated_at)
		SELECT tenant_id, warehouse_id, product_id,
			   SUM(CASE WHEN NOW() - updated_at <= INTERVAL '30 days' THEN qty_on_hand ELSE 0 END),
			   SUM(CASE WHEN NOW() - updated_at > INTERVAL '30 days' AND NOW() - updated_at <= INTERVAL '60 days' THEN qty_on_hand ELSE 0 END),
			   SUM(CASE WHEN NOW() - updated_at > INTERVAL '60 days' AND NOW() - updated_at <= INTERVAL '90 days' THEN qty_on_hand ELSE 0 END),
			   SUM(CASE WHEN NOW() - updated_at > INTERVAL '90 days' THEN qty_on_hand ELSE 0 END),
			   NOW()
		FROM inventory.inv_inventory_balance
		GROUP BY tenant_id, warehouse_id, product_id
		ON CONFLICT (tenant_id, warehouse_id, product_id)
		DO UPDATE SET
			qty_0_to_30_days = EXCLUDED.qty_0_to_30_days,
			qty_31_to_60_days = EXCLUDED.qty_31_to_60_days,
			qty_61_to_90_days = EXCLUDED.qty_61_to_90_days,
			qty_over_90_days = EXCLUDED.qty_over_90_days,
			calculated_at = NOW();
	`

	if err := w.db.WithContext(ctx).Exec(query).Error; err != nil {
		w.log.Error("failed to process inventory aging", zap.Error(err))
	} else {
		w.log.Info("inventory aging batch job completed")
	}
}

func (w *AnalyticsBatchWorker) processSupplierPerformance(ctx context.Context) {
	w.log.Info("starting supplier performance batch job")

	// Approximation for supplier performance based on wms_inbound_headers and details
	// 4 = Received
	query := `
		WITH supplier_stats AS (
			SELECT h.tenant_id, h.supplier_id,
				   COUNT(DISTINCT h.id) as total_deliveries,
				   SUM(CASE WHEN h.inbound_status = 4 THEN 1 ELSE 0 END) as on_time_deliveries,
				   SUM(d.received_qty) as total_received,
				   SUM(CASE WHEN d.received_qty < d.expected_qty THEN (d.expected_qty - d.received_qty) ELSE 0 END) as total_rejected
			FROM wms.wms_inbound_headers h
			JOIN wms.wms_inbound_details d ON h.id = d.inbound_header_id
			WHERE h.supplier_id IS NOT NULL
			GROUP BY h.tenant_id, h.supplier_id
		)
		INSERT INTO projection.supplier_performance (tenant_id, supplier_id, total_deliveries, on_time_deliveries, total_items_received, total_items_rejected, qc_rejection_rate_pct, updated_at)
		SELECT tenant_id, supplier_id, total_deliveries, on_time_deliveries, total_received, total_rejected,
			   CASE WHEN total_received + total_rejected > 0 THEN (total_rejected / (total_received + total_rejected)) * 100.0 ELSE 0 END,
			   NOW()
		FROM supplier_stats
		ON CONFLICT (tenant_id, supplier_id)
		DO UPDATE SET
			total_deliveries = EXCLUDED.total_deliveries,
			on_time_deliveries = EXCLUDED.on_time_deliveries,
			total_items_received = EXCLUDED.total_items_received,
			total_items_rejected = EXCLUDED.total_items_rejected,
			qc_rejection_rate_pct = EXCLUDED.qc_rejection_rate_pct,
			updated_at = NOW();
	`

	if err := w.db.WithContext(ctx).Exec(query).Error; err != nil {
		w.log.Error("failed to process supplier performance", zap.Error(err))
	} else {
		w.log.Info("supplier performance batch job completed")
	}
}
