package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type PutawayExceptionRepository interface {
	Save(ctx context.Context, denial *domain.BinDenial) error
	FindDeniedBinsByTask(ctx context.Context, tenantID, taskID uuid.UUID) ([]uuid.UUID, error)
}

type putawayExceptionRepository struct {
	defaultDB *gorm.DB
}

func NewPutawayExceptionRepository(db *gorm.DB) PutawayExceptionRepository {
	return &putawayExceptionRepository{defaultDB: db}
}

func (r *putawayExceptionRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *putawayExceptionRepository) Save(ctx context.Context, denial *domain.BinDenial) error {
	return r.db(ctx).WithContext(ctx).Create(denial).Error
}

func (r *putawayExceptionRepository) FindDeniedBinsByTask(ctx context.Context, tenantID, taskID uuid.UUID) ([]uuid.UUID, error) {
	var binIDs []uuid.UUID
	err := r.db(ctx).WithContext(ctx).
		Model(&domain.BinDenial{}).
		Where("tenant_id = ? AND task_id = ?", tenantID, taskID).
		Pluck("bin_id", &binIDs).Error
	return binIDs, err
}
