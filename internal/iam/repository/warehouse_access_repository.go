package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type warehouseAccessRepository struct {
	defaultDB *gorm.DB
}

func NewWarehouseAccessRepository(db *gorm.DB) WarehouseAccessRepository {
	return &warehouseAccessRepository{defaultDB: db}
}

func (r *warehouseAccessRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *warehouseAccessRepository) FindWarehouseIDsByUserTenant(ctx context.Context, userID, tenantID uuid.UUID) ([]string, error) {
	var rows []domain.WarehouseAccess
	if err := r.db(ctx).WithContext(ctx).
		Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Find(&rows).Error; err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.WarehouseID.String())
	}
	return ids, nil
}
