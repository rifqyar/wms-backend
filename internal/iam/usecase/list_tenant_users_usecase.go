package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/iam/repository"
)

// ListTenantUsersUseCase lists active users in the current tenant for operational pickers.
type ListTenantUsersUseCase struct {
	Users repository.UserRepository
}

func NewListTenantUsersUseCase(users repository.UserRepository) *ListTenantUsersUseCase {
	return &ListTenantUsersUseCase{Users: users}
}

// TenantUserPicker is a minimal DTO for task assignment / worker profile UIs.
type TenantUserPicker struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
}

func (uc *ListTenantUsersUseCase) Execute(ctx context.Context, tenantID uuid.UUID, search string, limit int) ([]TenantUserPicker, error) {
	users, err := uc.Users.ListByTenant(ctx, tenantID, search, limit)
	if err != nil {
		return nil, err
	}
	out := make([]TenantUserPicker, 0, len(users))
	for i := range users {
		u := users[i]
		out = append(out, TenantUserPicker{
			ID:       u.ID,
			Username: u.Username,
			Email:    u.Email,
			FullName: u.FullName,
		})
	}
	return out, nil
}
