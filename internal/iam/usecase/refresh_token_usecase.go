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
	accessRepo  repository.WarehouseAccessRepository
	portalRepo  repository.PortalAccountBindingRepository
	jwtManager  *jwtutil.Manager
	log         *zap.Logger
	refreshTTL  time.Duration
}

func NewRefreshTokenUseCase(
	sessionRepo repository.SessionRepository,
	userRepo repository.UserRepository,
	accessRepo repository.WarehouseAccessRepository,
	portalRepo repository.PortalAccountBindingRepository,
	jwtManager *jwtutil.Manager,
	log *zap.Logger,
	refreshTTL time.Duration,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{sessionRepo: sessionRepo, userRepo: userRepo,
		accessRepo: accessRepo, portalRepo: portalRepo, jwtManager: jwtManager, log: log, refreshTTL: refreshTTL}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, rawRefreshToken string) (*jwtutil.TokenPair, error) {
	hash := jwtutil.HashRefreshToken(rawRefreshToken)
	session, err := uc.sessionRepo.FindByTokenHash(ctx, hash)
	if err != nil || !session.IsValid() {
		return nil, apperr.ErrUnauthorized("invalid or expired refresh token")
	}

	user, err := uc.userRepo.FindByID(ctx, session.UserID)
	if err != nil || user == nil || !user.IsActive() {
		return nil, apperr.ErrUnauthorized("user account unavailable")
	}

	tenantID := user.TenantID

	roles := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		roles = append(roles, r.RoleCode)
	}
	warehouseIDs, err := uc.resolveWarehouseIDs(ctx, user, roles)
	if err != nil {
		return nil, apperr.ErrInternal("warehouse access resolution failed").WithCause(err)
	}
	portalContext, err := uc.resolvePortalContext(ctx, user, roles)
	if err != nil {
		return nil, err
	}

	if err := uc.sessionRepo.Revoke(ctx, session.ID); err != nil {
		return nil, apperr.ErrInternal("session rotation failed")
	}

	newSessionID := uuid.New()
	tokenPair, err := uc.jwtManager.GenerateTokenPairWithPortalContext(
		user.ID.String(), tenantID.String(), newSessionID.String(),
		warehouseIDs, roles, user.CollectPermissions(),
		portalContext,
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

func (uc *RefreshTokenUseCase) resolveWarehouseIDs(ctx context.Context, user *domain.User, roles []string) ([]string, error) {
	if user.IsSuperAdmin || hasTenantScopedRole(roles) {
		return []string{"*"}, nil
	}

	return uc.accessRepo.FindWarehouseIDsByUserTenant(ctx, user.ID, user.TenantID)
}

func (uc *RefreshTokenUseCase) resolvePortalContext(ctx context.Context, user *domain.User, roles []string) (jwtutil.PortalContext, error) {
	if !hasPortalRole(roles) {
		return jwtutil.PortalContext{}, nil
	}

	binding, err := uc.portalRepo.FindByUserTenant(ctx, user.ID, user.TenantID)
	if err != nil {
		return jwtutil.PortalContext{}, apperr.ErrInternal("portal account resolution failed").WithCause(err)
	}
	if binding == nil {
		return jwtutil.PortalContext{}, apperr.ErrForbidden("portal user is not linked to an external account")
	}
	if binding.IsCustomerPortal() {
		return jwtutil.PortalContext{
			PortalType: domain.PortalTypeCustomer,
			CustomerID: binding.CustomerID.String(),
		}, nil
	}
	if binding.IsSupplierPortal() {
		return jwtutil.PortalContext{
			PortalType: domain.PortalTypeSupplier,
			SupplierID: binding.SupplierID.String(),
		}, nil
	}
	return jwtutil.PortalContext{}, apperr.ErrForbidden("invalid portal account binding")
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
