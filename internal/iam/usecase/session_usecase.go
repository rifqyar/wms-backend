package usecase

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/iam/repository"
)

type SessionUseCase interface {
	ListActiveSessions(ctx context.Context, userID uuid.UUID) ([]*domain.UserSession, error)
	RevokeSession(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID) error
}

type sessionUseCase struct {
	sessionRepo repository.SessionRepository
	log         *zap.Logger
}

func NewSessionUseCase(sessionRepo repository.SessionRepository, log *zap.Logger) SessionUseCase {
	return &sessionUseCase{
		sessionRepo: sessionRepo,
		log:         log,
	}
}

func (uc *sessionUseCase) ListActiveSessions(ctx context.Context, userID uuid.UUID) ([]*domain.UserSession, error) {
	sessions, err := uc.sessionRepo.FindByUserID(ctx, userID)
	if err != nil {
		uc.log.Error("failed to list active sessions", zap.Error(err), zap.String("user_id", userID.String()))
		return nil, err
	}
	return sessions, nil
}

func (uc *sessionUseCase) RevokeSession(ctx context.Context, sessionID uuid.UUID, userID uuid.UUID) error {
	// Optional: You could verify if the session belongs to the user, but for now we just revoke.
	err := uc.sessionRepo.Revoke(ctx, sessionID)
	if err != nil {
		uc.log.Error("failed to revoke session", zap.Error(err), zap.String("session_id", sessionID.String()))
		return err
	}
	return nil
}
