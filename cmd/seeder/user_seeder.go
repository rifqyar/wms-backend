package main

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	iam_domain "github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedUsersAndAuth generates realistic users, hashed passwords, roles, and permissions.
func SeedUsersAndAuth(tenants map[string]*shared_domain.Tenant) {
	db := dbManager.IAM()

	// Ensure schemas and tables exist
	db.Exec("CREATE SCHEMA IF NOT EXISTS identity;")
	db.Exec("CREATE SCHEMA IF NOT EXISTS auth;")
	db.Exec("CREATE SCHEMA IF NOT EXISTS authentication;")
	db.AutoMigrate(
		&iam_domain.User{},
		&iam_domain.UserProfile{},
		&iam_domain.Credential{},
		&iam_domain.Role{},
		&iam_domain.Permission{},
		&iam_domain.UserRole{},
		&iam_domain.RolePermission{},
	)

	// 1. Setup Roles
	superAdminRole := createRole(db, tenants["PLATFORM"].ID, "SUPER_ADMIN", "Super Administrator", true)
	tenantAdminRole := createRole(db, tenants["FROZEN"].ID, "TENANT_ADMIN", "Tenant Administrator", false)
	warehouseOpRole := createRole(db, tenants["FROZEN"].ID, "WAREHOUSE_OPERATOR", "Warehouse Operator", false)

	// 2. Setup Super Admin
	createUser(db, tenants["PLATFORM"].ID, "Super Admin", "superadmin", "superadmin@wms.local", "SuperAdmin123!", superAdminRole.ID, true)

	// 3. Setup Frozen Tenant Users
	createUser(db, tenants["FROZEN"].ID, "Frozen Admin", "frozenadmin", "admin@frozenfood.local", "Admin123!", tenantAdminRole.ID, false)
	createUser(db, tenants["FROZEN"].ID, "Frozen Operator 1", "operator1", "operator1@frozenfood.local", "Operator123!", warehouseOpRole.ID, false)

	// 4. Setup Steel Tenant Users
	createUser(db, tenants["STEEL"].ID, "Steel Admin", "steeladmin", "admin@steel.local", "Admin123!", tenantAdminRole.ID, false)

	log_.Info("seeded users and auth records")
}

func createRole(db interface{ Save(value interface{}) *gorm.DB }, tenantID uuid.UUID, code, name string, isSystem bool) *iam_domain.Role {
	dbTx := dbManager.IAM()
	role := &iam_domain.Role{
		ID:           uuid.New(),
		TenantID:     tenantID,
		RoleCode:     code,
		RoleName:     name,
		IsSystemRole: isSystem,
	}
	dbTx.Save(role)
	return role
}

func createUser(db interface{ Save(value interface{}) *gorm.DB }, tenantID uuid.UUID, fullName, username, email, password string, roleID uuid.UUID, isSuper bool) {
	dbTx := dbManager.IAM()

	userID := uuid.New()
	user := &iam_domain.User{
		ID:           userID,
		TenantID:     tenantID,
		Username:     username,
		Email:        email,
		FullName:     fullName,
		UserStatus:   iam_domain.UserStatusActive,
		IsSuperAdmin: isSuper,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	hash, _ := security.HashPassword(password)
	cred := &iam_domain.Credential{
		UserID:       userID,
		PasswordHash: hash,
	}

	dbTx.Save(user)
	dbTx.Save(cred)

	// Assign Role
	if roleID != uuid.Nil {
		userRole := &iam_domain.UserRole{
			UserID: userID,
			RoleID: roleID,
		}
		dbTx.Save(userRole)
	}
}
