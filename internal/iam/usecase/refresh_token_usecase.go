package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/iam/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/jwtutil"
)

// RefreshTokenUseCase handles JWT token rotation.
type RefreshTokenUseCase struct {
	sessionRepo repository.SessionRepository
	userRepo    repository.UserRepository
	jwtManager  *jwtutil.Manager
	log         *zap.Logger
	refreshTTL  time.Duration
}

func NewRefreshTokenUseCase(
	sessionRepo repository.SessionRepository,
	userRepo repository.UserRepository,
	jwtManager *jwtutil.Manager,
	log *zap.Logger,
	refreshTTL time.Duration,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{sessionRepo: sessionRepo, userRepo: userRepo,
		jwtManager: jwtManager, log: log, refreshTTL: refreshTTL}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, tenantID uuid.UUID, rawRefreshToken string) (*jwtutil.TokenPair, error) {
	hash := jwtutil.HashRefreshToken(rawRefreshToken)
	session, err := uc.sessionRepo.FindByTokenHash(ctx, hash)
	if err != nil || !session.IsValid() {
		return nil, apperr.ErrUnauthorized("invalid or expired refresh token")
	}

	user, err := uc.userRepo.FindByID(ctx, tenantID, session.UserID)
	if err != nil || !user.IsActive() {
		return nil, apperr.ErrUnauthorized("user account unavailable")
	}

	roles := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		roles = append(roles, r.RoleCode)
	}

	if err := uc.sessionRepo.Revoke(ctx, session.ID); err != nil {
		return nil, apperr.ErrInternal("session rotation failed")
	}

	newSessionID := uuid.New()
	tokenPair, err := uc.jwtManager.GenerateTokenPair(
		user.ID.String(), tenantID.String(), newSessionID.String(),
		[]string{"*"}, roles, user.CollectPermissions(),
	)
	if err != nil {
		return nil, apperr.ErrInternal("token generation failed")
	}

	newSession := &domain.UserSession{
		ID:               newSessionID,
		UserID:           session.UserID,
		SessionTokenHash: jwtutil.HashRefreshToken(tokenPair.RefreshToken),
		IPAddress:        session.IPAddress,
		UserAgent:        session.UserAgent,
		ExpiresAt:        time.Now().UTC().Add(uc.refreshTTL),
	}
	if err := uc.sessionRepo.Save(ctx, newSession); err != nil {
		return nil, apperr.ErrInternal("session creation failed")
	}
	return tokenPair, nil
}

// LogoutUseCase revokes the active session.
type LogoutUseCase struct {
	sessionRepo repository.SessionRepository
	log         *zap.Logger
}

func NewLogoutUseCase(sessionRepo repository.SessionRepository, log *zap.Logger) *LogoutUseCase {
	return &LogoutUseCase{sessionRepo: sessionRepo, log: log}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, rawRefreshToken string) error {
	hash := jwtutil.HashRefreshToken(rawRefreshToken)
	session, err := uc.sessionRepo.FindByTokenHash(ctx, hash)
	if err != nil {
		return nil // idempotent
	}
	if err := uc.sessionRepo.Revoke(ctx, session.ID); err != nil {
		return apperr.ErrInternal("logout failed")
	}
	return nil
}
