// Package middleware provides the full security middleware stack for the WMS API.
// This file contains the JWT authentication middleware.
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/jwtutil"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// contextKey type for gin context values.
type contextKey string

const (
	ContextKeyPrincipal contextKey = "principal"
	ContextKeyClaims    contextKey = "jwt_claims"
)

// Auth returns a Gin middleware that validates JWT access tokens.
// It extracts the Bearer token from the Authorization header,
// validates it, and injects the principal into the request context.
func Auth(jwtManager *jwtutil.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Abort(c, apperr.ErrUnauthorized("authorization header is required"))
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Abort(c, apperr.ErrUnauthorized("invalid authorization header format"))
			return
		}

		tokenString := parts[1]
		claims, err := jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			response.Abort(c, err)
			return
		}

		// Build the RBAC principal from JWT claims.
		principal := &rbac.Principal{
			UserID:       claims.UserID,
			TenantID:     claims.TenantID,
			WarehouseIDs: claims.WarehouseIDs,
			Roles:        claims.Roles,
			Permissions:  claims.Permissions,
			PortalType:   claims.PortalType,
			CustomerID:   claims.CustomerID,
			SupplierID:   claims.SupplierID,
		}

		c.Set(string(ContextKeyPrincipal), principal)
		c.Set(string(ContextKeyClaims), claims)
		c.Next()
	}
}

// GetPrincipal extracts the RBAC principal from the Gin context.
// Panics if called outside of an Auth-protected route (developer error).
func GetPrincipal(c *gin.Context) *rbac.Principal {
	p, exists := c.Get(string(ContextKeyPrincipal))
	if !exists {
		panic("middleware: GetPrincipal called on unprotected route")
	}
	return p.(*rbac.Principal)
}

// GetClaims extracts the JWT claims from the Gin context.
func GetClaims(c *gin.Context) *jwtutil.Claims {
	v, exists := c.Get(string(ContextKeyClaims))
	if !exists {
		return nil
	}
	return v.(*jwtutil.Claims)
}
