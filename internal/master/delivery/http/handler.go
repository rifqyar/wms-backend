package http

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/master/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	getWarehousesUC usecase.GetWarehousesUseCase
	referenceUC     usecase.ReferenceUseCase
}

func NewHandler(getWarehousesUC usecase.GetWarehousesUseCase, referenceUC usecase.ReferenceUseCase) *Handler {
	return &Handler{
		getWarehousesUC: getWarehousesUC,
		referenceUC:     referenceUC,
	}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	masterRoutes := rg.Group("/master")
	masterRoutes.Use(authMw, middleware.TenantScope())
	{
		masterRoutes.GET("/warehouses", h.GetWarehouses)
		masterRoutes.GET("/products", h.GetProducts)
		masterRoutes.GET("/suppliers", h.GetSuppliers)
		masterRoutes.GET("/customers", h.GetCustomers)
	}
}

// ---- Response DTOs --------------------------------------------------------

type WarehouseResponse struct {
	ID            uuid.UUID `json:"id"`
	TenantID      uuid.UUID `json:"tenant_id"`
	WarehouseCode string    `json:"warehouse_code"`
	WarehouseName string    `json:"warehouse_name"`
	Timezone      string    `json:"timezone"`
	WarehouseType int16     `json:"warehouse_type"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

type ProductOptionResponse struct {
	ID      uuid.UUID `json:"id"`
	SKUCode string    `json:"sku_code"`
	SKUName string    `json:"sku_name"`
	UOM     string    `json:"uom"`
}

type SupplierOptionResponse struct {
	ID           uuid.UUID `json:"id"`
	SupplierCode string    `json:"supplier_code"`
	SupplierName string    `json:"supplier_name"`
}

type CustomerOptionResponse struct {
	ID           uuid.UUID `json:"id"`
	CustomerCode string    `json:"customer_code"`
	CustomerName string    `json:"customer_name"`
}

// GetWarehouses godoc
// @Summary Get warehouses
// @Description Get all active warehouses for the logged-in user's tenant
// @Tags Master
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope
// @Failure 401 {object} response.Envelope
// @Failure 500 {object} response.Envelope
// @Router /api/v1/master/warehouses [get]
func (h *Handler) GetWarehouses(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	warehouses, err := h.getWarehousesUC.Execute(ctx, tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]WarehouseResponse, 0, len(warehouses))
	for _, w := range warehouses {
		dtos = append(dtos, WarehouseResponse{
			ID:            w.ID,
			TenantID:      w.TenantID,
			WarehouseCode: w.WarehouseCode,
			WarehouseName: w.WarehouseName,
			Timezone:      w.Timezone,
			WarehouseType: w.WarehouseType,
			IsActive:      w.IsActive,
			CreatedAt:     w.CreatedAt,
		})
	}

	response.OK(c, "Warehouses retrieved successfully", dtos)
}

func (h *Handler) GetProducts(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	search := strings.TrimSpace(c.Query("search"))
	limit := 0
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}

	products, err := h.referenceUC.ListProducts(ctx, tenantID, search, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]ProductOptionResponse, 0, len(products))
	for _, p := range products {
		dtos = append(dtos, ProductOptionResponse{
			ID:      p.ID,
			SKUCode: p.SKUCode,
			SKUName: p.SKUName,
			UOM:     p.UOM,
		})
	}
	response.OK(c, "Products retrieved successfully", dtos)
}

func (h *Handler) GetSuppliers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	search := strings.TrimSpace(c.Query("search"))
	limit := 0
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}

	suppliers, err := h.referenceUC.ListSuppliers(ctx, tenantID, search, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]SupplierOptionResponse, 0, len(suppliers))
	for _, s := range suppliers {
		dtos = append(dtos, SupplierOptionResponse{
			ID:           s.ID,
			SupplierCode: s.SupplierCode,
			SupplierName: s.SupplierName,
		})
	}
	response.OK(c, "Suppliers retrieved successfully", dtos)
}

func (h *Handler) GetCustomers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	customers, err := h.referenceUC.ListCustomers(ctx, tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}

	dtos := make([]CustomerOptionResponse, 0, len(customers))
	for _, cst := range customers {
		dtos = append(dtos, CustomerOptionResponse{
			ID:           cst.ID,
			CustomerCode: cst.CustomerCode,
			CustomerName: cst.CustomerName,
		})
	}
	response.OK(c, "Customers retrieved successfully", dtos)
}
