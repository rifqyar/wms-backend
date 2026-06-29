package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/repository"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// AdminWarehouseUseCase handles warehouse CRUD for tenant admins.
type AdminWarehouseUseCase struct {
	warehouseRepo repository.WarehouseRepository
	log           *zap.Logger
}

func NewAdminWarehouseUseCase(warehouseRepo repository.WarehouseRepository, log *zap.Logger) *AdminWarehouseUseCase {
	return &AdminWarehouseUseCase{warehouseRepo: warehouseRepo, log: log}
}

type AdminWarehouseDTO struct {
	ID            uuid.UUID `json:"id"`
	TenantID      uuid.UUID `json:"tenant_id"`
	WarehouseCode string    `json:"warehouse_code"`
	WarehouseName string    `json:"warehouse_name"`
	Timezone      string    `json:"timezone"`
	WarehouseType int16     `json:"warehouse_type"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateWarehouseInput struct {
	TenantID      uuid.UUID `json:"tenant_id"`
	WarehouseCode string    `json:"warehouse_code"`
	WarehouseName string    `json:"warehouse_name"`
	Timezone      string    `json:"timezone"`
	WarehouseType int16     `json:"warehouse_type"`
}

type UpdateWarehouseInput struct {
	WarehouseName *string `json:"warehouse_name,omitempty"`
	Timezone      *string `json:"timezone,omitempty"`
	WarehouseType *int16  `json:"warehouse_type,omitempty"`
	IsActive      *bool   `json:"is_active,omitempty"`
}

func (uc *AdminWarehouseUseCase) ListWarehouses(ctx context.Context, tenantID uuid.UUID) ([]AdminWarehouseDTO, error) {
	var warehouses []*shared_domain.Warehouse
	var err error

	if tenantID == uuid.Nil {
		warehouses, err = uc.warehouseRepo.FindAll(ctx)
	} else {
		warehouses, err = uc.warehouseRepo.FindByTenant(ctx, tenantID)
	}
	if err != nil {
		uc.log.Error("admin: failed to list warehouses", zap.Error(err))
		return nil, apperr.ErrInternal("failed to list warehouses").WithCause(err)
	}

	dtos := make([]AdminWarehouseDTO, 0, len(warehouses))
	for _, w := range warehouses {
		dtos = append(dtos, toAdminWarehouseDTO(w))
	}
	return dtos, nil
}

func (uc *AdminWarehouseUseCase) CreateWarehouse(ctx context.Context, input CreateWarehouseInput) (*AdminWarehouseDTO, error) {
	if input.WarehouseCode == "" || input.WarehouseName == "" {
		return nil, apperr.ErrBadRequest("warehouse_code and warehouse_name are required")
	}
	if input.Timezone == "" {
		input.Timezone = "UTC"
	}
	if input.WarehouseType == 0 {
		input.WarehouseType = 1
	}

	warehouse := &shared_domain.Warehouse{
		TenantID:      input.TenantID,
		WarehouseCode: input.WarehouseCode,
		WarehouseName: input.WarehouseName,
		Timezone:      input.Timezone,
		WarehouseType: input.WarehouseType,
		IsActive:      true,
	}
	if err := uc.warehouseRepo.Save(ctx, warehouse); err != nil {
		uc.log.Error("admin: failed to create warehouse", zap.Error(err))
		return nil, apperr.ErrInternal("failed to create warehouse").WithCause(err)
	}

	dto := toAdminWarehouseDTO(warehouse)
	return &dto, nil
}

func (uc *AdminWarehouseUseCase) UpdateWarehouse(ctx context.Context, warehouseID uuid.UUID, input UpdateWarehouseInput) (*AdminWarehouseDTO, error) {
	warehouse, err := uc.warehouseRepo.FindByID(ctx, warehouseID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch warehouse").WithCause(err)
	}
	if warehouse == nil {
		return nil, apperr.ErrNotFound("warehouse")
	}

	if input.WarehouseName != nil {
		warehouse.WarehouseName = *input.WarehouseName
	}
	if input.Timezone != nil {
		warehouse.Timezone = *input.Timezone
	}
	if input.WarehouseType != nil {
		warehouse.WarehouseType = *input.WarehouseType
	}
	if input.IsActive != nil {
		warehouse.IsActive = *input.IsActive
	}

	if err := uc.warehouseRepo.Update(ctx, warehouse); err != nil {
		uc.log.Error("admin: failed to update warehouse", zap.Error(err))
		return nil, apperr.ErrInternal("failed to update warehouse").WithCause(err)
	}

	dto := toAdminWarehouseDTO(warehouse)
	return &dto, nil
}

func toAdminWarehouseDTO(w *shared_domain.Warehouse) AdminWarehouseDTO {
	return AdminWarehouseDTO{
		ID:            w.ID,
		TenantID:      w.TenantID,
		WarehouseCode: w.WarehouseCode,
		WarehouseName: w.WarehouseName,
		Timezone:      w.Timezone,
		WarehouseType: w.WarehouseType,
		IsActive:      w.IsActive,
		CreatedAt:     w.CreatedAt,
	}
}
