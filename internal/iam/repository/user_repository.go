package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

func (r *userRepository) FindByIDWithRoles(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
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

func (r *userRepository) ListByTenantWithRoles(ctx context.Context, tenantID uuid.UUID, search string, page, limit int) ([]domain.User, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	q := r.db(ctx).WithContext(ctx).Model(&domain.User{}).
		Preload("Roles").
		Where("tenant_id = ?", tenantID).
		Order("created_at DESC")

	search = strings.TrimSpace(search)
	if search != "" {
		tok := sanitizeSearchToken(search)
		if tok != "" {
			pattern := "%" + tok + "%"
			q = q.Where("username ILIKE ? OR email ILIKE ? OR full_name ILIKE ?", pattern, pattern, pattern)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []domain.User
	if err := q.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *userRepository) AssignRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error {
	db := r.db(ctx).WithContext(ctx)
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Where("user_id = ?", userID).Delete(&domain.UserRole{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, roleID := range roleIDs {
		ur := domain.UserRole{UserID: userID, RoleID: roleID}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&ur).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *userRepository) CountByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.db(ctx).WithContext(ctx).Model(&domain.User{}).
		Where("tenant_id = ? AND user_status = ?", tenantID, domain.UserStatusActive).
		Count(&count).Error
	return count, err
}

func (r *userRepository) ListAllWithRoles(ctx context.Context, search string, page, limit int) ([]domain.User, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	q := r.db(ctx).WithContext(ctx).Model(&domain.User{}).
		Preload("Roles").
		Order("created_at DESC")

	search = strings.TrimSpace(search)
	if search != "" {
		tok := sanitizeSearchToken(search)
		if tok != "" {
			pattern := "%" + tok + "%"
			q = q.Where("username ILIKE ? OR email ILIKE ? OR full_name ILIKE ?", pattern, pattern, pattern)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []domain.User
	if err := q.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}
