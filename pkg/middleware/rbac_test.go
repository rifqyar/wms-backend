package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rifqyar/wms-backend/pkg/rbac"
)

func TestRequirePermissionRejectsUnauthorizedCriticalAction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/critical",
		func(c *gin.Context) {
			c.Set(string(ContextKeyPrincipal), &rbac.Principal{
				Permissions: []string{string(rbac.PermissionOutboundView)},
			})
			c.Next()
		},
		RequirePermission(rbac.PermissionOutboundDispatch),
		func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/critical", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want forbidden", rec.Code)
	}
}

func TestRequirePermissionAllowsAuthorizedCriticalAction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/critical",
		func(c *gin.Context) {
			c.Set(string(ContextKeyPrincipal), &rbac.Principal{
				Permissions: []string{string(rbac.PermissionOutboundDispatch)},
			})
			c.Next()
		},
		RequirePermission(rbac.PermissionOutboundDispatch),
		func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		},
	)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/critical", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want no content", rec.Code)
	}
}
