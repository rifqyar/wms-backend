package usecase

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/master/domain"
	"github.com/rifqyar/wms-backend/internal/master/repository"
)

type ReferenceUseCase interface {
	ListProducts(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Product, error)
	ListSuppliers(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Supplier, error)
	ListCustomers(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error)
}

type referenceUseCase struct {
	repo repository.ReferenceRepository
	log  *zap.Logger
}

func NewReferenceUseCase(repo repository.ReferenceRepository, log *zap.Logger) ReferenceUseCase {
	return &referenceUseCase{repo: repo, log: log}
}

func (uc *referenceUseCase) ListProducts(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Product, error) {
	return uc.repo.FindProductsByTenant(ctx, tenantID, search, limit)
}

func (uc *referenceUseCase) ListSuppliers(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Supplier, error) {
	return uc.repo.FindSuppliersByTenant(ctx, tenantID, search, limit)
}

func (uc *referenceUseCase) ListCustomers(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error) {
	return uc.repo.FindCustomersByTenant(ctx, tenantID)
}
