// Package usecase contains inventory business logic orchestration.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/inventory/repository"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
)

// GetBalanceInput is the query input for the balance use case.
type GetBalanceInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ProductID   uuid.UUID
}

// GetBalanceOutput wraps the balance projection result.
type GetBalanceOutput struct {
	Summary *projection_domain.StockSummary
}

type ListProductBinBalancesInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ProductID   uuid.UUID
}

type ListProductBinBalancesOutput struct {
	Rows []repository.ProductBinBalance
}

// GetBalanceUseCase retrieves the current inventory balance for a product.
// This is a read-only use case using the CQRS read model (balance projection).
type GetBalanceUseCase struct {
	stockRepo repository.StockRepository
}

// NewGetBalanceUseCase creates a new GetBalanceUseCase.
func NewGetBalanceUseCase(stockRepo repository.StockRepository) *GetBalanceUseCase {
	return &GetBalanceUseCase{stockRepo: stockRepo}
}

// Execute retrieves the stock summary projection.
func (uc *GetBalanceUseCase) Execute(ctx context.Context, input GetBalanceInput) (*GetBalanceOutput, error) {
	summary, err := uc.stockRepo.GetSummary(ctx, input.TenantID, input.WarehouseID, input.ProductID)
	if err != nil {
		return nil, err
	}
	return &GetBalanceOutput{Summary: summary}, nil
}

func (uc *GetBalanceUseCase) ListProductBinBalances(ctx context.Context, input ListProductBinBalancesInput) (*ListProductBinBalancesOutput, error) {
	rows, err := uc.stockRepo.ListProductBinBalances(ctx, input.TenantID, input.WarehouseID, input.ProductID)
	if err != nil {
		return nil, err
	}
	return &ListProductBinBalancesOutput{Rows: rows}, nil
}
