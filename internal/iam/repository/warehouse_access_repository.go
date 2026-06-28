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

func (r *warehouseAccessRepository) ReplaceUserAccess(ctx context.Context, userID, tenantID uuid.UUID, warehouseIDs []uuid.UUID) error {
	db := r.db(ctx).WithContext(ctx)
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Delete(&domain.WarehouseAccess{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, whID := range warehouseIDs {
		access := domain.WarehouseAccess{
			UserID:      userID,
			TenantID:    tenantID,
			WarehouseID: whID,
			AccessLevel: 1,
		}
		if err := tx.Create(&access).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *warehouseAccessRepository) FindUsersByWarehouse(ctx context.Context, warehouseID, tenantID uuid.UUID) ([]domain.User, error) {
	var users []domain.User
	err := r.db(ctx).WithContext(ctx).
		Distinct("identity.users.*").
		Joins("JOIN organization.warehouse_access wa ON wa.user_id = identity.users.id").
		Where("wa.warehouse_id = ? AND wa.tenant_id = ? AND identity.users.tenant_id = ? AND identity.users.user_status = ?",
			warehouseID, tenantID, tenantID, domain.UserStatusActive).
		Order("identity.users.full_name ASC").
		Find(&users).Error
	return users, err
}

func (r *warehouseAccessRepository) FindUsersByWarehouseAll(ctx context.Context, warehouseID uuid.UUID) ([]domain.User, error) {
	var users []domain.User
	err := r.db(ctx).WithContext(ctx).
		Distinct("identity.users.*").
		Joins("JOIN organization.warehouse_access wa ON wa.user_id = identity.users.id").
		Where("wa.warehouse_id = ? AND identity.users.user_status = ?",
			warehouseID, domain.UserStatusActive).
		Order("identity.users.full_name ASC").
		Find(&users).Error
	return users, err
}
