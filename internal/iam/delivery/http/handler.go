package http

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/iam/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all IAM HTTP handlers.
type Handler struct {
	loginUC        *usecase.LoginUseCase
	refreshUC      *usecase.RefreshTokenUseCase
	logoutUC       *usecase.LogoutUseCase
	sessionUC      usecase.SessionUseCase
	tenantUC       usecase.TenantUseCase
	warehouseUC    usecase.WarehouseUseCase
	listTenantUsers *usecase.ListTenantUsersUseCase
}

// NewHandler creates a new IAM HTTP handler.
func NewHandler(
	loginUC *usecase.LoginUseCase,
	refreshUC *usecase.RefreshTokenUseCase,
	logoutUC *usecase.LogoutUseCase,
	sessionUC usecase.SessionUseCase,
	tenantUC usecase.TenantUseCase,
	warehouseUC usecase.WarehouseUseCase,
	listTenantUsers *usecase.ListTenantUsersUseCase,
) *Handler {
	return &Handler{
		loginUC:         loginUC,
		refreshUC:       refreshUC,
		logoutUC:        logoutUC,
		sessionUC:       sessionUC,
		tenantUC:        tenantUC,
		warehouseUC:     warehouseUC,
		listTenantUsers: listTenantUsers,
	}
}

// LoginRequest is the POST /iam/login request body.
type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// Login handles POST /api/v1/iam/login
// @Summary      User login
// @Description  Authenticates a user and returns an access + refresh token pair.
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest  true  "Login credentials"
// @Success      200   {object}  response.Envelope
// @Router       /api/v1/iam/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := c.Request.Context()

	out, err := h.loginUC.Execute(ctx, usecase.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "login successful", gin.H{
		"access_token":  out.TokenPair.AccessToken,
		"refresh_token": out.TokenPair.RefreshToken,
		"expires_at":    out.TokenPair.ExpiresAt,
		"portal_context": gin.H{
			"portal_type": out.PortalContext.PortalType,
			"customer_id": out.PortalContext.CustomerID,
			"supplier_id": out.PortalContext.SupplierID,
		},
		"user": gin.H{
			"id":         out.User.ID,
			"email":      out.User.Email,
			"name":       out.User.FullName,
			"tenant_id":  out.User.TenantID,
		},
	})
}

// RefreshRequest is the POST /iam/refresh request body.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Refresh handles POST /api/v1/iam/refresh
// @Summary      Refresh Access Token
// @Description  Refreshes access token using a valid refresh token.
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Param        body  body      RefreshRequest  true  "Refresh credentials"
// @Success      200   {object}  response.Envelope
// @Router       /api/v1/iam/refresh [post]
func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	tokenPair, err := h.refreshUC.Execute(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "token refreshed", gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_at":    tokenPair.ExpiresAt,
	})
}

// LogoutRequest is the POST /iam/logout request body.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Logout handles POST /api/v1/iam/logout
// @Summary      User logout
// @Description  Revokes user session. Requires auth token.
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Param        body  body      LogoutRequest  true  "Logout credentials"
// @Success      204   "No Content"
// @Security     BearerAuth
// @Router       /api/v1/iam/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	if err := h.logoutUC.Execute(c.Request.Context(), req.RefreshToken); err != nil {
		response.Error(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// RegisterRoutes attaches IAM routes to the given router group.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	iam := rg.Group("/iam")
	{
		iam.POST("/login", h.Login)
		iam.POST("/refresh", h.Refresh)
		
		secured := iam.Group("")
		secured.Use(authMw)
		{
			secured.POST("/logout", h.Logout)
			secured.GET("/sessions", h.GetSessions)
			secured.DELETE("/sessions/:id", h.RevokeSession)
			secured.GET("/tenants", h.GetTenants)
			secured.GET("/warehouse", h.GetWarehouses)
			secured.GET("/users",
				middleware.TenantScope(),
				middleware.RequirePermission(rbac.Of(rbac.ModuleWMS, rbac.ActionRead)),
				h.ListTenantUsers,
			)
		}
	}
}

// ---- Response DTOs --------------------------------------------------------

type SessionResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type TenantResponse struct {
	ID         uuid.UUID `json:"id"`
	TenantCode string    `json:"tenant_code"`
	TenantName string    `json:"tenant_name"`
	IsActive   bool      `json:"is_active"`
}

