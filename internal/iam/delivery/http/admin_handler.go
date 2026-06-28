package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/iam/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// AdminHandler holds all IAM admin HTTP handlers.
type AdminHandler struct {
	tenantUC    *usecase.AdminTenantUseCase
	userUC      *usecase.AdminUserUseCase
	roleUC      *usecase.AdminRoleUseCase
	warehouseUC *usecase.AdminWarehouseUseCase
}

func NewAdminHandler(
	tenantUC *usecase.AdminTenantUseCase,
	userUC *usecase.AdminUserUseCase,
	roleUC *usecase.AdminRoleUseCase,
	warehouseUC *usecase.AdminWarehouseUseCase,
) *AdminHandler {
	return &AdminHandler{
		tenantUC:    tenantUC,
		userUC:      userUC,
		roleUC:      roleUC,
		warehouseUC: warehouseUC,
	}
}

// RegisterAdminRoutes attaches IAM admin routes to the given router group.
func RegisterAdminRoutes(rg *gin.RouterGroup, h *AdminHandler, authMw gin.HandlerFunc) {
	admin := rg.Group("/iam/admin")
	admin.Use(authMw)
	{
		// ---- Superadmin: Tenant management ----
		tenants := admin.Group("")
		tenants.Use(middleware.RequirePermission(rbac.PermissionIAMTenantManage))
		{
			tenants.GET("/tenants", h.ListTenants)
			tenants.GET("/tenants/:id", h.GetTenant)
			tenants.POST("/tenants", h.CreateTenant)
			tenants.PUT("/tenants/:id", h.UpdateTenant)
			tenants.PATCH("/tenants/:id/subscription", h.UpdateSubscription)
		}

		// ---- Tenant admin + Superadmin: User management ----
		users := admin.Group("")
		users.Use(middleware.TenantScope(), middleware.RequirePermission(rbac.PermissionIAMUserManage))
		{
			users.GET("/users", h.ListUsers)
			users.GET("/users/:id", h.GetUser)
			users.POST("/users", h.CreateUser)
			users.PUT("/users/:id", h.UpdateUser)
			users.PUT("/users/:id/roles", h.AssignUserRoles)
			users.PUT("/users/:id/warehouse-access", h.AssignWarehouseAccess)
			users.GET("/warehouse-users", h.ListWarehouseUsers)
		}

		// ---- Tenant admin: Role & permission management ----
		roles := admin.Group("")
		roles.Use(middleware.TenantScope(), middleware.RequirePermission(rbac.PermissionIAMRoleManage))
		{
			roles.GET("/roles", h.ListRoles)
			roles.GET("/permissions", h.ListPermissions)
		}

		// ---- Tenant admin: Warehouse management ----
		warehouses := admin.Group("")
		warehouses.Use(middleware.TenantScope(), middleware.RequirePermission(rbac.PermissionIAMWarehouseManage))
		{
			warehouses.GET("/warehouses", h.ListAdminWarehouses)
			warehouses.POST("/warehouses", h.CreateWarehouse)
			warehouses.PUT("/warehouses/:id", h.UpdateWarehouse)
		}
	}
}

// ---- Tenant Management Handlers -----------------------------------------

func (h *AdminHandler) ListTenants(c *gin.Context) {
	tenants, err := h.tenantUC.ListTenants(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "tenants retrieved", tenants)
}

func (h *AdminHandler) GetTenant(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid tenant ID"))
		return
	}
	tenant, err := h.tenantUC.GetTenant(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "tenant retrieved", tenant)
}

func (h *AdminHandler) CreateTenant(c *gin.Context) {
	var req usecase.CreateTenantInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	tenant, err := h.tenantUC.CreateTenant(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "tenant created", tenant)
}

func (h *AdminHandler) UpdateTenant(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid tenant ID"))
		return
	}
	var req usecase.UpdateTenantInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	tenant, err := h.tenantUC.UpdateTenant(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "tenant updated", tenant)
}

