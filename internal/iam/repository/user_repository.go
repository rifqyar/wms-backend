package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type userRepository struct {
	defaultDB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{defaultDB: db}
}

func (r *userRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *userRepository) FindByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*domain.User, error) {
	var user domain.User
	err := r.db(ctx).WithContext(ctx).
		Preload("Roles.Permissions"). // Otomatis narik data dari schema auth
		Where("tenant_id = ? AND email = ? AND user_status != ?", tenantID, email, domain.UserStatusInactive).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil biar Usecase yang nentuin custom error ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(ctx context.Context, tenantID, userID uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db(ctx).WithContext(ctx).
		Preload("Roles.Permissions").
		Where("tenant_id = ? AND id = ?", tenantID, userID).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) error {
	return r.db(ctx).WithContext(ctx).Create(user).Error
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", user.TenantID, user.ID).
		Save(user).Error
}
