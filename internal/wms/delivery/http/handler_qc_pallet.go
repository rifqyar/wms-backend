package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// CreateQCRule handles POST /api/v1/wms/qc/rules
func (h *Handler) CreateQCRule(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.CreateQCRuleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	out, err := h.createQCRuleUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "QC rule created", out)
}

// GenerateQCSample handles POST /api/v1/wms/qc/samples/generate
func (h *Handler) GenerateQCSample(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.GenerateQCSampleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	out, err := h.generateQCSampleUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "QC sample generated", out)
}

// RecordQCSampleResult handles POST /api/v1/wms/qc/samples/:id/result
func (h *Handler) RecordQCSampleResult(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	sampleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req usecase.RecordQCSampleResultInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.SampleID = sampleID
	req.UserID = userID

	if err := h.recordQCSampleResultUC.Execute(ctx, req); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "QC sample result recorded", nil)
}

// CreateHandlingUnit handles POST /api/v1/wms/pallets
func (h *Handler) CreateHandlingUnit(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.CreateHandlingUnitInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	out, err := h.createHandlingUnitUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Handling unit created", out)
}

// ConsolidatePallets handles POST /api/v1/wms/pallets/consolidate
func (h *Handler) ConsolidatePallets(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var req usecase.ConsolidatePalletsInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID

	out, err := h.consolidatePalletsUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Pallets consolidated", out)
}

// SplitPallet handles POST /api/v1/wms/pallets/:id/split
func (h *Handler) SplitPallet(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	huID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req usecase.SplitPalletInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.TenantID = tenantID
	req.WarehouseID = warehouseID
	req.SourceHUID = huID

	out, err := h.splitPalletUC.Execute(ctx, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Pallet split", out)
}
