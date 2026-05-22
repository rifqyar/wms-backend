package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type stockRepository struct {
	defaultDB *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{defaultDB: db}
}

func (r *stockRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

// FindBalance retrieves a specific stock line by its full composite key.
func (r *stockRepository) FindBalance(
	ctx context.Context,
	tenantID, warehouseID, productID, binLocationID uuid.UUID,
	status domain.InventoryStatus,
	batchNo, serialNo string,
) (*domain.InventoryBalance, error) {
	var balance domain.InventoryBalance
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND inventory_status = ? AND batch_no = ? AND serial_no = ?",
			tenantID, warehouseID, productID, binLocationID, status, batchNo, serialNo).
		First(&balance).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("inventory balance")
	}
	return &balance, err
}

// FindBalanceByProductAndBatch retrieves stock by tenant/warehouse/product/batch/serial regardless of bin.
func (r *stockRepository) FindBalanceByProductAndBatch(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, batchNo, serialNo string) (*domain.InventoryBalance, error) {
	var balance domain.InventoryBalance
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND batch_no = ? AND serial_no = ? AND qty_allocated > 0",
			tenantID, warehouseID, productID, batchNo, serialNo).
		First(&balance).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("inventory balance")
	}
	return &balance, err
}

// FindForUpdate acquires a pessimistic row lock using the full composite key.
func (r *stockRepository) FindForUpdate(
	ctx context.Context,
	tenantID, warehouseID, productID, binLocationID uuid.UUID,
	status domain.InventoryStatus,
	batchNo, serialNo string,
) (*domain.InventoryBalance, error) {
	var balance domain.InventoryBalance
	err := r.db(ctx).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND inventory_status = ? AND batch_no = ? AND serial_no = ?",
			tenantID, warehouseID, productID, binLocationID, status, batchNo, serialNo).
		First(&balance).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("inventory balance")
	}
	return &balance, err
}

// FindAvailableByProduct returns available stock ordered by the allocation strategy.
// Uses SKIP LOCKED for concurrency safety during high-throughput allocation.
func (r *stockRepository) FindAvailableByProduct(
	ctx context.Context,
	tenantID, warehouseID, productID uuid.UUID,
	strategy domain.InventoryStrategy,
) ([]*domain.InventoryBalance, error) {
	var balances []*domain.InventoryBalance
	outboundStagingBinID := uuid.NewMD5(uuid.NameSpaceOID, []byte("virtual-outbound-staging-"+warehouseID.String()))

	q := r.db(ctx).WithContext(ctx).
		Table("inventory.inv_inventory_balance AS ib").
		Select("ib.*").
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("ib.tenant_id = ? AND ib.warehouse_id = ? AND ib.product_id = ? AND ib.inventory_status = ? AND ib.qty_available > 0",
			tenantID, warehouseID, productID, domain.InventoryStatusAvailable)
	q = q.Order(clause.Expr{
		SQL:  "CASE WHEN ib.bin_location_id = ? OR EXISTS (SELECT 1 FROM shared.shared_bin_locations bl WHERE bl.id = ib.bin_location_id AND bl.tenant_id = ib.tenant_id AND bl.warehouse_id = ib.warehouse_id AND (bl.bin_type = 3 OR UPPER(COALESCE(bl.bin_code, '')) LIKE 'STG%')) THEN 0 ELSE 1 END ASC",
		Vars: []interface{}{outboundStagingBinID},
	})

	switch strategy {
	case domain.StrategyFEFO:
		q = q.Order("ib.expiry_date ASC NULLS LAST, ib.updated_at ASC")
	case domain.StrategyLIFO:
		q = q.Order("ib.updated_at DESC")
	default: // StrategyFIFO
		q = q.Order("ib.updated_at ASC")
	}

	if err := q.Find(&balances).Error; err != nil {
		return nil, fmt.Errorf("find available stock: %w", err)
	}
	return balances, nil
}