type WarehouseResponse struct {
	ID            uuid.UUID `json:"id"`
	TenantID      uuid.UUID `json:"tenant_id"`
	WarehouseCode string    `json:"warehouse_code"`
	WarehouseName string    `json:"warehouse_name"`
	Timezone      string    `json:"timezone"`
	WarehouseType int16     `json:"warehouse_type"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

// GetSessions handles GET /api/v1/iam/sessions
// @Summary      Get active sessions
// @Description  Retrieve all active sessions for the authenticated user
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Success      200   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/iam/sessions [get]
func (h *Handler) GetSessions(c *gin.Context) {
	principal := middleware.GetPrincipal(c)
	userID, err := uuid.Parse(principal.UserID)
	if err != nil {
		response.Error(c, errors.New("unauthorized"))
		return
	}

	sessions, err := h.sessionUC.ListActiveSessions(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]SessionResponse, 0, len(sessions))
	for _, s := range sessions {
		dtos = append(dtos, SessionResponse{
			ID:        s.ID,
			UserID:    s.UserID,
			IPAddress: s.IPAddress,
			UserAgent: s.UserAgent,
			ExpiresAt: s.ExpiresAt,
			CreatedAt: s.CreatedAt,
		})
	}

	response.OK(c, "active sessions retrieved", dtos)
}

// RevokeSession handles DELETE /api/v1/iam/sessions/:id
// @Summary      Revoke session
// @Description  Revoke a specific session
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Session ID"
// @Success      204   "No Content"
// @Security     BearerAuth
// @Router       /api/v1/iam/sessions/{id} [delete]
func (h *Handler) RevokeSession(c *gin.Context) {
	principal := middleware.GetPrincipal(c)
	userID, err := uuid.Parse(principal.UserID)
	if err != nil {
		response.Error(c, errors.New("unauthorized"))
		return
	}

	sessionIDStr := c.Param("id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		response.Error(c, errors.New("invalid session ID"))
		return
	}

	if err := h.sessionUC.RevokeSession(c.Request.Context(), sessionID, userID); err != nil {
		response.Error(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// GetTenants handles GET /api/v1/iam/tenants
// @Summary      Get all tenants
// @Description  Retrieve all active tenants (superadmin only)
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Success      200   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/iam/tenants [get]
func (h *Handler) GetTenants(c *gin.Context) {
	principal := middleware.GetPrincipal(c)
	isSuperAdmin := false
	for _, role := range principal.Roles {
		if role == "SUPERADMIN" {
			isSuperAdmin = true
			break
		}
	}
	
	tenants, err := h.tenantUC.ListTenants(c.Request.Context(), isSuperAdmin)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]TenantResponse, 0, len(tenants))
	for _, t := range tenants {
		dtos = append(dtos, TenantResponse{
			ID:         t.ID,
			TenantCode: t.TenantCode,
			TenantName: t.TenantName,
			IsActive:   t.IsActive,
		})
	}

	response.OK(c, "tenants retrieved", dtos)
}

// GetWarehouses handles GET /api/v1/iam/warehouse
// @Summary      Get user warehouses
// @Description  Retrieve all active warehouses allowed for the authenticated user in the current tenant
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Success      200   {object}  response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/iam/warehouse [get]
func (h *Handler) GetWarehouses(c *gin.Context) {
	principal := middleware.GetPrincipal(c)
	tenantID, err := uuid.Parse(principal.TenantID)
	if err != nil {
		response.Error(c, errors.New("invalid tenant ID in token"))
		return
	}
	
	warehouses, err := h.warehouseUC.ListWarehouses(c.Request.Context(), tenantID, principal.WarehouseIDs)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]WarehouseResponse, 0, len(warehouses))
	for _, w := range warehouses {
		dtos = append(dtos, WarehouseResponse{
			ID:            w.ID,
			TenantID:      w.TenantID,
			WarehouseCode: w.WarehouseCode,
			WarehouseName: w.WarehouseName,
			Timezone:      w.Timezone,
			WarehouseType: w.WarehouseType,
			IsActive:      w.IsActive,
			CreatedAt:     w.CreatedAt,
		})
	}

	response.OK(c, "warehouses retrieved", dtos)
}

// ListTenantUsers handles GET /api/v1/iam/users
// @Summary      List tenant users (picker)
// @Description  Returns active users in the JWT tenant for WMS task assignment and worker profiles. Requires wms:read.
// @Tags         IAM
// @Accept       json
// @Produce      json
// @Param        q       query    string  false "Search username, email, or full name"
// @Param        limit   query    int     false "Max rows (default 50, max 100)"
// @Success      200     {object} response.Envelope
// @Security     BearerAuth
// @Router       /api/v1/iam/users [get]
func (h *Handler) ListTenantUsers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	search := strings.TrimSpace(c.Query("q"))
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}

	rows, err := h.listTenantUsers.Execute(ctx, tenantID, search, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "users retrieved", rows)
}
