package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type CredentialRepository interface {
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*domain.Credential, error)
	Save(ctx context.Context, cred *domain.Credential) error
	Update(ctx context.Context, cred *domain.Credential) error
}

type credentialRepository struct {
	defaultDB *gorm.DB
}

func NewCredentialRepository(db *gorm.DB) CredentialRepository {
	return &credentialRepository{defaultDB: db}
}

func (r *credentialRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *credentialRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*domain.Credential, error) {
	var cred domain.Credential
	err := r.db(ctx).WithContext(ctx).
		Where("user_id = ?", userID).
		First(&cred).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("credential")
	}
	return &cred, err
}

func (r *credentialRepository) Save(ctx context.Context, cred *domain.Credential) error {
	return r.db(ctx).WithContext(ctx).Create(cred).Error
}

func (r *credentialRepository) Update(ctx context.Context, cred *domain.Credential) error {
	return r.db(ctx).WithContext(ctx).
		Where("user_id = ?", cred.UserID).
		Save(cred).Error
}
