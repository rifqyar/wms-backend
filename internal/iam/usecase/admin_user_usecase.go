package usecase

import (
	"context"
	"strings"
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
	ID           uuid.UUID `json:"id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	FullName     string    `json:"full_name"`
	UserStatus   int16     `json:"user_status"`
	IsSuperAdmin bool      `json:"is_super_admin"`
	Roles        []RoleDTO `json:"roles"`
	WarehouseIDs []string  `json:"warehouse_ids"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RoleDTO struct {
	ID           uuid.UUID `json:"id"`
	RoleCode     string    `json:"role_code"`
	RoleName     string    `json:"role_name"`
	IsSystemRole bool      `json:"is_system_role"`
}

type ListUsersInput struct {
	TenantID          uuid.UUID // zero = all tenants (superadmin)
	Search            string
	Page              int
	Limit             int
	AdminTenantID     uuid.UUID
	AdminRoles        []string
	AdminWarehouseIDs []string
}

type CreateUserInput struct {
	TenantID          uuid.UUID   `json:"tenant_id"`
	Username          string      `json:"username"`
	Email             string      `json:"email"`
	FullName          string      `json:"full_name"`
	Password          string      `json:"password"`
	RoleIDs           []uuid.UUID `json:"role_ids"`
	WarehouseIDs      []uuid.UUID `json:"warehouse_ids"`
	AdminTenantID     uuid.UUID   `json:"-"`
	AdminRoles        []string    `json:"-"`
	AdminWarehouseIDs []string    `json:"-"`
}

type UpdateUserInput struct {
	FullName          *string   `json:"full_name,omitempty"`
	Email             *string   `json:"email,omitempty"`
	UserStatus        *int16    `json:"user_status,omitempty"`
	AdminTenantID     uuid.UUID `json:"-"`
	AdminRoles        []string  `json:"-"`
	AdminWarehouseIDs []string  `json:"-"`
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
		dto := uc.toAdminUserDTO(ctx, &users[i])
		if canAdminViewUser(input.AdminRoles, input.AdminWarehouseIDs, input.AdminTenantID, dto) {
			dtos = append(dtos, dto)
		}
	}
	if shouldFilterAdminScope(input.AdminRoles) {
		total = int64(len(dtos))
	}
	return dtos, total, nil
}

func (uc *AdminUserUseCase) GetUser(ctx context.Context, userID uuid.UUID, adminTenantID uuid.UUID, adminRoles []string, adminWarehouseIDs []string) (*AdminUserDTO, error) {
	user, err := uc.userRepo.FindByIDWithRoles(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return nil, apperr.ErrNotFound("user")
	}

	dto := uc.toAdminUserDTO(ctx, user)
	if !canAdminViewUser(adminRoles, adminWarehouseIDs, adminTenantID, dto) {
		return nil, apperr.ErrForbidden("insufficient user management scope")
	}
	return &dto, nil
}