func (r *stockRepository) FindAvailableByProductAndWarehouse(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) ([]*domain.InventoryBalance, error) {
	var balances []*domain.InventoryBalance
	outboundStagingBinID := uuid.NewMD5(uuid.NameSpaceOID, []byte("virtual-outbound-staging-"+warehouseID.String()))
	err := r.db(ctx).WithContext(ctx).
		Table("inventory.inv_inventory_balance AS ib").
		Select("ib.*").
		Where("ib.tenant_id = ? AND ib.warehouse_id = ? AND ib.product_id = ? AND ib.inventory_status = ? AND ib.qty_available > 0",
			tenantID, warehouseID, productID, domain.InventoryStatusAvailable).
		Order(clause.Expr{
			SQL:  "CASE WHEN ib.bin_location_id = ? OR EXISTS (SELECT 1 FROM shared.shared_bin_locations bl WHERE bl.id = ib.bin_location_id AND bl.tenant_id = ib.tenant_id AND bl.warehouse_id = ib.warehouse_id AND (bl.bin_type = 3 OR UPPER(COALESCE(bl.bin_code, '')) LIKE 'STG%')) THEN 0 ELSE 1 END ASC",
			Vars: []interface{}{outboundStagingBinID},
		}).
		Order("ib.updated_at ASC").
		Find(&balances).Error
	if err != nil {
		return nil, fmt.Errorf("find available stock: %w", err)
	}
	return balances, nil
}

func (r *stockRepository) Save(ctx context.Context, balance *domain.InventoryBalance) error {
	return r.db(ctx).WithContext(ctx).Create(balance).Error
}

func (r *stockRepository) Update(ctx context.Context, balance *domain.InventoryBalance) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND inventory_status = ? AND batch_no = ? AND serial_no = ?",
			balance.TenantID, balance.WarehouseID, balance.ProductID, balance.BinLocationID, balance.InventoryStatus, balance.BatchNo, balance.SerialNo).
		Save(balance).Error
}

func (r *stockRepository) UpdateBalance(ctx context.Context, balance *domain.InventoryBalance) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.InventoryBalance{}).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND bin_location_id = ? AND inventory_status = ? AND batch_no = ? AND serial_no = ?",
			balance.TenantID, balance.WarehouseID, balance.ProductID, balance.BinLocationID, balance.InventoryStatus, balance.BatchNo, balance.SerialNo).
		Updates(map[string]interface{}{
			"qty_on_hand":   balance.QtyOnHand,
			"qty_allocated": balance.QtyAllocated,
			"qty_available": balance.QtyAvailable,
			"updated_at":    balance.UpdatedAt,
		}).Error
}

func (r *stockRepository) Upsert(ctx context.Context, b *domain.InventoryBalance) error {
	return r.db(ctx).WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "product_id"},
			{Name: "bin_location_id"}, {Name: "inventory_status"},
			{Name: "batch_no"}, {Name: "serial_no"},
		},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"qty_on_hand":   gorm.Expr("inv_inventory_balance.qty_on_hand + EXCLUDED.qty_on_hand"),
			"qty_available": gorm.Expr("inv_inventory_balance.qty_available + EXCLUDED.qty_available"),
			"updated_at":    clause.Expr{SQL: "now()"},
		}),
	}).Create(b).Error
}

