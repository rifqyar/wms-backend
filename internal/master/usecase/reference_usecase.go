package usecase

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/master/domain"
	"github.com/rifqyar/wms-backend/internal/master/repository"
)

type ReferenceUseCase interface {
	ListProducts(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Product, error)
	CreateProduct(ctx context.Context, input CreateProductInput) (*domain.Product, error)
	ListSuppliers(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Supplier, error)
	ListCustomers(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error)
}

type CreateProductInput struct {
	TenantID          uuid.UUID
	CategoryID        *uuid.UUID
	CategoryCode      string
	CategoryName      string
	SKUCode           string
	SKUName           string
	UOM               string
	TrackingType      domain.TrackingType
	InventoryStrategy domain.InventoryStrategy
	ProductAttributes map[string]any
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

func (uc *referenceUseCase) CreateProduct(ctx context.Context, input CreateProductInput) (*domain.Product, error) {
	if input.ProductAttributes == nil {
		input.ProductAttributes = map[string]any{}
	}
	attrs, err := json.Marshal(input.ProductAttributes)
	if err != nil {
		return nil, err
	}

	categoryCode := strings.TrimSpace(input.CategoryCode)
	categoryName := strings.TrimSpace(input.CategoryName)
	if categoryCode == "" {
		categoryCode = "OWN_PRODUCTS"
	}
	if categoryName == "" {
		categoryName = "Owned Products"
	}

	categoryID := uuid.Nil
	if input.CategoryID != nil {
		categoryID = *input.CategoryID
	}

	product := &domain.Product{
		TenantID:          input.TenantID,
		CategoryID:        categoryID,
		SKUCode:           strings.ToUpper(strings.TrimSpace(input.SKUCode)),
		SKUName:           strings.TrimSpace(input.SKUName),
		UOM:               strings.ToUpper(strings.TrimSpace(input.UOM)),
		TrackingType:      input.TrackingType,
		InventoryStrategy: input.InventoryStrategy,
		ProductAttributes: attrs,
		IsActive:          true,
	}
	return uc.repo.CreateProduct(ctx, product, strings.ToUpper(categoryCode), categoryName)
}

func (uc *referenceUseCase) ListSuppliers(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]*domain.Supplier, error) {
	return uc.repo.FindSuppliersByTenant(ctx, tenantID, search, limit)
}

func (uc *referenceUseCase) ListCustomers(ctx context.Context, tenantID uuid.UUID) ([]*domain.Customer, error) {
	return uc.repo.FindCustomersByTenant(ctx, tenantID)
}
