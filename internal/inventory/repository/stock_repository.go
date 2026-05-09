package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// GORMStockRepository implements StockRepository with pessimistic locking support.
type GORMStockRepository struct {
	shared.BaseRepository
}

func NewGORMStockRepository(db *gorm.DB) *GORMStockRepository {
	return &GORMStockRepository{BaseRepository: shared.NewBaseRepository(db)}
}

// FindByID retrieves a stock record without locking.
func (r *GORMStockRepository) FindByID(ctx context.Context, stockID string) (*domain.Stock, error) {
	var s domain.Stock
	err := r.DB(ctx).Where("id = ?", stockID).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("stock")
	}
	return &s, err
}

// FindForUpdateByID acquires an exclusive row lock using SELECT FOR UPDATE.
// This is the primary concurrency safety mechanism for inventory mutations.
// MUST be called inside an active database transaction.
func (r *GORMStockRepository) FindForUpdateByID(ctx context.Context, stockID string) (*domain.Stock, error) {
	var s domain.Stock
	err := r.DB(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", stockID).
		First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("stock")
	}
	return &s, err
}

// FindAvailableBySKU returns available stock ordered by the allocation strategy.
// FEFO: expiry_date ASC (earliest expiry first)
// FIFO: received_at ASC (oldest receipt first)
func (r *GORMStockRepository) FindAvailableBySKU(
	ctx context.Context,
	warehouseID, sku string,
	strategy domain.AllocationStrategy,
) ([]*domain.Stock, error) {
	var stocks []*domain.Stock
	q := r.DB(ctx).
		Where("warehouse_id = ? AND sku = ? AND status = ? AND qty_available > 0",
			warehouseID, sku, domain.StockStatusAvailable)

	switch strategy {
	case domain.StrategyFEFO:
		q = q.Order("expiry_date ASC NULLS LAST, received_at ASC")
	case domain.StrategyLIFO:
		q = q.Order("received_at DESC")
	default: // FIFO
		q = q.Order("received_at ASC")
	}

	if err := q.Find(&stocks).Error; err != nil {
		return nil, fmt.Errorf("find available stock: %w", err)
	}
	return stocks, nil
}

// Save inserts a new stock record.
func (r *GORMStockRepository) Save(ctx context.Context, stock *domain.Stock) error {
	return r.DB(ctx).Create(stock).Error
}

// Update persists stock changes with optimistic locking.
// The WHERE clause includes the version to detect concurrent modifications.
func (r *GORMStockRepository) Update(ctx context.Context, stock *domain.Stock) error {
	prevVersion := stock.Version - 1
	result := r.DB(ctx).
		Model(stock).
		Where("id = ? AND version = ?", stock.ID, prevVersion).
		Updates(stock)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrConcurrency("stock was modified by another transaction")
	}
	return nil
}

// GetBalance returns aggregated balance for a SKU in a warehouse.
func (r *GORMStockRepository) GetBalance(
	ctx context.Context,
	warehouseID, sku string,
) (*domain.BalanceProjection, error) {
	var proj domain.BalanceProjection
	err := r.DB(ctx).
		Where("warehouse_id = ? AND sku = ?", warehouseID, sku).
		First(&proj).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("balance")
	}
	return &proj, err
}

// ---- Movement Repository -----------------------------------------------

// GORMMovementRepository implements MovementRepository (append-only).
type GORMMovementRepository struct {
	shared.BaseRepository
}

func NewGORMMovementRepository(db *gorm.DB) *GORMMovementRepository {
	return &GORMMovementRepository{BaseRepository: shared.NewBaseRepository(db)}
}

func (r *GORMMovementRepository) Append(ctx context.Context, m *domain.Movement) error {
	return r.DB(ctx).Create(m).Error
}

func (r *GORMMovementRepository) AppendBatch(ctx context.Context, movements []*domain.Movement) error {
	if len(movements) == 0 {
		return nil
	}
	return r.DB(ctx).Create(movements).Error
}

func (r *GORMMovementRepository) FindBySKU(
	ctx context.Context,
	warehouseID, sku string,
	limit, offset int,
) ([]*domain.Movement, int64, error) {
	var (
		movements []*domain.Movement
		total     int64
	)
	q := r.DB(ctx).Where("warehouse_id = ? AND sku = ?", warehouseID, sku)
	q.Model(&domain.Movement{}).Count(&total)
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&movements).Error
	return movements, total, err
}

func (r *GORMMovementRepository) FindByReference(
	ctx context.Context,
	referenceType, referenceID string,
) ([]*domain.Movement, error) {
	var movements []*domain.Movement
	err := r.DB(ctx).
		Where("reference_type = ? AND reference_id = ?", referenceType, referenceID).
		Order("created_at ASC").
		Find(&movements).Error
	return movements, err
}
