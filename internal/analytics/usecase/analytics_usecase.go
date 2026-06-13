package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	analyticsDomain "github.com/rifqyar/wms-backend/internal/analytics/domain"
	"github.com/rifqyar/wms-backend/internal/analytics/repository"
	"github.com/rifqyar/wms-backend/internal/projection/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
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
	if limit > 500 {
		limit = 500
	}
	return uc.Repo.GetWorkerProductivity(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetBinHeatmap(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.BinHeatmap, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	return uc.Repo.GetBinHeatmap(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetProductABCAnalysis(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.ProductABCAnalysis, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	return uc.Repo.GetProductABCAnalysis(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetInventoryAging(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.InventoryAging, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	return uc.Repo.GetInventoryAging(ctx, tenantID, warehouseID, limit)
}

func (uc *AnalyticsUseCase) GetSupplierPerformance(ctx context.Context, tenantID uuid.UUID, limit int) ([]domain.SupplierPerformance, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	return uc.Repo.GetSupplierPerformance(ctx, tenantID, limit)
}

func (uc *AnalyticsUseCase) GetInventoryAgingSummary(ctx context.Context, q analyticsDomain.AnalyticsQuery) (*analyticsDomain.InventoryAgingSummary, error) {
	q = normalizeAnalyticsQuery(q)
	if q.WarehouseID == uuid.Nil {
		return nil, apperr.ErrBadRequest("warehouse_id is required")
	}
	return uc.Repo.GetInventoryAgingSummary(ctx, q)
}

func (uc *AnalyticsUseCase) GetWorkerProductivitySummary(ctx context.Context, q analyticsDomain.AnalyticsQuery) (*analyticsDomain.WorkerProductivitySummary, error) {
	q = normalizeAnalyticsQuery(q)
	if q.WarehouseID == uuid.Nil {
		return nil, apperr.ErrBadRequest("warehouse_id is required")
	}
	return uc.Repo.GetWorkerProductivitySummary(ctx, q)
}

func (uc *AnalyticsUseCase) GetWarehouseKPI(ctx context.Context, q analyticsDomain.AnalyticsQuery) (*analyticsDomain.WarehouseKPI, error) {
	q = normalizeAnalyticsQuery(q)
	if q.WarehouseID == uuid.Nil {
		return nil, apperr.ErrBadRequest("warehouse_id is required")
	}
	return uc.Repo.GetWarehouseKPI(ctx, q)
}

func normalizeAnalyticsQuery(q analyticsDomain.AnalyticsQuery) analyticsDomain.AnalyticsQuery {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	if q.Limit > 200 {
		q.Limit = 200
	}
	if strings.TrimSpace(q.Timezone) == "" {
		q.Timezone = "UTC"
	}
	if strings.TrimSpace(q.DailyCutoffTime) == "" {
		q.DailyCutoffTime = "00:00:00"
	}
	if q.DateTo.IsZero() {
		now := time.Now().UTC()
		q.DateTo = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
	if q.DateFrom.IsZero() {
		q.DateFrom = q.DateTo.AddDate(0, 0, -30)
	}
	return q
}
