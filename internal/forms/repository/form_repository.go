package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/forms/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type FormRepository interface {
	SaveTransactionExtension(ctx context.Context, ext *domain.TransactionExtension) error
	FindTransactionExtensions(ctx context.Context, tenantID, refID uuid.UUID, refType int16) ([]*domain.TransactionExtension, error)
}

type formRepository struct {
	defaultDB *gorm.DB
}

func NewFormRepository(db *gorm.DB) FormRepository {
	return &formRepository{defaultDB: db}
}

func (r *formRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *formRepository) SaveTransactionExtension(ctx context.Context, ext *domain.TransactionExtension) error {
	return r.db(ctx).WithContext(ctx).Create(ext).Error
}

func (r *formRepository) FindTransactionExtensions(ctx context.Context, tenantID, refID uuid.UUID, refType int16) ([]*domain.TransactionExtension, error) {
	var extensions []*domain.TransactionExtension
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND reference_id = ? AND reference_type = ?", tenantID, refID, refType).
		Find(&extensions).Error
	return extensions, err
}
