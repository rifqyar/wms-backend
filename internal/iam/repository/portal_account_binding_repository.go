package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type portalAccountBindingRepository struct {
	defaultDB *gorm.DB
}

func NewPortalAccountBindingRepository(db *gorm.DB) PortalAccountBindingRepository {
	return &portalAccountBindingRepository{defaultDB: db}
}

func (r *portalAccountBindingRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *portalAccountBindingRepository) FindByUserTenant(ctx context.Context, userID, tenantID uuid.UUID) (*domain.PortalAccountBinding, error) {
	var binding domain.PortalAccountBinding
	err := r.db(ctx).WithContext(ctx).
		Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		First(&binding).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &binding, nil
}
