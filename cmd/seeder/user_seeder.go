package main

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	iam_domain "github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	"github.com/rifqyar/wms-backend/pkg/rbac"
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

	// 1. Setup Permissions (Sesuai dengan rbac.go)
	permissions := []struct {
		Code   string
		Name   string
		Module string
	}{
		// Platform / Master Data
		{string(rbac.Of(rbac.ModulePlatform, rbac.ActionRead)), "View Platform & Master Data", rbac.ModulePlatform},
		{string(rbac.Of(rbac.ModulePlatform, rbac.ActionCreate)), "Create Platform & Master Data", rbac.ModulePlatform},

		// Inventory
		{string(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)), "View Stock Balances", rbac.ModuleInventory},
		{string(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)), "Execute Stock Allocation", rbac.ModuleInventory},

		// WMS (Inbound/Outbound Execution)
		{string(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)), "View WMS Documents", rbac.ModuleWMS},
		{string(rbac.Of(rbac.ModuleWMS, rbac.ActionCreate)), "Create WMS Documents", rbac.ModuleWMS},
		{string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), "Execute Putaway & Picking", rbac.ModuleWMS},

		// OMS (Orders)
		{string(rbac.Of(rbac.ModuleOMS, rbac.ActionRead)), "View Sales Orders", rbac.ModuleOMS},
		{string(rbac.Of(rbac.ModuleOMS, rbac.ActionCreate)), "Create Sales Orders", rbac.ModuleOMS},
	}

	var allPerms []*iam_domain.Permission
	for _, p := range permissions {
		// Menggunakan helper createPermission yang sudah disesuaikan dengan struct DB
		perm := createPermission(db, p.Code, p.Name, p.Module)
		allPerms = append(allPerms, perm)
	}

	// 2. Setup Roles
	superAdminRole := createRole(db, tenants["PLATFORM"].ID, "SUPER_ADMIN", "Super Administrator", true)
	tenantAdminRole := createRole(db, tenants["FROZEN"].ID, "TENANT_ADMIN", "Tenant Administrator", false)
	warehouseOpRole := createRole(db, tenants["FROZEN"].ID, "WAREHOUSE_OPERATOR", "Warehouse Operator", false)
	
	indofoodAdminRole := createRole(db, tenants["INDOFOOD"].ID, "TENANT_ADMIN", "Tenant Administrator", false)
	indofoodOpRole := createRole(db, tenants["INDOFOOD"].ID, "WAREHOUSE_OPERATOR", "Warehouse Operator", false)

	unileverAdminRole := createRole(db, tenants["UNILEVER"].ID, "TENANT_ADMIN", "Tenant Administrator", false)
	unileverOpRole := createRole(db, tenants["UNILEVER"].ID, "WAREHOUSE_OPERATOR", "Warehouse Operator", false)

	kalbeAdminRole := createRole(db, tenants["KALBE"].ID, "TENANT_ADMIN", "Tenant Administrator", false)
	kalbeOpRole := createRole(db, tenants["KALBE"].ID, "WAREHOUSE_OPERATOR", "Warehouse Operator", false)

	ggrmAdminRole := createRole(db, tenants["GGRM"].ID, "TENANT_ADMIN", "Tenant Administrator", false)
	ggrmOpRole := createRole(db, tenants["GGRM"].ID, "WAREHOUSE_OPERATOR", "Warehouse Operator", false)

	// 3. Mapping Permissions to Roles
	for _, perm := range allPerms {
		// Super Admin dapet semua akses
		assignPermissionToRole(db, superAdminRole.ID, perm.ID)

		// Tenant Admin dapet semua KECUALI create platform/master data
		if perm.PermissionCode != string(rbac.Of(rbac.ModulePlatform, rbac.ActionCreate)) {
			assignPermissionToRole(db, tenantAdminRole.ID, perm.ID)
			assignPermissionToRole(db, indofoodAdminRole.ID, perm.ID)
			assignPermissionToRole(db, unileverAdminRole.ID, perm.ID)
			assignPermissionToRole(db, kalbeAdminRole.ID, perm.ID)
			assignPermissionToRole(db, ggrmAdminRole.ID, perm.ID)
		}

		// Warehouse Operator cuma dapet akses baca + eksekusi fisik gudang (WMS & Inventory Execute)
		if perm.PermissionCode == string(rbac.Of(rbac.ModuleInventory, rbac.ActionRead)) ||
			perm.PermissionCode == string(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)) ||
			perm.PermissionCode == string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)) {
			assignPermissionToRole(db, warehouseOpRole.ID, perm.ID)
			assignPermissionToRole(db, indofoodOpRole.ID, perm.ID)
			assignPermissionToRole(db, unileverOpRole.ID, perm.ID)
			assignPermissionToRole(db, kalbeOpRole.ID, perm.ID)
			assignPermissionToRole(db, ggrmOpRole.ID, perm.ID)
		}
	}

	// 4. Setup Super Admin
	createUser(db, tenants["PLATFORM"].ID, "Super Admin", "superadmin", "superadmin@wms.local", "SuperAdmin123!", superAdminRole.ID, true)

	// 5. Setup Frozen Tenant Users
	createUser(db, tenants["FROZEN"].ID, "Frozen Admin", "frozenadmin", "admin@frozenfood.local", "Admin123!", tenantAdminRole.ID, false)
	createUser(db, tenants["FROZEN"].ID, "Frozen Operator 1", "operator1", "operator1@frozenfood.local", "Operator123!", warehouseOpRole.ID, false)

	// 6. Setup Steel Tenant Users
	createUser(db, tenants["STEEL"].ID, "Steel Admin", "steeladmin", "admin@steel.local", "Admin123!", tenantAdminRole.ID, false)

	// 7. Setup Indofood Users
	createUser(db, tenants["INDOFOOD"].ID, "Indofood Admin", "indofoodadmin", "admin@indofood.co.id", "Admin123!", indofoodAdminRole.ID, false)
	createUser(db, tenants["INDOFOOD"].ID, "Indofood Operator", "indofoodop", "op@indofood.co.id", "Operator123!", indofoodOpRole.ID, false)

	// 8. Setup Unilever Users
	createUser(db, tenants["UNILEVER"].ID, "Unilever Admin", "unileveradmin", "admin@unilever.co.id", "Admin123!", unileverAdminRole.ID, false)
	createUser(db, tenants["UNILEVER"].ID, "Unilever Operator", "unileverop", "op@unilever.co.id", "Operator123!", unileverOpRole.ID, false)

	// 9. Setup Kalbe Users
	createUser(db, tenants["KALBE"].ID, "Kalbe Admin", "kalbeadmin", "admin@kalbe.co.id", "Admin123!", kalbeAdminRole.ID, false)
	createUser(db, tenants["KALBE"].ID, "Kalbe Operator", "kalbeop", "op@kalbe.co.id", "Operator123!", kalbeOpRole.ID, false)

	// 10. Setup Gudang Garam Users
	createUser(db, tenants["GGRM"].ID, "Gudang Garam Admin", "ggrmadmin", "admin@gudanggaramtbk.com", "Admin123!", ggrmAdminRole.ID, false)
	createUser(db, tenants["GGRM"].ID, "Gudang Garam Operator", "ggrmop", "op@gudanggaramtbk.com", "Operator123!", ggrmOpRole.ID, false)

	log_.Info("seeded users, roles, and permissions safely")
}

