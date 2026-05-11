package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

// AvailabilityQueryUseCase handles optimized reads against the CQRS availability projection.
type AvailabilityQueryUseCase struct {
	db *gorm.DB
}

func NewAvailabilityQueryUseCase(db *gorm.DB) *AvailabilityQueryUseCase {
	return &AvailabilityQueryUseCase{db: db}
}

// GetProductAvailability fetches O(1) allocatable stock for a single product.
func (uc *AvailabilityQueryUseCase) GetProductAvailability(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) (*domain.AvailabilityReadModel, error) {
	var model domain.AvailabilityReadModel
	err := uc.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", tenantID, warehouseID, productID).
		First(&model).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// If no projection exists, assume 0
			return &domain.AvailabilityReadModel{
				TenantID:          tenantID,
				WarehouseID:       warehouseID,
				ProductID:         productID,
				TotalQtyOnHand:    0,
				TotalQtyAllocated: 0,
				AllocatableQty:    0,
			}, nil
		}
		// Compatibility fallback for environments where migration 000002/000003
		// has not been applied yet.
		if strings.Contains(strings.ToLower(err.Error()), "availability_read_model") &&
			strings.Contains(strings.ToLower(err.Error()), "does not exist") {
			return &domain.AvailabilityReadModel{
				TenantID:          tenantID,
				WarehouseID:       warehouseID,
				ProductID:         productID,
				TotalQtyOnHand:    0,
				TotalQtyAllocated: 0,
				AllocatableQty:    0,
			}, nil
		}
		return nil, err
	}
	return &model, nil
}

// ListAvailability fetches all available stock in the warehouse.
func (uc *AvailabilityQueryUseCase) ListAvailability(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.AvailabilityReadModel, error) {
	var models []domain.AvailabilityReadModel
	err := uc.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Find(&models).Error

	if err != nil &&
		strings.Contains(strings.ToLower(err.Error()), "availability_read_model") &&
		strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		return []domain.AvailabilityReadModel{}, nil
	}

	return models, err
}
