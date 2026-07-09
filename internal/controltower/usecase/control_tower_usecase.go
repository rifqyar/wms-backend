package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/controltower/domain"
	"github.com/rifqyar/wms-backend/internal/controltower/repository"
)

type ControlTowerUseCase struct {
	repo *repository.ControlTowerRepository
}

func NewControlTowerUseCase(repo *repository.ControlTowerRepository) *ControlTowerUseCase {
	return &ControlTowerUseCase{repo: repo}
}

func (uc *ControlTowerUseCase) GetSummary(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.Summary, error) {
	return uc.repo.GetSummary(ctx, tenantID, warehouseID)
}

func (uc *ControlTowerUseCase) GetWarehouseHealth(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.WarehouseHealth, error) {
	return uc.repo.GetWarehouseHealth(ctx, tenantID, warehouseID)
}

func (uc *ControlTowerUseCase) GetSLAMonitor(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) (*domain.SLAOverview, error) {
	return uc.repo.GetSLAMonitor(ctx, tenantID, warehouseID, limit)
}

func (uc *ControlTowerUseCase) GetShipments(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.ShipmentTower, error) {
	return uc.repo.GetShipments(ctx, tenantID, warehouseID)
}

func (uc *ControlTowerUseCase) GetInventoryHealth(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.InventoryHealth, error) {
	return uc.repo.GetInventoryHealth(ctx, tenantID, warehouseID)
}

func (uc *ControlTowerUseCase) GetBackorders(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.BackorderMonitor, error) {
	return uc.repo.GetBackorders(ctx, tenantID, warehouseID)
}

func (uc *ControlTowerUseCase) GetProductivity(ctx context.Context, tenantID, warehouseID uuid.UUID, limit int) (*domain.Productivity, error) {
	return uc.repo.GetProductivity(ctx, tenantID, warehouseID, limit)
}

func (uc *ControlTowerUseCase) GetSystemHealth(ctx context.Context, tenantID uuid.UUID) (*domain.SystemHealth, error) {
	return uc.repo.GetSystemHealth(ctx, tenantID)
}

func (uc *ControlTowerUseCase) GetERPSyncHealth(ctx context.Context, tenantID uuid.UUID) (*domain.ERPSyncHealth, error) {
	return uc.repo.GetERPSyncHealth(ctx, tenantID)
}
