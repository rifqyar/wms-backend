package usecase

import (
	"context"
	"fmt"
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

// ListAvailabilityInput filters and pages the warehouse availability read model.
type ListAvailabilityInput struct {
	TenantID       uuid.UUID
	WarehouseID    uuid.UUID
	Search         string
	MinAllocatable *float64
	MaxAllocatable *float64
	SortBy         string
	SortOrder      string
	Limit          int
	Offset         int
}

// ListAvailabilityOutput is a paginated slice of availability rows.
type ListAvailabilityOutput struct {
	Rows  []domain.AvailabilityReadModel
	Total int64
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

// ListAvailability returns paginated availability rows for the current warehouse.
func (uc *AvailabilityQueryUseCase) ListAvailability(ctx context.Context, in ListAvailabilityInput) (*ListAvailabilityOutput, error) {
	q := uc.db.WithContext(ctx).Model(&domain.AvailabilityReadModel{}).
		Where("tenant_id = ? AND warehouse_id = ?", in.TenantID, in.WarehouseID)

	if in.Search != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(in.Search)) + "%"
		q = q.Where("LOWER(product_id::text) LIKE ?", like)
	}
	if in.MinAllocatable != nil {
		q = q.Where("allocatable_qty >= ?", *in.MinAllocatable)
	}
	if in.MaxAllocatable != nil {
		q = q.Where("allocatable_qty <= ?", *in.MaxAllocatable)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "availability_read_model") &&
			strings.Contains(strings.ToLower(err.Error()), "does not exist") {
			return &ListAvailabilityOutput{Rows: []domain.AvailabilityReadModel{}, Total: 0}, nil
		}
		return nil, err
	}

	sortBy := "allocatable_qty"
	switch in.SortBy {
	case "product_id", "total_qty_on_hand", "total_qty_allocated", "allocatable_qty", "last_calculated_at":
		sortBy = in.SortBy
	}
	sortOrder := "DESC"
	if strings.EqualFold(in.SortOrder, "asc") {
		sortOrder = "ASC"
	}

	var models []domain.AvailabilityReadModel
	err := q.
		Order(fmt.Sprintf("%s %s", sortBy, sortOrder)).
		Limit(in.Limit).
		Offset(in.Offset).
		Find(&models).Error

	if err != nil &&
		strings.Contains(strings.ToLower(err.Error()), "availability_read_model") &&
		strings.Contains(strings.ToLower(err.Error()), "does not exist") {
		return &ListAvailabilityOutput{Rows: []domain.AvailabilityReadModel{}, Total: 0}, nil
	}
	if err != nil {
		return nil, err
	}

	return &ListAvailabilityOutput{Rows: models, Total: total}, nil
}
