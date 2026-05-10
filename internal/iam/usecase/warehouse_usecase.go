package usecase

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/repository"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

type WarehouseUseCase interface {
	ListWarehouses(ctx context.Context, tenantID uuid.UUID, allowedWarehouseIDs []string) ([]*shared_domain.Warehouse, error)
}

type warehouseUseCase struct {
	warehouseRepo repository.WarehouseRepository
	log           *zap.Logger
}

func NewWarehouseUseCase(warehouseRepo repository.WarehouseRepository, log *zap.Logger) WarehouseUseCase {
	return &warehouseUseCase{
		warehouseRepo: warehouseRepo,
		log:           log,
	}
}

func (uc *warehouseUseCase) ListWarehouses(ctx context.Context, tenantID uuid.UUID, allowedWarehouseIDs []string) ([]*shared_domain.Warehouse, error) {
	warehouses, err := uc.warehouseRepo.FindByTenant(ctx, tenantID)
	if err != nil {
		uc.log.Error("failed to list warehouses", zap.Error(err), zap.String("tenant_id", tenantID.String()))
		return nil, err
	}

	// Filter by allowed warehouses if not "*"
	hasWildcard := false
	for _, id := range allowedWarehouseIDs {
		if id == "*" {
			hasWildcard = true
			break
		}
	}

	if hasWildcard {
		return warehouses, nil
	}

	// Filter
	allowedMap := make(map[string]bool)
	for _, id := range allowedWarehouseIDs {
		allowedMap[id] = true
	}

	var filtered []*shared_domain.Warehouse
	for _, w := range warehouses {
		if allowedMap[w.ID.String()] {
			filtered = append(filtered, w)
		}
	}

	return filtered, nil
}
