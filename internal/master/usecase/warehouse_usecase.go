package usecase

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/master/repository"
	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

type GetWarehousesUseCase interface {
	Execute(ctx context.Context, tenantID uuid.UUID) ([]*domain.Warehouse, error)
}

type getWarehousesUseCase struct {
	repo repository.WarehouseRepository
	log  *zap.Logger
}

func NewGetWarehousesUseCase(repo repository.WarehouseRepository, log *zap.Logger) GetWarehousesUseCase {
	return &getWarehousesUseCase{
		repo: repo,
		log:  log,
	}
}

func (uc *getWarehousesUseCase) Execute(ctx context.Context, tenantID uuid.UUID) ([]*domain.Warehouse, error) {
	warehouses, err := uc.repo.FindByTenantID(ctx, tenantID)
	if err != nil {
		uc.log.Error("failed to get warehouses", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return nil, err
	}
	return warehouses, nil
}
