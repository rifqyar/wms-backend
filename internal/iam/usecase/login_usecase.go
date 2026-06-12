// Package usecase contains the IAM business logic for authentication flows.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/iam/repository"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/jwtutil"
)

// LoginInput is the input DTO for the login use case.
type LoginInput struct {
	Email     string
	Password  string
	IPAddress string
	UserAgent string
}

// LoginOutput is the result of a successful login.
type LoginOutput struct {
	User          *domain.User
	TokenPair     *jwtutil.TokenPair
	SessionID     uuid.UUID
	PortalContext jwtutil.PortalContext
}

// LoginUseCase handles the user authentication flow.
type LoginUseCase struct {
	userRepo    repository.UserRepository
	credRepo    repository.CredentialRepository
	accessRepo  repository.WarehouseAccessRepository
	portalRepo  repository.PortalAccountBindingRepository
	sessionRepo repository.SessionRepository
	jwtManager  *jwtutil.Manager
	log         *zap.Logger
	refreshTTL  time.Duration
}

func NewLoginUseCase(
	userRepo repository.UserRepository,
	credRepo repository.CredentialRepository,
	accessRepo repository.WarehouseAccessRepository,
	portalRepo repository.PortalAccountBindingRepository,
	sessionRepo repository.SessionRepository,
	jwtManager *jwtutil.Manager,
	log *zap.Logger,
	refreshTTL time.Duration,
) *LoginUseCase {
	return &LoginUseCase{
		userRepo:    userRepo,
		credRepo:    credRepo,
		accessRepo:  accessRepo,
		portalRepo:  portalRepo,
		sessionRepo: sessionRepo,
		jwtManager:  jwtManager,
		log:         log,
		refreshTTL:  refreshTTL,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	// 1. Resolve user by email across all tenants
	user, err := uc.userRepo.FindByEmail(ctx, input.Email)
	if err != nil || user == nil {
		return nil, apperr.ErrUnauthorized("invalid credentials")
	}

	if !user.IsActive() {
		uc.log.Warn("login attempt on locked/inactive account",
			zap.String("user_id", user.ID.String()),
			zap.Int16("status", int16(user.UserStatus)),
		)
		return nil, apperr.ErrUnauthorized("account is not available")
	}

	tenantID := user.TenantID

	// 2. Fetch credentials
	cred, err := uc.credRepo.FindByUserID(ctx, tenantID, user.ID)
	if err != nil {
		return nil, apperr.ErrUnauthorized("invalid credentials")
	}

	if cred.IsLocked() {
		return nil, apperr.ErrUnauthorized("account is locked due to too many failed attempts")
	}

	// 3. Verify password
	if err := security.CheckPassword(cred.PasswordHash, input.Password); err != nil {
		cred.RecordFailedAttempt(5, 15*time.Minute)
		_ = uc.credRepo.Update(ctx, cred)
		return nil, apperr.ErrUnauthorized("invalid credentials")
	}

	// 4. Collect roles and permissions
	roles := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		roles = append(roles, r.RoleCode)
	}
	permissions := user.CollectPermissions()
	warehouseIDs, err := uc.resolveWarehouseIDs(ctx, user, roles)
	if err != nil {
		return nil, apperr.ErrInternal("warehouse access resolution failed").WithCause(err)
	}
	portalContext, err := uc.resolvePortalContext(ctx, user, roles)
	if err != nil {
		return nil, err
	}

	// 5. Mint tokens
	sessionID := uuid.New()
	tokenPair, err := uc.jwtManager.GenerateTokenPairWithPortalContext(
		user.ID.String(), tenantID.String(), sessionID.String(),
		warehouseIDs, roles, permissions,
		portalContext,
	)
	if err != nil {
		return nil, apperr.ErrInternal("token generation failed").WithCause(err)
	}

	// 6. Persist session
	session := &domain.UserSession{
		ID:               sessionID,
		UserID:           user.ID,
		SessionTokenHash: jwtutil.HashRefreshToken(tokenPair.RefreshToken),
		IPAddress:        input.IPAddress,
		UserAgent:        input.UserAgent,
		ExpiresAt:        time.Now().UTC().Add(uc.refreshTTL),
	}
	if err := uc.sessionRepo.Save(ctx, session); err != nil {
		return nil, apperr.ErrInternal("session creation failed").WithCause(err)
	}

	// 7. Reset failed attempts
	cred.ResetFailedAttempts()
	_ = uc.credRepo.Update(ctx, cred)

	return &LoginOutput{
		User:          user,
		TokenPair:     tokenPair,
		SessionID:     sessionID,
		PortalContext: portalContext,
	}, nil
}

func (uc *LoginUseCase) resolveWarehouseIDs(ctx context.Context, user *domain.User, roles []string) ([]string, error) {
	if user.IsSuperAdmin || hasTenantScopedRole(roles) {
		return []string{"*"}, nil
	}

	return uc.accessRepo.FindWarehouseIDsByUserTenant(ctx, user.ID, user.TenantID)
}

func hasTenantScopedRole(roles []string) bool {
	for _, role := range roles {
		switch role {
		case "SUPER_ADMIN", "SUPERADMIN", "ADMIN_TENANT", "MANAGER_TENANT":
			return true
		}
	}
	return false
}

func (uc *LoginUseCase) resolvePortalContext(ctx context.Context, user *domain.User, roles []string) (jwtutil.PortalContext, error) {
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

func hasPortalRole(roles []string) bool {
	for _, role := range roles {
		switch role {
		case "CUSTOMER_ADMIN", "CUSTOMER_USER", "SUPPLIER_ADMIN", "SUPPLIER_USER":
			return true
		}
	}
	return false
}