func (uc *AdminUserUseCase) CreateUser(ctx context.Context, input CreateUserInput) (*AdminUserDTO, error) {
	if input.Username == "" || input.Email == "" || input.FullName == "" || input.Password == "" {
		return nil, apperr.ErrBadRequest("username, email, full_name, and password are required")
	}
	if len(input.Password) < 8 {
		return nil, apperr.ErrBadRequest("password must be at least 8 characters")
	}
	if input.AdminTenantID != uuid.Nil && input.TenantID != input.AdminTenantID {
		return nil, apperr.ErrTenantViolation()
	}
	if hasAnyRole(input.AdminRoles, "ADMIN_WAREHOUSE", "WAREHOUSE_ADMIN") && !hasAnyRole(input.AdminRoles, "SUPER_ADMIN", "SUPERADMIN", "ADMIN_TENANT", "TENANT_ADMIN") {
		if len(input.RoleIDs) == 0 || len(input.WarehouseIDs) == 0 {
			return nil, apperr.ErrBadRequest("warehouse admin must assign an operator role and warehouse access")
		}
	}
	if err := uc.validateManagedRoleIDs(ctx, input.TenantID, input.AdminRoles, input.RoleIDs); err != nil {
		return nil, err
	}
	if !canAdminManageWarehouses(input.AdminRoles, input.AdminWarehouseIDs, input.WarehouseIDs) {
		return nil, apperr.ErrForbidden("warehouse admin can only assign access to their own warehouse scope")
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
	if !canAdminViewUser(input.AdminRoles, input.AdminWarehouseIDs, input.AdminTenantID, dto) {
		return nil, apperr.ErrForbidden("created user is outside your management scope")
	}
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
	existing := uc.toAdminUserDTO(ctx, user)
	if !canAdminViewUser(input.AdminRoles, input.AdminWarehouseIDs, input.AdminTenantID, existing) {
		return nil, apperr.ErrForbidden("insufficient user management scope")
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

func (uc *AdminUserUseCase) AssignRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID, adminTenantID uuid.UUID, adminRoles []string, adminWarehouseIDs []string) error {
	user, err := uc.userRepo.FindByIDWithRoles(ctx, userID)
	if err != nil {
		return apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return apperr.ErrNotFound("user")
	}
	if !canAdminViewUser(adminRoles, adminWarehouseIDs, adminTenantID, uc.toAdminUserDTO(ctx, user)) {
		return apperr.ErrForbidden("insufficient user management scope")
	}
	if hasAnyRole(adminRoles, "ADMIN_WAREHOUSE", "WAREHOUSE_ADMIN") && !hasAnyRole(adminRoles, "SUPER_ADMIN", "SUPERADMIN", "ADMIN_TENANT", "TENANT_ADMIN") && len(roleIDs) == 0 {
		return apperr.ErrBadRequest("warehouse admin must assign at least one operator role")
	}
	if err := uc.validateManagedRoleIDs(ctx, user.TenantID, adminRoles, roleIDs); err != nil {
		return err
	}
	return uc.userRepo.AssignRoles(ctx, userID, roleIDs)
}

func (uc *AdminUserUseCase) AssignWarehouseAccess(ctx context.Context, userID, tenantID uuid.UUID, warehouseIDs []uuid.UUID, adminTenantID uuid.UUID, adminRoles []string, adminWarehouseIDs []string) error {
	user, err := uc.userRepo.FindByIDWithRoles(ctx, userID)
	if err != nil {
		return apperr.ErrInternal("failed to fetch user").WithCause(err)
	}
	if user == nil {
		return apperr.ErrNotFound("user")
	}
	if user.TenantID != tenantID {
		return apperr.ErrTenantViolation()
	}
	if adminTenantID != uuid.Nil && tenantID != adminTenantID {
		return apperr.ErrTenantViolation()
	}
	if !canAdminViewUser(adminRoles, adminWarehouseIDs, adminTenantID, uc.toAdminUserDTO(ctx, user)) {
		return apperr.ErrForbidden("insufficient user management scope")
	}
	if !canAdminManageWarehouses(adminRoles, adminWarehouseIDs, warehouseIDs) {
		return apperr.ErrForbidden("warehouse admin can only assign access to their own warehouse scope")
	}
	return uc.accessRepo.ReplaceUserAccess(ctx, userID, tenantID, warehouseIDs)
}

func (uc *AdminUserUseCase) ListWarehouseUsers(ctx context.Context, warehouseID, tenantID uuid.UUID, adminTenantID uuid.UUID, adminRoles []string, adminWarehouseIDs []string) ([]AdminUserDTO, error) {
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
		dto := uc.toAdminUserDTO(ctx, fullUser)
		if canAdminViewUser(adminRoles, adminWarehouseIDs, adminTenantID, dto) {
			dtos = append(dtos, dto)
		}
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

func (uc *AdminUserUseCase) validateManagedRoleIDs(ctx context.Context, tenantID uuid.UUID, adminRoles []string, roleIDs []uuid.UUID) error {
	if len(roleIDs) == 0 {
		return nil
	}
	roles, err := uc.roleRepo.FindAllByTenant(ctx, tenantID)
	if err != nil {
		return apperr.ErrInternal("failed to validate roles").WithCause(err)
	}
	allowed := map[uuid.UUID]bool{}
	for _, role := range roles {
		if canAdminManageRole(adminRoles, role.RoleCode) {
			allowed[role.ID] = true
		}
	}
	for _, id := range roleIDs {
		if !allowed[id] {
			return apperr.ErrForbidden("cannot assign role outside your management scope")
		}
	}
	return nil
}

func shouldFilterAdminScope(adminRoles []string) bool {
	return !hasAnyRole(adminRoles, "SUPER_ADMIN", "SUPERADMIN", "ADMIN_TENANT", "TENANT_ADMIN")
}

func canAdminViewUser(adminRoles, adminWarehouseIDs []string, adminTenantID uuid.UUID, user AdminUserDTO) bool {
	if hasAnyRole(adminRoles, "SUPER_ADMIN", "SUPERADMIN") {
		return true
	}
	if adminTenantID != uuid.Nil && user.TenantID != adminTenantID {
		return false
	}
	if hasAnyRole(adminRoles, "ADMIN_TENANT", "TENANT_ADMIN") {
		return !user.IsSuperAdmin
	}
	if hasAnyRole(adminRoles, "ADMIN_WAREHOUSE", "WAREHOUSE_ADMIN") {
		if user.IsSuperAdmin || !hasOnlyWarehouseOperatorRoles(user.Roles) {
			return false
		}
		return hasWarehouseIntersection(adminWarehouseIDs, user.WarehouseIDs)
	}
	return false
}

func canAdminManageRole(adminRoles []string, targetRoleCode string) bool {
	code := strings.ToUpper(strings.TrimSpace(targetRoleCode))
	if hasAnyRole(adminRoles, "SUPER_ADMIN", "SUPERADMIN") {
		return true
	}
	if hasAnyRole(adminRoles, "ADMIN_TENANT", "TENANT_ADMIN") {
		return code != "SUPER_ADMIN" && code != "SUPERADMIN"
	}
	if hasAnyRole(adminRoles, "ADMIN_WAREHOUSE", "WAREHOUSE_ADMIN") {
		return isWarehouseOperatorRole(code)
	}
	return false
}

func canAdminManageWarehouses(adminRoles, adminWarehouseIDs []string, targetWarehouseIDs []uuid.UUID) bool {
	if hasAnyRole(adminRoles, "SUPER_ADMIN", "SUPERADMIN", "ADMIN_TENANT", "TENANT_ADMIN") {
		return true
	}
	if !hasAnyRole(adminRoles, "ADMIN_WAREHOUSE", "WAREHOUSE_ADMIN") {
		return false
	}
	allowed := map[string]bool{}
	for _, id := range adminWarehouseIDs {
		allowed[id] = true
	}
	for _, id := range targetWarehouseIDs {
		if !allowed[id.String()] {
			return false
		}
	}
	return true
}

func hasOnlyWarehouseOperatorRoles(roles []RoleDTO) bool {
	if len(roles) == 0 {
		return false
	}
	for _, role := range roles {
		if !isWarehouseOperatorRole(role.RoleCode) {
			return false
		}
	}
	return true
}

func isWarehouseOperatorRole(roleCode string) bool {
	switch strings.ToUpper(strings.TrimSpace(roleCode)) {
	case "OPERATIONAL_WAREHOUSE", "WAREHOUSE_OPERATOR", "OPERATOR":
		return true
	default:
		return false
	}
}

func hasWarehouseIntersection(adminWarehouseIDs []string, userWarehouseIDs []string) bool {
	for _, id := range adminWarehouseIDs {
		if id == "*" {
			return true
		}
		for _, userID := range userWarehouseIDs {
			if id == userID {
				return true
			}
		}
	}
	return false
}

func hasAnyRole(roles []string, candidates ...string) bool {
	for _, role := range roles {
		for _, candidate := range candidates {
			if strings.EqualFold(role, candidate) {
				return true
			}
		}
	}
	return false
}
