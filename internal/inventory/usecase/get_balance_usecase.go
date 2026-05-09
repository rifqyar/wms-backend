// Package usecase contains inventory business logic orchestration.
package usecase

import (
	"context"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
	"github.com/rifqyar/wms-backend/pkg/pagination"
)

// GetBalanceInput is the query input for the balance use case.
type GetBalanceInput struct {
	WarehouseID string
	SKU         string
	Page        pagination.Request
}

// GetBalanceOutput wraps the balance projection result.
type GetBalanceOutput struct {
	Balance *domain.BalanceProjection
}

// GetBalanceUseCase retrieves the current inventory balance for a SKU.
// This is a read-only use case using the CQRS read model (balance projection).
type GetBalanceUseCase struct {
	stockRepo repository.StockRepository
}

// NewGetBalanceUseCase creates a new GetBalanceUseCase.
func NewGetBalanceUseCase(stockRepo repository.StockRepository) *GetBalanceUseCase {
	return &GetBalanceUseCase{stockRepo: stockRepo}
}

// Execute retrieves the balance projection for the given SKU and warehouse.
func (uc *GetBalanceUseCase) Execute(ctx context.Context, input GetBalanceInput) (*GetBalanceOutput, error) {
	balance, err := uc.stockRepo.GetBalance(ctx, input.WarehouseID, input.SKU)
	if err != nil {
		return nil, err
	}
	return &GetBalanceOutput{Balance: balance}, nil
}
