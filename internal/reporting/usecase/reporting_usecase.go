package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/reporting/domain"
	"github.com/rifqyar/wms-backend/internal/reporting/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type ReportingUseCase struct {
	repo *repository.ReportingRepository
}

func NewReportingUseCase(repo *repository.ReportingRepository) *ReportingUseCase {
	return &ReportingUseCase{repo: repo}
}

func (uc *ReportingUseCase) GetARAging(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.ARAgingRow], error) {
	q = normalizeFinancialQuery(q)
	return uc.repo.GetARAging(ctx, q)
}

func (uc *ReportingUseCase) GetAPAging(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.APAgingRow], error) {
	q = normalizeFinancialQuery(q)
	return uc.repo.GetAPAging(ctx, q)
}

func (uc *ReportingUseCase) GetInventoryAging(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.InventoryAgingRow], error) {
	if q.WarehouseID == nil || *q.WarehouseID == uuid.Nil {
		return domain.ReportResult[domain.InventoryAgingRow]{}, apperr.ErrBadRequest("warehouse_id is required")
	}
	q = normalizeFinancialQuery(q)
	return uc.repo.GetInventoryAging(ctx, q)
}

func (uc *ReportingUseCase) GetWorkerProductivity(ctx context.Context, q domain.ReportQuery) (domain.ReportResult[domain.WorkerProductivityRow], error) {
	if q.WarehouseID == nil || *q.WarehouseID == uuid.Nil {
		return domain.ReportResult[domain.WorkerProductivityRow]{}, apperr.ErrBadRequest("warehouse_id is required")
	}
	if strings.TrimSpace(q.Timezone) == "" {
		q.Timezone = "UTC"
	}
	if strings.TrimSpace(q.DailyCutoffTime) == "" {
		q.DailyCutoffTime = "00:00:00"
	}
	if q.DateFrom == nil || q.DateTo == nil {
		now := time.Now().In(time.UTC)
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		q.DateFrom = &start
		q.DateTo = &end
	}
	return uc.repo.GetWorkerProductivity(ctx, q)
}

func normalizeFinancialQuery(q domain.ReportQuery) domain.ReportQuery {
	if q.AsOfDate.IsZero() {
		now := time.Now().UTC()
		q.AsOfDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
	return q
}
