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
)

// AdminUserUseCase handles user management for superadmin and tenant admins.
type AdminUserUseCase struct {
	userRepo      repository.UserRepository
	credRepo      repository.CredentialRepository
	roleRepo      repository.RoleRepository
	accessRepo    repository.WarehouseAccessRepository
	warehouseRepo repository.WarehouseRepository
	log           *zap.Logger
}

func NewAdminUserUseCase(
	userRepo repository.UserRepository,
	credRepo repository.CredentialRepository,
	roleRepo repository.RoleRepository,
	accessRepo repository.WarehouseAccessRepository,
	warehouseRepo repository.WarehouseRepository,
	log *zap.Logger,
) *AdminUserUseCase {
	return &AdminUserUseCase{
		userRepo:      userRepo,
		credRepo:      credRepo,
		roleRepo:      roleRepo,
		accessRepo:    accessRepo,
		warehouseRepo: warehouseRepo,
		log:           log,
	}
}

type AdminUserDTO struct {
	ID         uuid.UUID  `json:"id"`
	TenantID   uuid.UUID  `json:"tenant_id"`
	Username   string     `json:"username"`
	Email      string     `json:"email"`
	FullName   string     `json:"full_name"`
	UserStatus int16      `json:"user_status"`
	IsSuperAdmin bool     `json:"is_super_admin"`
	Roles      []RoleDTO  `json:"roles"`
	WarehouseIDs []string `json:"warehouse_ids"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type RoleDTO struct {
	ID           uuid.UUID `json:"id"`
	RoleCode     string    `json:"role_code"`
	RoleName     string    `json:"role_name"`
	IsSystemRole bool      `json:"is_system_role"`
}

type ListUsersInput struct {
	TenantID uuid.UUID // zero = all tenants (superadmin)
	Search   string
	Page     int
	Limit    int
}

type CreateUserInput struct {
	TenantID   uuid.UUID   `json:"tenant_id"`
	Username   string      `json:"username"`
	Email      string      `json:"email"`
	FullName   string      `json:"full_name"`
	Password   string      `json:"password"`
	RoleIDs    []uuid.UUID `json:"role_ids"`
	WarehouseIDs []uuid.UUID `json:"warehouse_ids"`
}

type UpdateUserInput struct {
	FullName   *string `json:"full_name,omitempty"`
	Email      *string `json:"email,omitempty"`
	UserStatus *int16  `json:"user_status,omitempty"`
}

func (uc *AdminUserUseCase) ListUsers(ctx context.Context, input ListUsersInput) ([]AdminUserDTO, int64, error) {
	var users []domain.User
	var total int64
	var err error

	if input.TenantID == uuid.Nil {
		users, total, err = uc.userRepo.ListAllWithRoles(ctx, input.Search, input.Page, input.Limit)
	} else {
		users, total, err = uc.userRepo.ListByTenantWithRoles(ctx, input.TenantID, input.Search, input.Page, input.Limit)
	}
	if err != nil {
		uc.log.Error("admin: failed to list users", zap.Error(err))
		return nil, 0, apperr.ErrInternal("failed to list users").WithCause(err)
	}

	dtos := make([]AdminUserDTO, 0, len(users))
	for i := range users {
		dtos = append(dtos, uc.toAdminUserDTO(ctx, &users[i]))
	}
	return dtos, total, nil
}

func (uc *AdminUserUseCase) GetUser(ctx context.Context, userID uuid.UUID) (*AdminUserDTO, error) {
	user, err := uc.userRepo.FindByIDWithRoles(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return nil, apperr.ErrNotFound("user")
	}

	dto := uc.toAdminUserDTO(ctx, user)
	return &dto, nil
}

func (uc *AdminUserUseCase) CreateUser(ctx context.Context, input CreateUserInput) (*AdminUserDTO, error) {
	if input.Username == "" || input.Email == "" || input.FullName == "" || input.Password == "" {
		return nil, apperr.ErrBadRequest("username, email, full_name, and password are required")
	}
	if len(input.Password) < 8 {
		return nil, apperr.ErrBadRequest("password must be at least 8 characters")
	}

	existing, err := uc.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, apperr.ErrInternal("failed to check user existence").WithCause(err)
	}
	if existing != nil {
		return nil, apperr.ErrConflict("a user with this email already exists")
	}

	user := &domain.User{
		TenantID:   input.TenantID,
		Username:   input.Username,
		Email:      input.Email,
		FullName:   input.FullName,
		UserStatus: domain.UserStatusActive,
	}
	if err := uc.userRepo.Save(ctx, user); err != nil {
		uc.log.Error("admin: failed to create user", zap.Error(err))
		return nil, apperr.ErrInternal("failed to create user").WithCause(err)
	}

	hash, err := security.HashPassword(input.Password)
	if err != nil {
		uc.log.Error("admin: failed to hash password", zap.Error(err))
		return nil, apperr.ErrInternal("password hashing failed").WithCause(err)
	}
	cred := &domain.Credential{
		UserID:       user.ID,
		PasswordHash: hash,
	}
	if err := uc.credRepo.Save(ctx, cred); err != nil {
		uc.log.Error("admin: failed to save credential", zap.Error(err))
		return nil, apperr.ErrInternal("failed to create credential").WithCause(err)
	}

	if len(input.RoleIDs) > 0 {
		if err := uc.userRepo.AssignRoles(ctx, user.ID, input.RoleIDs); err != nil {
			uc.log.Error("admin: failed to assign roles", zap.Error(err))
			return nil, apperr.ErrInternal("failed to assign roles").WithCause(err)
		}
	}

	if len(input.WarehouseIDs) > 0 {
		if err := uc.accessRepo.ReplaceUserAccess(ctx, user.ID, input.TenantID, input.WarehouseIDs); err != nil {
			uc.log.Error("admin: failed to assign warehouse access", zap.Error(err))
			return nil, apperr.ErrInternal("failed to assign warehouse access").WithCause(err)
		}
	}

	user, err = uc.userRepo.FindByIDWithRoles(ctx, user.ID)
	if err != nil || user == nil {
		return nil, apperr.ErrInternal("user created but failed to reload")
	}

	dto := uc.toAdminUserDTO(ctx, user)
	return &dto, nil
}

func (uc *AdminUserUseCase) UpdateUser(ctx context.Context, userID uuid.UUID, input UpdateUserInput) (*AdminUserDTO, error) {
	user, err := uc.userRepo.FindByIDWithRoles(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return nil, apperr.ErrNotFound("user")
	}

	if input.FullName != nil {
		user.FullName = *input.FullName
	}
	if input.Email != nil {
		user.Email = *input.Email
	}
	if input.UserStatus != nil {
		user.UserStatus = domain.UserStatus(*input.UserStatus)
	}

	if err := uc.userRepo.Update(ctx, user); err != nil {
		uc.log.Error("admin: failed to update user", zap.Error(err))
		return nil, apperr.ErrInternal("failed to update user").WithCause(err)
	}

	dto := uc.toAdminUserDTO(ctx, user)
	return &dto, nil
}

func (uc *AdminUserUseCase) AssignRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error {
	user, err := uc.userRepo.FindByID(ctx, userID)
	if err != nil {
		return apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return apperr.ErrNotFound("user")
	}
	return uc.userRepo.AssignRoles(ctx, userID, roleIDs)
}

func (uc *AdminUserUseCase) AssignWarehouseAccess(ctx context.Context, userID, tenantID uuid.UUID, warehouseIDs []uuid.UUID) error {
	user, err := uc.userRepo.FindByID(ctx, userID)
	if err != nil {
		return apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return apperr.ErrNotFound("user")
	}
	return uc.accessRepo.ReplaceUserAccess(ctx, userID, tenantID, warehouseIDs)
}

func (uc *AdminUserUseCase) ListWarehouseUsers(ctx context.Context, warehouseID, tenantID uuid.UUID) ([]AdminUserDTO, error) {
	var users []domain.User
	var err error

	if tenantID == uuid.Nil {
		users, err = uc.accessRepo.FindUsersByWarehouseAll(ctx, warehouseID)
	} else {
		users, err = uc.accessRepo.FindUsersByWarehouse(ctx, warehouseID, tenantID)
	}
	if err != nil {
		uc.log.Error("admin: failed to list warehouse users", zap.Error(err))
		return nil, apperr.ErrInternal("failed to list warehouse users").WithCause(err)
	}

	dtos := make([]AdminUserDTO, 0, len(users))
	for i := range users {
		fullUser, err := uc.userRepo.FindByIDWithRoles(ctx, users[i].ID)
		if err != nil || fullUser == nil {
			continue
		}
		dtos = append(dtos, uc.toAdminUserDTO(ctx, fullUser))
	}
	return dtos, nil
}

func (uc *AdminUserUseCase) toAdminUserDTO(ctx context.Context, user *domain.User) AdminUserDTO {
	dto := AdminUserDTO{
		ID:           user.ID,
		TenantID:     user.TenantID,
		Username:     user.Username,
		Email:        user.Email,
		FullName:     user.FullName,
		UserStatus:   int16(user.UserStatus),
		IsSuperAdmin: user.IsSuperAdmin,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Roles:        make([]RoleDTO, 0, len(user.Roles)),
	}

	for _, r := range user.Roles {
		dto.Roles = append(dto.Roles, RoleDTO{
			ID:           r.ID,
			RoleCode:     r.RoleCode,
			RoleName:     r.RoleName,
			IsSystemRole: r.IsSystemRole,
		})
	}

	whIDs, err := uc.accessRepo.FindWarehouseIDsByUserTenant(ctx, user.ID, user.TenantID)
	if err == nil {
		dto.WarehouseIDs = whIDs
	}

	return dto
}
