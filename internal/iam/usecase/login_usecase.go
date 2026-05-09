// Package usecase contains the IAM business logic for authentication flows.
// Usecases coordinate domain objects, repositories, and infrastructure services.
// They MUST NOT contain HTTP/transport concerns.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/iam/repository"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/jwtutil"
)

// ---- Login Use Case ----------------------------------------------------

// LoginInput is the input DTO for the login use case.
type LoginInput struct {
	Email    string
	Password string
	// Context data for session creation.
	IPAddress string
	UserAgent string
}

// LoginOutput is the result of a successful login.
type LoginOutput struct {
	User         *domain.User
	TokenPair    *jwtutil.TokenPair
	SessionID    string
}

// LoginUseCase handles the user authentication flow.
type LoginUseCase struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtManager  *jwtutil.Manager
	log         *zap.Logger
	refreshTTL  time.Duration
}

// NewLoginUseCase creates a new LoginUseCase.
func NewLoginUseCase(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	jwtManager *jwtutil.Manager,
	log *zap.Logger,
	refreshTTL time.Duration,
) *LoginUseCase {
	return &LoginUseCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtManager:  jwtManager,
		log:         log,
		refreshTTL:  refreshTTL,
	}
}

// Execute runs the login use case.
// On success it returns a token pair and creates a new session record.
func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	tenantID := shared.MustTenantID(ctx).String()

	// 1. Resolve user by email within the tenant.
	user, err := uc.userRepo.FindByEmail(ctx, tenantID, input.Email)
	if err != nil {
		// Do not reveal whether the email exists.
		return nil, apperr.ErrUnauthorized("invalid credentials")
	}

	// 2. Check account status.
	if !user.IsActive() {
		uc.log.Warn("login attempt on locked/inactive account",
			zap.String("user_id", user.ID.String()),
			zap.String("status", string(user.Status)),
		)
		return nil, apperr.ErrUnauthorized("account is not available")
	}

	// 3. Verify password.
	if err := security.CheckPassword(user.PasswordHash, input.Password); err != nil {
		user.RecordFailedAttempt()
		_ = uc.userRepo.Update(ctx, user)
		return nil, apperr.ErrUnauthorized("invalid credentials")
	}

	// 4. Collect roles and permissions for JWT claims.
	roles := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		roles = append(roles, r.Code)
	}
	permissions := user.CollectPermissions()

	warehouseIDs := []string{"*"} // TODO: load from user-warehouse assignments

	// 5. Mint token pair.
	sessionID := uuid.NewString()
	tokenPair, err := uc.jwtManager.GenerateTokenPair(
		user.ID.String(), tenantID, sessionID,
		warehouseIDs, roles, permissions,
	)
	if err != nil {
		return nil, apperr.ErrInternal("token generation failed").WithCause(err)
	}

	// 6. Persist refresh token session (only the hash is stored).
	session := &domain.Session{
		ID:               sessionID,
		UserID:           user.ID.String(),
		TenantID:         tenantID,
		RefreshTokenHash: jwtutil.HashRefreshToken(tokenPair.RefreshToken),
		UserAgent:        input.UserAgent,
		IPAddress:        input.IPAddress,
		ExpiresAt:        time.Now().UTC().Add(uc.refreshTTL),
		CreatedAt:        time.Now().UTC(),
	}
	if err := uc.sessionRepo.Save(ctx, session); err != nil {
		return nil, apperr.ErrInternal("session creation failed").WithCause(err)
	}

	// 7. Update last login timestamp.
	user.ResetFailedAttempts()
	_ = uc.userRepo.Update(ctx, user)

	uc.log.Info("user logged in",
		zap.String("user_id", user.ID.String()),
		zap.String("tenant_id", tenantID),
		zap.String("session_id", sessionID),
	)

	return &LoginOutput{
		User:      user,
		TokenPair: tokenPair,
		SessionID: sessionID,
	}, nil
}
