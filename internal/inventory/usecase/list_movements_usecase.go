package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
)

type ListMovementsInput struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	ProductID     *uuid.UUID
	MovementType  *domain.MovementType
	ReferenceType *domain.ReferenceType
	FromDate      *time.Time
	ToDate        *time.Time
	Search        string
	SortBy        string
	SortOrder     string
	Limit         int
	Offset        int
}

type ListMovementsOutput struct {
	Movements []*domain.InventoryMovement
	Total     int64
}

type ListMovementsUseCase struct {
	movementRepo repository.MovementRepository
}

func NewListMovementsUseCase(movementRepo repository.MovementRepository) *ListMovementsUseCase {
	return &ListMovementsUseCase{movementRepo: movementRepo}
}

func (uc *ListMovementsUseCase) Execute(ctx context.Context, input ListMovementsInput) (*ListMovementsOutput, error) {
	movements, total, err := uc.movementRepo.List(ctx, repository.MovementListQuery{
		TenantID:      input.TenantID,
		WarehouseID:   input.WarehouseID,
		ProductID:     input.ProductID,
		MovementType:  input.MovementType,
		ReferenceType: input.ReferenceType,
		FromDate:      input.FromDate,
		ToDate:        input.ToDate,
		Search:        input.Search,
		SortBy:        input.SortBy,
		SortOrder:     input.SortOrder,
		Limit:         input.Limit,
		Offset:        input.Offset,
	})
	if err != nil {
		return nil, err
	}

	return &ListMovementsOutput{
		Movements: movements,
		Total:     total,
	}, nil
}
