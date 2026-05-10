package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type SlottingRepository interface {
	// Aisle Congestion
	FindCongestionByAisle(ctx context.Context, tenantID, warehouseID uuid.UUID, aisle string) (*domain.AisleCongestion, error)
	UpsertCongestion(ctx context.Context, congestion *domain.AisleCongestion) error
	ListCongestion(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.AisleCongestion, error)

	// Bin Statistics
	FindBinStatistics(ctx context.Context, tenantID, warehouseID, binID uuid.UUID) (*domain.BinStatistics, error)
	UpsertBinStatistics(ctx context.Context, stats *domain.BinStatistics) error

	// Product Slotting Attributes
	FindProductSlottingAttribute(ctx context.Context, tenantID, productID uuid.UUID) (*domain.ProductSlottingAttribute, error)
	UpsertProductSlottingAttribute(ctx context.Context, attr *domain.ProductSlottingAttribute) error
}

type slottingRepository struct {
	defaultDB *gorm.DB
}

func NewSlottingRepository(db *gorm.DB) SlottingRepository {
	return &slottingRepository{defaultDB: db}
}

func (r *slottingRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *slottingRepository) FindCongestionByAisle(ctx context.Context, tenantID, warehouseID uuid.UUID, aisle string) (*domain.AisleCongestion, error) {
	var c domain.AisleCongestion
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND aisle = ?", tenantID, warehouseID, aisle).
		First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *slottingRepository) UpsertCongestion(ctx context.Context, congestion *domain.AisleCongestion) error {
	return r.db(ctx).WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "aisle"}},
			DoUpdates: clause.AssignmentColumns([]string{"active_forklifts", "congestion_score", "updated_at"}),
		}).Create(congestion).Error
}

func (r *slottingRepository) ListCongestion(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]*domain.AisleCongestion, error) {
	var list []*domain.AisleCongestion
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID).
		Find(&list).Error
	return list, err
}

func (r *slottingRepository) FindBinStatistics(ctx context.Context, tenantID, warehouseID, binID uuid.UUID) (*domain.BinStatistics, error) {
	var s domain.BinStatistics
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND bin_id = ?", tenantID, warehouseID, binID).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *slottingRepository) UpsertBinStatistics(ctx context.Context, stats *domain.BinStatistics) error {
	return r.db(ctx).WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "bin_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"movement_velocity", "abc_classification", "last_recalculated"}),
		}).Create(stats).Error
}

func (r *slottingRepository) FindProductSlottingAttribute(ctx context.Context, tenantID, productID uuid.UUID) (*domain.ProductSlottingAttribute, error) {
	var a domain.ProductSlottingAttribute
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *slottingRepository) UpsertProductSlottingAttribute(ctx context.Context, attr *domain.ProductSlottingAttribute) error {
	return r.db(ctx).WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "product_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"is_hazmat", "hazmat_class", "min_temperature", "max_temperature", "updated_at"}),
		}).Create(attr).Error
}
