// Package http contains IAM HTTP handlers and route registration.
// Handlers ONLY handle HTTP concerns — they delegate all business logic to usecases.
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/iam/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// Handler holds all IAM HTTP handlers.
type Handler struct {
	loginUC   *usecase.LoginUseCase
	refreshUC *usecase.RefreshTokenUseCase
	logoutUC  *usecase.LogoutUseCase
}

// NewHandler creates a new IAM HTTP handler.
func NewHandler(
	loginUC *usecase.LoginUseCase,
	refreshUC *usecase.RefreshTokenUseCase,
	logoutUC *usecase.LogoutUseCase,
) *Handler {
	return &Handler{loginUC: loginUC, refreshUC: refreshUC, logoutUC: logoutUC}
}

// LoginRequest is the POST /iam/login request body.
type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	TenantID string `json:"tenant_id" validate:"required,uuid"`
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

	tenantUUID, err := uuid.Parse(req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.WithTenantID(c.Request.Context(), shared.TenantID(tenantUUID))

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
	TenantID     string `json:"tenant_id" validate:"required,uuid"`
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

	tenantUUID, err := uuid.Parse(req.TenantID)
	if err != nil {
		response.Error(c, err)
		return
	}

	tokenPair, err := h.refreshUC.Execute(c.Request.Context(), tenantUUID, req.RefreshToken)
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
		// Logout requires a valid access token to prevent anonymous calls.
		// Note: passing authMw here ensures only authenticated requests can hit logout
		iam.POST("/logout", authMw, h.Logout)
	}
}
