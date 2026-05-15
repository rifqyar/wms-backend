// Package shared provides context helpers for tenant and warehouse propagation
// across the entire WMS/OMS request lifecycle.
package shared

import (
	"context"

	"github.com/gin-gonic/gin"
)

type ctxKey string

const (
	ctxTenantID    ctxKey = "ctx_tenant_id"
	ctxWarehouseID ctxKey = "ctx_warehouse_id"
	ctxUserID      ctxKey = "ctx_user_id"
	ctxRequestID   ctxKey = "ctx_request_id"
)

// ---- Injection (from Gin → stdlib context) -----------------------------

// ContextFromGin creates a Go standard-library context enriched with
// tenant, warehouse, user, and request identifiers from the Gin context.
// Use this to pass context down into usecases and repositories.
func ContextFromGin(c *gin.Context) context.Context {
	ctx := c.Request.Context()

	if v := c.GetString("tenant_id"); v != "" {
		ctx = WithTenantID(ctx, ParseTenantID(v))
	}
	if v := c.GetString("warehouse_id"); v != "" {
		ctx = WithWarehouseID(ctx, ParseWarehouseID(v))
	}
	if v := c.GetString("user_id"); v != "" {
		ctx = WithUserID(ctx, ParseUserID(v))
	}
	if v := c.GetString("request_id"); v != "" {
		ctx = WithRequestID(ctx, v)
	}

	return ctx
}

// ---- Tenant context ----------------------------------------------------

// WithTenantID stores a TenantID in the context.
func WithTenantID(ctx context.Context, id TenantID) context.Context {
	return context.WithValue(ctx, ctxTenantID, id)
}

// TenantIDFrom retrieves the TenantID from the context. Returns zero value if absent.
func TenantIDFrom(ctx context.Context) TenantID {
	v, _ := ctx.Value(ctxTenantID).(TenantID)
	return v
}

// MustTenantID retrieves the TenantID from ctx, panicking if absent.
// Use only in code paths guaranteed to be behind the TenantScope middleware.
func MustTenantID(ctx context.Context) TenantID {
	v := TenantIDFrom(ctx)
	if v.IsZero() {
		panic("shared: TenantID missing from context — TenantScope middleware required")
	}
	return v
}

// ---- Warehouse context -------------------------------------------------

// WithWarehouseID stores a WarehouseID in the context.
func WithWarehouseID(ctx context.Context, id WarehouseID) context.Context {
	return context.WithValue(ctx, ctxWarehouseID, id)
}

// WarehouseIDFrom retrieves the WarehouseID from the context.
func WarehouseIDFrom(ctx context.Context) WarehouseID {
	v, _ := ctx.Value(ctxWarehouseID).(WarehouseID)
	return v
}

// ---- User context ------------------------------------------------------

// WithUserID stores a UserID in the context.
func WithUserID(ctx context.Context, id UserID) context.Context {
	return context.WithValue(ctx, ctxUserID, id)
}

// UserIDFrom retrieves the UserID from the context.
func UserIDFrom(ctx context.Context) UserID {
	v, _ := ctx.Value(ctxUserID).(UserID)
	return v
}

// ---- Request ID context ------------------------------------------------

// WithRequestID stores a correlation/request ID in the context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxRequestID, id)
}

// RequestIDFrom retrieves the request ID from the context.
func RequestIDFrom(ctx context.Context) string {
	v, _ := ctx.Value(ctxRequestID).(string)
	return v
}