func (r *stockRepository) GetSummary(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) (*projection_domain.StockSummary, error) {
	var summary projection_domain.StockSummary
	err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT
			? AS tenant_id,
			? AS warehouse_id,
			? AS product_id,
			COALESCE(SUM(qty_on_hand), 0) AS qty_on_hand,
			COALESCE(SUM(qty_allocated), 0) AS qty_allocated,
			COALESCE(SUM(qty_available), 0) AS qty_available,
			NOW() AS updated_at
		FROM inventory.inv_inventory_balance
		WHERE tenant_id = ?
			AND warehouse_id = ?
			AND product_id = ?
	`, tenantID, warehouseID, productID, tenantID, warehouseID, productID).Scan(&summary).Error
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

func (r *stockRepository) ListProductBinBalances(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) ([]ProductBinBalance, error) {
	var rows []ProductBinBalance
	err := r.db(ctx).WithContext(ctx).Raw(`
		SELECT
			ib.tenant_id,
			ib.warehouse_id,
			ib.product_id,
			ib.bin_location_id,
			COALESCE(bl.bin_code, ib.bin_location_id::text) AS bin_code,
			COALESCE(NULLIF(bl.aisle, ''), '-') AS zone_code,
			COALESCE(bl.aisle, '') AS aisle,
			COALESCE(bl.rack, '') AS rack,
			COALESCE(bl.level_no, '') AS level_no,
			COALESCE(bl.position_no, '') AS position_no,
			ib.inventory_status,
			COALESCE(st.status_name, '') AS inventory_status_name,
			COALESCE(ib.batch_no, '') AS batch_no,
			COALESCE(ib.serial_no, '') AS serial_no,
			ib.qty_on_hand,
			ib.qty_allocated,
			ib.qty_available
		FROM inventory.inv_inventory_balance ib
		LEFT JOIN shared.shared_bin_locations bl
			ON bl.id = ib.bin_location_id
			AND bl.tenant_id = ib.tenant_id
			AND bl.warehouse_id = ib.warehouse_id
		LEFT JOIN inventory.inv_inventory_statuses st
			ON st.id = ib.inventory_status
		WHERE ib.tenant_id = ?
			AND ib.warehouse_id = ?
			AND ib.product_id = ?
			AND ib.qty_on_hand <> 0
		ORDER BY zone_code ASC, bl.pick_sequence NULLS LAST, bl.bin_code ASC, ib.inventory_status ASC, ib.batch_no ASC, ib.serial_no ASC
	`, tenantID, warehouseID, productID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// ---- Movement Repository Implementation -----------------------------------

type movementRepository struct {
	defaultDB *gorm.DB
}

func NewMovementRepository(db *gorm.DB) MovementRepository {
	return &movementRepository{defaultDB: db}
}

func (r *movementRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *movementRepository) Append(ctx context.Context, m *domain.InventoryMovement) error {
	return r.db(ctx).WithContext(ctx).Create(m).Error
}

func (r *movementRepository) AppendBatch(ctx context.Context, movements []*domain.InventoryMovement) error {
	if len(movements) == 0 {
		return nil
	}
	return r.db(ctx).WithContext(ctx).Create(movements).Error
}

func (r *movementRepository) FindByProduct(
	ctx context.Context,
	tenantID, warehouseID, productID uuid.UUID,
	limit, offset int,
) ([]*domain.InventoryMovement, int64, error) {
	var (
		movements []*domain.InventoryMovement
		total     int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND product_id = ?", tenantID, warehouseID, productID)

	q.Model(&domain.InventoryMovement{}).Count(&total)
	err := q.
		Select("id, tenant_id, warehouse_id, movement_no, movement_type, reference_type, reference_id, product_id, source_bin_id, COALESCE(target_bin_id, '00000000-0000-0000-0000-000000000000') as target_bin_id, inventory_status, batch_no, serial_no, qty, uom, movement_date, created_by, created_at").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error
	return movements, total, err
}

func (r *movementRepository) FindByReference(
	ctx context.Context,
	tenantID, warehouseID uuid.UUID,
	referenceType domain.ReferenceType,
	referenceID uuid.UUID,
) ([]*domain.InventoryMovement, error) {
	var movements []*domain.InventoryMovement
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND reference_type = ? AND reference_id = ?",
			tenantID, warehouseID, referenceType, referenceID).
		Order("created_at ASC").
		Find(&movements).Error
	return movements, err
}

func (r *movementRepository) List(
	ctx context.Context,
	query MovementListQuery,
) ([]*domain.InventoryMovement, int64, error) {
	var (
		movements []*domain.InventoryMovement
		total     int64
	)

	q := r.db(ctx).WithContext(ctx).
		Model(&domain.InventoryMovement{}).
		Where("tenant_id = ? AND warehouse_id = ?", query.TenantID, query.WarehouseID)

	if query.ProductID != nil {
		q = q.Where("product_id = ?", *query.ProductID)
	}
	if query.MovementType != nil {
		q = q.Where("movement_type = ?", *query.MovementType)
	}
	if query.ReferenceType != nil {
		q = q.Where("reference_type = ?", *query.ReferenceType)
	}
	if query.FromDate != nil {
		q = q.Where("movement_date >= ?", *query.FromDate)
	}
	if query.ToDate != nil {
		q = q.Where("movement_date <= ?", *query.ToDate)
	}
	if query.Search != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(query.Search)) + "%"
		q = q.Where(
			"LOWER(movement_no) LIKE ? OR LOWER(product_id::text) LIKE ? OR LOWER(reference_id::text) LIKE ? OR LOWER(batch_no) LIKE ? OR LOWER(serial_no) LIKE ?",
			like, like, like, like, like,
		)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortBy := "movement_date"
	switch query.SortBy {
	case "movement_date", "created_at", "qty", "movement_no", "movement_type", "reference_type", "reference_id", "batch_no", "serial_no", "uom":
		sortBy = query.SortBy
	}
	sortOrder := "DESC"
	if strings.EqualFold(query.SortOrder, "asc") {
		sortOrder = "ASC"
	}

	err := q.
		Select("id, tenant_id, warehouse_id, movement_no, movement_type, reference_type, reference_id, product_id, source_bin_id, COALESCE(target_bin_id, '00000000-0000-0000-0000-000000000000') as target_bin_id, inventory_status, batch_no, serial_no, qty, uom, movement_date, created_by, created_at").
		Order(fmt.Sprintf("%s %s", sortBy, sortOrder)).
		Limit(query.Limit).
		Offset(query.Offset).
		Find(&movements).Error

	return movements, total, err
}
