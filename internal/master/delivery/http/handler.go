package http

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/master/domain"
	"github.com/rifqyar/wms-backend/internal/master/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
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
		masterRoutes.POST("/products", middleware.RequireAnyPermission(
			rbac.Of(rbac.ModuleInventory, rbac.ActionCreate),
			rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate),
		), h.CreateProduct)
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

type CreateProductRequest struct {
	CategoryID        *uuid.UUID     `json:"category_id,omitempty"`
	CategoryCode      string         `json:"category_code,omitempty" validate:"omitempty,max=50"`
	CategoryName      string         `json:"category_name,omitempty" validate:"omitempty,max=100"`
	SKUCode           string         `json:"sku_code" validate:"required,min=2,max=50"`
	SKUName           string         `json:"sku_name" validate:"required,min=2,max=200"`
	UOM               string         `json:"uom" validate:"required,min=1,max=20"`
	TrackingType      int16          `json:"tracking_type"`
	InventoryStrategy int16          `json:"inventory_strategy"`
	ProductAttributes map[string]any `json:"product_attributes,omitempty"`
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

func (h *Handler) CreateProduct(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string]string{"body": "invalid request body"})
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	if req.TrackingType < 0 || req.TrackingType > 2 {
		response.ValidationError(c, map[string]string{"tracking_type": "must be 0 (none), 1 (batch), or 2 (serial)"})
		return
	}
	if req.InventoryStrategy == 0 {
		req.InventoryStrategy = 1
	}
	if req.InventoryStrategy < 1 || req.InventoryStrategy > 3 {
		response.ValidationError(c, map[string]string{"inventory_strategy": "must be 1 (FEFO), 2 (FIFO), or 3 (LIFO)"})
		return
	}

	product, err := h.referenceUC.CreateProduct(ctx, usecase.CreateProductInput{
		TenantID:          tenantID,
		CategoryID:        req.CategoryID,
		CategoryCode:      req.CategoryCode,
		CategoryName:      req.CategoryName,
		SKUCode:           req.SKUCode,
		SKUName:           req.SKUName,
		UOM:               req.UOM,
		TrackingType:      domain.TrackingType(req.TrackingType),
		InventoryStrategy: domain.InventoryStrategy(req.InventoryStrategy),
		ProductAttributes: req.ProductAttributes,
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "sku_code already exists") {
			response.ValidationError(c, map[string]string{"sku_code": "SKU code already exists"})
			return
		}
		response.Error(c, err)
		return
	}

	response.Created(c, "Product created successfully", ProductOptionResponse{
		ID:      product.ID,
		SKUCode: product.SKUCode,
		SKUName: product.SKUName,
		UOM:     product.UOM,
	})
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
