package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

func sanitizeSearchToken(s string) string {
	return strings.NewReplacer("%", "", "_", "", "\\", "").Replace(s)
}

type userRepository struct {
	defaultDB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{defaultDB: db}
}

func (r *userRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db(ctx).WithContext(ctx).
		Preload("Roles.Permissions"). // Otomatis narik data dari schema auth
		Where("email = ? AND user_status != ?", email, domain.UserStatusInactive).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil biar Usecase yang nentuin custom error ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db(ctx).WithContext(ctx).
		Preload("Roles.Permissions").
		Where("id = ?", userID).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// ListByTenant returns active users in a tenant for operational pickers (assign task, worker profile).
// Search matches username, email, or full name (case-insensitive).
func (r *userRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]domain.User, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := r.db(ctx).WithContext(ctx).Model(&domain.User{}).
		Select("id", "tenant_id", "username", "email", "full_name", "user_status", "created_at", "updated_at").
		Where("tenant_id = ? AND user_status = ?", tenantID, domain.UserStatusActive).
		Order("full_name ASC, username ASC")

	search = strings.TrimSpace(search)
	if search != "" {
		tok := sanitizeSearchToken(search)
		if tok != "" {
			pattern := "%" + tok + "%"
			q = q.Where("username ILIKE ? OR email ILIKE ? OR full_name ILIKE ?", pattern, pattern, pattern)
		}
	}

	var users []domain.User
	if err := q.Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) error {
	return r.db(ctx).WithContext(ctx).Create(user).Error
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	return r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", user.TenantID, user.ID).
		Save(user).Error
}
