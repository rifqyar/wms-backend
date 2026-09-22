package http

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
)

func TestRegisterRoutesIncludesCycleCountEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterRoutes(engine.Group("/api/v1"), &Handler{}, func(c *gin.Context) {})
	expected := map[string]bool{
		"GET /api/v1/inventory/cycle-counts":              false,
		"GET /api/v1/inventory/cycle-counts/:id":          false,
		"POST /api/v1/inventory/cycle-counts":             false,
		"POST /api/v1/inventory/cycle-counts/:id/release": false,
		"POST /api/v1/inventory/cycle-counts/:id/count":   false,
		"POST /api/v1/inventory/cycle-counts/:id/approve": false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for endpoint, found := range expected {
		if !found {
			t.Errorf("cycle count endpoint is not registered: %s", endpoint)
		}
	}
}

func TestRegisterRoutesIncludesStockAdjustmentEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterRoutes(engine.Group("/api/v1"), &Handler{}, func(c *gin.Context) {})
	expected := map[string]bool{
		"GET /api/v1/inventory/adjustments":              false,
		"GET /api/v1/inventory/adjustments/:id":          false,
		"POST /api/v1/inventory/adjustments":             false,
		"POST /api/v1/inventory/adjustments/:id/submit":  false,
		"POST /api/v1/inventory/adjustments/:id/approve": false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for endpoint, found := range expected {
		if !found {
			t.Errorf("stock adjustment endpoint is not registered: %s", endpoint)
		}
	}
}

func TestRegisterRoutesIncludesInventoryHoldEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterRoutes(engine.Group("/api/v1"), &Handler{}, func(c *gin.Context) {})
	expected := map[string]bool{
		"GET /api/v1/inventory/holds":              false,
		"GET /api/v1/inventory/holds/:id":          false,
		"POST /api/v1/inventory/holds":             false,
		"POST /api/v1/inventory/holds/:id/release": false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for endpoint, found := range expected {
		if !found {
			t.Errorf("inventory hold endpoint is not registered: %s", endpoint)
		}
	}
}

func TestRegisterRoutesIncludesBinLocationEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterRoutes(engine.Group("/api/v1"), &Handler{}, func(c *gin.Context) {})
	expected := map[string]bool{
		"GET /api/v1/inventory/bin-locations":     false,
		"POST /api/v1/inventory/bin-locations":    false,
		"PUT /api/v1/inventory/bin-locations/:id": false,
	}
	for _, route := range engine.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for endpoint, found := range expected {
		if !found {
			t.Errorf("warehouse bin location endpoint is not registered: %s", endpoint)
		}
	}
}

func TestBlindCycleCountResponseHidesExpectedVarianceUntilPosted(t *testing.T) {
	now := time.Now()
	counted := 4.0
	count := &domain.CycleCount{
		BlindCount: true, CountStatus: domain.CycleCountStatusRecount,
		Details: []domain.CycleCountDetail{{ID: uuid.New(), ExpectedQty: 7, CountedQty: counted, VarianceQty: -3, CountedAt: &now}},
	}
	response := toCycleCountResponse(count)
	line := response.Details[0]
	if line.ExpectedQty != nil || line.VarianceQty != nil {
		t.Fatal("blind in-progress response exposed expected quantity or variance")
	}
	if line.CountedQty == nil || *line.CountedQty != counted {
		t.Fatal("blind count should display the operator submission")
	}

	count.CountStatus = domain.CycleCountStatusPosted
	posted := toCycleCountResponse(count).Details[0]
	if posted.ExpectedQty == nil || posted.VarianceQty == nil {
		t.Fatal("posted count should expose variance analysis")
	}
}
