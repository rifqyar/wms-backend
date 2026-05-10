package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/analytics/repository"
	"github.com/rifqyar/wms-backend/internal/projection/domain"
)

type AnalyticsUseCase struct {
	Repo *repository.AnalyticsRepository
}

func NewAnalyticsUseCase(repo *repository.AnalyticsRepository) *AnalyticsUseCase {
	return &AnalyticsUseCase{Repo: repo}
}

func (uc *AnalyticsUseCase) GetWorkerProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.WorkerDailyProductivity, error) {
	if limit <= 0 {
		limit = 100
	}
	return uc.Repo.GetWorkerProductivity(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetBinHeatmap(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.BinHeatmap, error) {
	if limit <= 0 {
		limit = 100
	}
	return uc.Repo.GetBinHeatmap(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetProductABCAnalysis(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.ProductABCAnalysis, error) {
	if limit <= 0 {
		limit = 100
	}
	return uc.Repo.GetProductABCAnalysis(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetInventoryAging(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.InventoryAging, error) {
	if limit <= 0 {
		limit = 100
	}
	return uc.Repo.GetInventoryAging(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetSupplierPerformance(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SupplierPerformance, error) {
	if limit <= 0 {
		limit = 100
	}
	return uc.Repo.GetSupplierPerformance(ctx, tenantID, limit)
}
