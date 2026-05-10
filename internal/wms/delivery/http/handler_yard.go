package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// AssignTrailer handles POST /api/v1/wms/yard/trailers/assign
func (h *Handler) AssignTrailer(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.AssignTrailerInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	out, err := h.assignTrailerUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Trailer assigned to yard slot", out)
}

// MoveTrailerToDock handles POST /api/v1/wms/yard/trailers/:id/dock
func (h *Handler) MoveTrailerToDock(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	trailerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req struct {
		DockID uuid.UUID `json:"dock_id" validate:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	err = h.moveTrailerToDockUC.Execute(ctx, usecase.MoveTrailerToDockInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TrailerID:   trailerID,
		DockID:      req.DockID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Trailer moved to dock", nil)
}

// DepartTrailer handles POST /api/v1/wms/yard/trailers/:id/depart
func (h *Handler) DepartTrailer(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	trailerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	err = h.departTrailerUC.Execute(ctx, usecase.DepartTrailerInput{
		TenantID:  tenantID,
		TrailerID: trailerID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Trailer departed", nil)
}

// ListTrailers handles GET /api/v1/wms/yard/trailers
func (h *Handler) ListTrailers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.listTrailersUC.Execute(ctx, usecase.ListTrailersInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Active trailers retrieved", out)
}

// CreateTransport handles POST /api/v1/wms/transports
func (h *Handler) CreateTransport(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.CreateTransportInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	out, err := h.createTransportUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Transport created", out)
}

// UpdateTransportETA handles POST /api/v1/wms/transports/eta
func (h *Handler) UpdateTransportETA(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	var req usecase.UpdateTransportETAInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID

	if err := h.updateTransportETAUC.Execute(ctx, req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Transport ETA updated", nil)
}
