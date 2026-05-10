package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/projection/domain"
)

type AnalyticsRepository struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) GetWorkerProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.WorkerDailyProductivity, error) {
	var records []domain.WorkerDailyProductivity
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("record_date DESC, tasks_completed DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetBinHeatmap(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.BinHeatmap, error) {
	var records []domain.BinHeatmap
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("heat_score DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetProductABCAnalysis(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.ProductABCAnalysis, error) {
	var records []domain.ProductABCAnalysis
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("volume_turnover DESC, movement_frequency DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetInventoryAging(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.InventoryAging, error) {
	var records []domain.InventoryAging
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Order("qty_over_90_days DESC, qty_61_to_90_days DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (r *AnalyticsRepository) GetSupplierPerformance(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SupplierPerformance, error) {
	var records []domain.SupplierPerformance
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("total_deliveries DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}
