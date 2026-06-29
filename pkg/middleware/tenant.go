package middleware

import (
	"github.com/gin-gonic/gin"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/response"
)

const (
	// GinKeyTenantID is the Gin context key for the resolved tenant ID.
	GinKeyTenantID = "tenant_id"
	// GinKeyWarehouseID is the Gin context key for the resolved warehouse scope.
	GinKeyWarehouseID = "warehouse_id"
)

// TenantScope extracts the tenant_id from the authenticated JWT principal
// and injects it into the Gin context for downstream handlers and repositories.
// Must be chained after Auth middleware.
func TenantScope() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := GetPrincipal(c)

		// Superadmin may not be bound to a tenant — allow through without tenant scope.
		if principal.IsSuperAdmin() {
			c.Set("user_id", principal.UserID)
			if principal.TenantID != "" {
				c.Set(GinKeyTenantID, principal.TenantID)
			}
			if warehouseID := c.GetHeader(HeaderWarehouseID); warehouseID != "" {
				c.Set(GinKeyWarehouseID, warehouseID)
			}
			c.Next()
			return
		}

		if principal.TenantID == "" {
			response.Abort(c, apperr.ErrTenantViolation())
			return
		}
		c.Set(GinKeyTenantID, principal.TenantID)
		c.Set("user_id", principal.UserID)

		if warehouseID := c.GetHeader(HeaderWarehouseID); warehouseID != "" {
			if !principal.HasWarehouseAccess(warehouseID) {
				response.Abort(c, apperr.ErrForbidden("no access to warehouse: "+warehouseID))
				return
			}
			c.Set(GinKeyWarehouseID, warehouseID)
		}

		c.Next()
	}
}

// WarehouseScope extracts the warehouse_id from the URL param or query string,
// validates the principal has access, and injects it into the Gin context.
// Param name can be overridden; defaults to "warehouse_id".
func WarehouseScope(paramKey string) gin.HandlerFunc {
	if paramKey == "" {
		paramKey = "warehouse_id"
	}
	return func(c *gin.Context) {
		wid := c.Param(paramKey)
		if wid == "" {
			wid = c.Query(paramKey)
		}
		if wid == "" {
			// Warehouse scope is optional on some endpoints — skip enforcement.
			c.Next()
			return
		}

		principal := GetPrincipal(c)
		if !principal.HasWarehouseAccess(wid) && !principal.IsSuperAdmin() {
			response.Abort(c, apperr.ErrForbidden("no access to warehouse: "+wid))
			return
		}
		c.Set(GinKeyWarehouseID, wid)
		c.Next()
	}
}

// GetTenantID retrieves the tenant_id from the Gin context.
func GetTenantID(c *gin.Context) string {
	v, _ := c.Get(GinKeyTenantID)
	s, _ := v.(string)
	return s
}

// GetWarehouseID retrieves the warehouse_id from the Gin context.
func GetWarehouseID(c *gin.Context) string {
	v, _ := c.Get(GinKeyWarehouseID)
	s, _ := v.(string)
	return s
}
