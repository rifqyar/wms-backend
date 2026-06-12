package middleware

import (
	"github.com/gin-gonic/gin"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// RequirePermission returns a middleware that enforces a specific permission.
// Must be chained after Auth middleware.
func RequirePermission(perm rbac.Permission) gin.HandlerFunc {
	checker := rbac.NewChecker()
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		if err := checker.Authorize(principal, perm); err != nil {
			response.Abort(c, apperr.ErrForbidden("insufficient permissions: "+string(perm)))
			return
		}
		c.Next()
	}
}

// RequireAnyPermission returns a middleware that permits access when the
// principal has at least one of the supplied permissions.
func RequireAnyPermission(perms ...rbac.Permission) gin.HandlerFunc {
	checker := rbac.NewChecker()
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		for _, perm := range perms {
			if err := checker.Authorize(principal, perm); err == nil {
				c.Next()
				return
			}
		}
		response.Abort(c, apperr.ErrForbidden("insufficient permissions"))
	}
}

// RequireRole returns a middleware that enforces a specific role.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		if !principal.HasRole(role) {
			response.Abort(c, apperr.ErrForbidden("role '"+role+"' required"))
			return
		}
		c.Next()
	}
}

// RequireWarehouseAccess returns a middleware that enforces warehouse-level access.
// It reads the warehouse_id from the URL param (default key: "warehouse_id").
func RequireWarehouseAccess(paramKey string) gin.HandlerFunc {
	checker := rbac.NewChecker()
	if paramKey == "" {
		paramKey = "warehouse_id"
	}
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		warehouseID := c.Param(paramKey)
		if warehouseID == "" {
			warehouseID = c.Query(paramKey)
		}
		if warehouseID == "" {
			c.Next()
			return
		}
		if err := checker.AuthorizeWarehouse(principal, warehouseID); err != nil {
			response.Abort(c, apperr.ErrForbidden("no access to warehouse: "+warehouseID))
			return
		}
		c.Next()
	}
}
