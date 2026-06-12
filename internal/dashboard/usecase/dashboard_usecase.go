package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/dashboard/domain"
	"github.com/rifqyar/wms-backend/internal/dashboard/repository"
)

type DashboardUseCase struct {
	repo *repository.DashboardRepository
}

func NewDashboardUseCase(repo *repository.DashboardRepository) *DashboardUseCase {
	return &DashboardUseCase{repo: repo}
}

func (uc *DashboardUseCase) GetSummary(ctx context.Context, tenantID, warehouseID uuid.UUID, roleScope string) (*domain.DashboardSummary, error) {
	return uc.repo.GetSummary(ctx, tenantID, warehouseID, roleScope)
}

func (uc *DashboardUseCase) GetInventory(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.InventorySummary, error) {
	return uc.repo.GetInventory(ctx, tenantID, warehouseID)
}

func (uc *DashboardUseCase) GetFulfillment(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.FulfillmentSummary, error) {
	return uc.repo.GetFulfillment(ctx, tenantID, warehouseID)
}

func (uc *DashboardUseCase) GetShipments(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.ShipmentSummary, error) {
	return uc.repo.GetShipments(ctx, tenantID, warehouseID)
}

func (uc *DashboardUseCase) GetReplenishment(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.ReplenishmentSummary, error) {
	return uc.repo.GetReplenishment(ctx, tenantID, warehouseID)
}

func (uc *DashboardUseCase) GetProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.WorkerProductivity, error) {
	return uc.repo.GetProductivity(ctx, tenantID, warehouseID, limit)
}

func (uc *DashboardUseCase) GetBilling(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.BillingSummary, error) {
	return uc.repo.GetBilling(ctx, tenantID, warehouseID)
}

func (uc *DashboardUseCase) GetSystemHealth(ctx context.Context, tenantID uuid.UUID) (*domain.SystemHealth, error) {
	return uc.repo.GetSystemHealth(ctx, tenantID)
}

func (uc *DashboardUseCase) GetActivityFeed(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) ([]domain.ActivityFeedItem, error) {
	return uc.repo.GetActivityFeed(ctx, tenantID, warehouseID, limit)
}
