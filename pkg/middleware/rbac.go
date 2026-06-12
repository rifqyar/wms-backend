package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

// RequireCustomerPortal enforces that the authenticated principal is bound to
// a customer account. Portal handlers must use the returned customer ID as the
// repository filter instead of accepting customer_id from client input.
func RequireCustomerPortal() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		if principal.PortalType != "CUSTOMER" || principal.CustomerID == "" {
			response.Abort(c, apperr.ErrForbidden("customer portal account required"))
			return
		}
		if _, err := uuid.Parse(principal.CustomerID); err != nil {
			response.Abort(c, apperr.ErrForbidden("invalid customer portal account"))
			return
		}
		c.Next()
	}
}

// RequireSupplierPortal enforces that the authenticated principal is bound to
// a supplier account. Portal handlers must use the returned supplier ID as the
// repository filter instead of accepting supplier_id from client input.
func RequireSupplierPortal() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := GetPrincipal(c)
		if principal.PortalType != "SUPPLIER" || principal.SupplierID == "" {
			response.Abort(c, apperr.ErrForbidden("supplier portal account required"))
			return
		}
		if _, err := uuid.Parse(principal.SupplierID); err != nil {
			response.Abort(c, apperr.ErrForbidden("invalid supplier portal account"))
			return
		}
		c.Next()
	}
}

func CustomerIDFromPrincipal(c *gin.Context) uuid.UUID {
	id, err := uuid.Parse(GetPrincipal(c).CustomerID)
	if err != nil {
		panic("middleware: CustomerIDFromPrincipal called without RequireCustomerPortal")
	}
	return id
}

func SupplierIDFromPrincipal(c *gin.Context) uuid.UUID {
	id, err := uuid.Parse(GetPrincipal(c).SupplierID)
	if err != nil {
		panic("middleware: SupplierIDFromPrincipal called without RequireSupplierPortal")
	}
	return id
}
