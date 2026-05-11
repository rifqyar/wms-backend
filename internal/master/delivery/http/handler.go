package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/master/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	getWarehousesUC usecase.GetWarehousesUseCase
}

func NewHandler(getWarehousesUC usecase.GetWarehousesUseCase) *Handler {
	return &Handler{
		getWarehousesUC: getWarehousesUC,
	}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	masterRoutes := rg.Group("/master")
	masterRoutes.Use(authMw)
	{
		masterRoutes.GET("/warehouses", h.GetWarehouses)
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
	tenantID := uuid.UUID(shared.MustTenantID(c.Request.Context()))

	warehouses, err := h.getWarehousesUC.Execute(c.Request.Context(), tenantID)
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
