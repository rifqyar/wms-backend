package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
)

// DemandQueryUseCase provides methods to look up demand across OMS sales orders.
// It is designed to be injected into WMS for cross-module orchestration like cross-docking.
type DemandQueryUseCase struct {
	demandRepo repository.DemandRepository
}

func NewDemandQueryUseCase(demandRepo repository.DemandRepository) *DemandQueryUseCase {
	return &DemandQueryUseCase{demandRepo: demandRepo}
}

// FindUrgentDemand finds an unfulfilled, confirmed sales order detail that requires the given product.
// Useful for cross-dock evaluation.
func (uc *DemandQueryUseCase) FindUrgentDemand(ctx context.Context, tenantID, productID uuid.UUID) (*domain.SalesOrderDetail, error) {
	return uc.demandRepo.FindUrgentDemand(ctx, tenantID, productID)
}
