package http

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterRoutesDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	v1 := engine.Group("/api/v1")
	handler := &Handler{}
	authMw := func(c *gin.Context) {}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("register routes panicked: %v", r)
		}
	}()

	RegisterRoutes(v1, handler, authMw)
}
