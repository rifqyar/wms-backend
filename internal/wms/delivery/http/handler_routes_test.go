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

func TestRegisterRoutesIncludesReplenishmentEngineEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	RegisterRoutes(engine.Group("/api/v1"), &Handler{}, func(c *gin.Context) {})

	expected := map[string]bool{
		"POST /api/v1/wms/replenishment/evaluate": false,
		"POST /api/v1/wms/replenishment/generate": false,
		"GET /api/v1/wms/replenishment/tasks":     false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for endpoint, registered := range expected {
		if !registered {
			t.Errorf("replenishment endpoint is not registered: %s", endpoint)
		}
	}
}

func TestRegisterRoutesIncludesLPNLifecycleEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	RegisterRoutes(engine.Group("/api/v1"), &Handler{}, func(c *gin.Context) {})

	expected := map[string]bool{
		"GET /api/v1/inventory/lpns":                   false,
		"GET /api/v1/inventory/lpns/lookup":            false,
		"GET /api/v1/inventory/lpns/:id":               false,
		"GET /api/v1/inventory/lpns/:id/tree":          false,
		"POST /api/v1/inventory/lpns":                  false,
		"POST /api/v1/inventory/lpns/:id/split":        false,
		"POST /api/v1/inventory/lpns/:id/merge":        false,
		"POST /api/v1/inventory/lpns/:id/relabel":      false,
		"POST /api/v1/inventory/lpns/:id/reprint":      false,
		"POST /api/v1/inventory/lpns/:id/status":       false,
		"POST /api/v1/inventory/lpns/:id/add-child":    false,
		"POST /api/v1/inventory/lpns/:id/remove-child": false,
	}

	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for endpoint, registered := range expected {
		if !registered {
			t.Errorf("LPN endpoint is not registered: %s", endpoint)
		}
	}
}