func (h *AdminHandler) UpdateSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid tenant ID"))
		return
	}
	var req struct {
		SubscriptionPlan string `json:"subscription_plan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	tenant, err := h.tenantUC.UpdateSubscription(c.Request.Context(), id, req.SubscriptionPlan)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "subscription updated", tenant)
}

// ---- User Management Handlers -------------------------------------------

func (h *AdminHandler) ListUsers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	var tenantID uuid.UUID
	if principal.IsSuperAdmin() {
		if tidStr := c.Query("tenant_id"); tidStr != "" {
			tenantID, _ = uuid.Parse(tidStr)
		}
	} else {
		tenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	search := c.Query("q")
	page := 1
	limit := 20
	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	users, total, err := h.userUC.ListUsers(c.Request.Context(), usecase.ListUsersInput{
		TenantID: tenantID,
		Search:   search,
		Page:     page,
		Limit:    limit,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "users retrieved", users, gin.H{
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": (total + int64(limit) - 1) / int64(limit),
	})
}

func (h *AdminHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid user ID"))
		return
	}
	user, err := h.userUC.GetUser(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "user retrieved", user)
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	var req usecase.CreateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if principal.IsSuperAdmin() {
		if req.TenantID == uuid.Nil {
			response.Error(c, apperr.ErrBadRequest("tenant_id is required when creating a user as superadmin"))
			return
		}
	} else {
		req.TenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	user, err := h.userUC.CreateUser(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "user created", user)
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid user ID"))
		return
	}
	var req usecase.UpdateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	user, err := h.userUC.UpdateUser(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "user updated", user)
}

func (h *AdminHandler) AssignUserRoles(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid user ID"))
		return
	}
	var req struct {
		RoleIDs []uuid.UUID `json:"role_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if err := h.userUC.AssignRoles(c.Request.Context(), id, req.RoleIDs); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "roles assigned", nil)
}

func (h *AdminHandler) AssignWarehouseAccess(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid user ID"))
		return
	}
	var req struct {
		TenantID      uuid.UUID   `json:"tenant_id"`
		WarehouseIDs []uuid.UUID `json:"warehouse_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	tenantID := req.TenantID
	if !principal.IsSuperAdmin() {
		tenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	if err := h.userUC.AssignWarehouseAccess(c.Request.Context(), id, tenantID, req.WarehouseIDs); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouse access updated", nil)
}

func (h *AdminHandler) ListWarehouseUsers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	var tenantID uuid.UUID
	if !principal.IsSuperAdmin() {
		tenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	warehouseIDStr := middleware.GetWarehouseID(c)
	if warehouseIDStr == "" {
		warehouseIDStr = c.Query("warehouse_id")
	}
	if warehouseIDStr == "" {
		response.Error(c, apperr.ErrBadRequest("warehouse_id is required"))
		return
	}
	warehouseID, err := uuid.Parse(warehouseIDStr)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid warehouse ID"))
		return
	}

	users, err := h.userUC.ListWarehouseUsers(c.Request.Context(), warehouseID, tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouse users retrieved", users)
}

// ---- Role & Permission Handlers -----------------------------------------

func (h *AdminHandler) ListRoles(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	var tenantID uuid.UUID
	if principal.IsSuperAdmin() {
		if tidStr := c.Query("tenant_id"); tidStr != "" {
			tenantID, _ = uuid.Parse(tidStr)
		}
	} else {
		tenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	roles, err := h.roleUC.ListRoles(c.Request.Context(), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "roles retrieved", roles)
}

func (h *AdminHandler) ListPermissions(c *gin.Context) {
	permissions, err := h.roleUC.ListPermissions(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "permissions retrieved", permissions)
}

// ---- Warehouse Management Handlers --------------------------------------

func (h *AdminHandler) ListAdminWarehouses(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	var tenantID uuid.UUID
	if principal.IsSuperAdmin() {
		if tidStr := c.Query("tenant_id"); tidStr != "" {
			tenantID, _ = uuid.Parse(tidStr)
		}
	} else {
		tenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	warehouses, err := h.warehouseUC.ListWarehouses(c.Request.Context(), tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouses retrieved", warehouses)
}

func (h *AdminHandler) CreateWarehouse(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	principal := middleware.GetPrincipal(c)

	var req usecase.CreateWarehouseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if principal.IsSuperAdmin() {
		if req.TenantID == uuid.Nil {
			response.Error(c, apperr.ErrBadRequest("tenant_id is required when creating a warehouse as superadmin"))
			return
		}
	} else {
		req.TenantID = uuid.UUID(shared.MustTenantID(ctx))
	}

	warehouse, err := h.warehouseUC.CreateWarehouse(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouse created", warehouse)
}

func (h *AdminHandler) UpdateWarehouse(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid warehouse ID"))
		return
	}
	var req usecase.UpdateWarehouseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	warehouse, err := h.warehouseUC.UpdateWarehouse(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "warehouse updated", warehouse)
}
