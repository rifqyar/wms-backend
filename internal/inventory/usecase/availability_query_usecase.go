package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

// AvailabilityQueryUseCase handles optimized availability reads.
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
	err := uc.db.WithContext(ctx).Raw(`
		SELECT
			? AS tenant_id,
			? AS warehouse_id,
			? AS product_id,
			COALESCE(SUM(ib.qty_on_hand), 0) AS total_qty_on_hand,
			COALESCE(SUM(ib.qty_allocated), 0) AS total_qty_allocated,
			COALESCE(SUM(ib.qty_available), 0) AS allocatable_qty,
			NOW() AS last_calculated_at
		FROM inventory.inv_inventory_balance ib
		JOIN shared.shared_bin_locations b ON b.id = ib.bin_location_id
		WHERE ib.tenant_id = ?
			AND ib.warehouse_id = ?
			AND ib.product_id = ?
			AND ib.inventory_status = 1
			AND b.bin_type = 2
			AND b.is_active = TRUE
	`, tenantID, warehouseID, productID, tenantID, warehouseID, productID).Scan(&model).Error

	if err != nil {
		return nil, err
	}
	if model.LastCalculatedAt.IsZero() {
		model.LastCalculatedAt = time.Now().UTC()
	}
	return &model, nil
}

// ListAvailability returns paginated availability rows for the current warehouse.
func (uc *AvailabilityQueryUseCase) ListAvailability(ctx context.Context, in ListAvailabilityInput) (*ListAvailabilityOutput, error) {
	baseWhere := []string{
		"ib.tenant_id = ?",
		"ib.warehouse_id = ?",
		"ib.inventory_status = 1",
		"b.bin_type = 2",
		"b.is_active = TRUE",
	}
	args := []any{in.TenantID, in.WarehouseID}

	if in.Search != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(in.Search)) + "%"
		baseWhere = append(baseWhere, "LOWER(ib.product_id::text) LIKE ?")
		args = append(args, like)
	}
	whereSQL := strings.Join(baseWhere, " AND ")
	havingSQL := []string{}
	havingArgs := []any{}

	if in.MinAllocatable != nil {
		havingSQL = append(havingSQL, "COALESCE(SUM(ib.qty_available), 0) >= ?")
		havingArgs = append(havingArgs, *in.MinAllocatable)
	}
	if in.MaxAllocatable != nil {
		havingSQL = append(havingSQL, "COALESCE(SUM(ib.qty_available), 0) <= ?")
		havingArgs = append(havingArgs, *in.MaxAllocatable)
	}
	havingClause := ""
	if len(havingSQL) > 0 {
		havingClause = " HAVING " + strings.Join(havingSQL, " AND ")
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

	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM (
			SELECT ib.product_id
			FROM inventory.inv_inventory_balance ib
			JOIN shared.shared_bin_locations b ON b.id = ib.bin_location_id
			WHERE %s
			GROUP BY ib.tenant_id, ib.warehouse_id, ib.product_id
			%s
		) availability_rows
	`, whereSQL, havingClause)

	var total int64
	if err := uc.db.WithContext(ctx).Raw(countQuery, append(args, havingArgs...)...).Scan(&total).Error; err != nil {
		return nil, err
	}

	var models []domain.AvailabilityReadModel
	listQuery := fmt.Sprintf(`
		SELECT
			ib.tenant_id,
			ib.warehouse_id,
			ib.product_id,
			COALESCE(SUM(ib.qty_on_hand), 0) AS total_qty_on_hand,
			COALESCE(SUM(ib.qty_allocated), 0) AS total_qty_allocated,
			COALESCE(SUM(ib.qty_available), 0) AS allocatable_qty,
			MAX(ib.updated_at) AS last_calculated_at
		FROM inventory.inv_inventory_balance ib
		JOIN shared.shared_bin_locations b ON b.id = ib.bin_location_id
		WHERE %s
		GROUP BY ib.tenant_id, ib.warehouse_id, ib.product_id
		%s
		ORDER BY %s %s
		LIMIT ? OFFSET ?
	`, whereSQL, havingClause, sortBy, sortOrder)
	listArgs := append(append([]any{}, args...), havingArgs...)
	listArgs = append(listArgs, in.Limit, in.Offset)

	if err := uc.db.WithContext(ctx).Raw(listQuery, listArgs...).Scan(&models).Error; err != nil {
		return nil, err
	}

	return &ListAvailabilityOutput{Rows: models, Total: total}, nil
}
