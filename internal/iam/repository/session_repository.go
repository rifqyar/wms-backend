package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
)

type sessionRepository struct {
	defaultDB *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{defaultDB: db}
}

func (r *sessionRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *sessionRepository) Save(ctx context.Context, session *domain.UserSession) error {
	return r.db(ctx).WithContext(ctx).Create(session).Error
}

func (r *sessionRepository) FindByTokenHash(ctx context.Context, hash string) (*domain.UserSession, error) {
	var session domain.UserSession
	err := r.db(ctx).WithContext(ctx).
		Where("session_token_hash = ? AND revoked_at IS NULL AND expires_at > NOW()", hash).
		First(&session).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

func (r *sessionRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.UserSession, error) {
	var sessions []*domain.UserSession
	err := r.db(ctx).WithContext(ctx).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > NOW()", userID).
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}
	return sessions, nil
}

func (r *sessionRepository) Revoke(ctx context.Context, sessionID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.UserSession{}).
		Where("id = ?", sessionID).
		Update("revoked_at", gorm.Expr("NOW()")).Error
}

func (r *sessionRepository) RevokeAllByUser(ctx context.Context, userID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).
		Model(&domain.UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID). // Sesuai schema, gak ada tenant_id di session
		Update("revoked_at", gorm.Expr("NOW()")).Error
}
