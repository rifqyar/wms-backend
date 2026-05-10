package http

import (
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

	response.OK(c, "Warehouses retrieved successfully", warehouses)
}