// ---- HELPER FUNCTIONS DENGAN LOGIC ANTI-DUPLIKAT / AMAN DARI PENGHAPUSAN ----

func createPermission(db *gorm.DB, code, name, module string) *iam_domain.Permission {
	var perm iam_domain.Permission

	// Cek berdasarkan permission_code biar idempotent
	if err := db.Where("permission_code = ?", code).First(&perm).Error; err != nil {
		perm = iam_domain.Permission{
			ID:             uuid.New(),
			PermissionCode: code,
			PermissionName: name,
			ModuleName:     module,
		}
		db.Create(&perm)
	}
	return &perm
}

func assignPermissionToRole(db *gorm.DB, roleID, permID uuid.UUID) {
	var rp iam_domain.RolePermission
	// Cek biar nggak duplikat mapping-nya
	if err := db.Where("role_id = ? AND permission_id = ?", roleID, permID).First(&rp).Error; err != nil {
		rp = iam_domain.RolePermission{
			RoleID:       roleID,
			PermissionID: permID,
		}
		db.Create(&rp)
	}
}

func createRole(db *gorm.DB, tenantID uuid.UUID, code, name string, isSystem bool) *iam_domain.Role {
	var role iam_domain.Role
	// Cek berdasarkan RoleCode biar data lama nggak ke-overwrite
	if err := db.Where("role_code = ? AND tenant_id = ?", code, tenantID).First(&role).Error; err != nil {
		role = iam_domain.Role{
			ID:           uuid.New(),
			TenantID:     tenantID,
			RoleCode:     code,
			RoleName:     name,
			IsSystemRole: isSystem,
		}
		db.Create(&role)
	}
	return &role
}

func createUser(db *gorm.DB, tenantID uuid.UUID, fullName, username, email, password string, roleID uuid.UUID, isSuper bool) {
	var user iam_domain.User
	// Ngecek by Username, biar user yang udah ada nggak nimpa data/password
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		userID := uuid.New()
		user = iam_domain.User{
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
		db.Create(&user)

		hash, _ := security.HashPassword(password)
		cred := iam_domain.Credential{
			UserID:       userID,
			PasswordHash: hash,
		}
		db.Create(&cred)

		if roleID != uuid.Nil {
			userRole := iam_domain.UserRole{
				UserID: userID,
				RoleID: roleID,
			}
			db.Create(&userRole)
		}
	}
}
