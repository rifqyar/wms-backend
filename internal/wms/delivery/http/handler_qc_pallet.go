package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/pagination"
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

func lpnScope(c *gin.Context) usecase.LPNCommandScope {
	ctx := shared.ContextFromGin(c)
	return usecase.LPNCommandScope{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		UserID:      uuid.UUID(shared.UserIDFrom(ctx)),
	}
}

// ListLPNs handles GET /api/v1/inventory/lpns.
func (h *Handler) ListLPNs(c *gin.Context) {
	scope := lpnScope(c)
	page, limit := 1, 50
	if parsed, err := strconv.Atoi(c.Query("page")); err == nil && parsed > 0 {
		page = parsed
	}
	if parsed, err := strconv.Atoi(c.Query("limit")); err == nil && parsed > 0 && parsed <= 200 {
		limit = parsed
	}
	var status *domain.HUStatus
	if raw := c.Query("status"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < int(domain.HUStatusCreated) || parsed > int(domain.HUStatusClosed) {
			response.ValidationError(c, map[string]string{"status": "must be a valid LPN lifecycle status"})
			return
		}
		value := domain.HUStatus(parsed)
		status = &value
	}
	rows, total, err := h.lpnService.List(shared.ContextFromGin(c), usecase.LPNListInput{
		LPNCommandScope: scope, Search: c.Query("search"), Status: status, Limit: limit, Offset: (page - 1) * limit,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "LPNs retrieved", rows, pagination.NewMeta(pagination.Request{Page: page, Limit: limit}, total))
}

// CreateLPN handles POST /api/v1/inventory/lpns.
func (h *Handler) CreateLPN(c *gin.Context) {
	var req usecase.CreateHandlingUnitInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	hu, err := h.lpnService.Create(shared.ContextFromGin(c), lpnScope(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "LPN created", hu)
}

func (h *Handler) GetLPN(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	out, err := h.lpnService.Get(shared.ContextFromGin(c), lpnScope(c), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN retrieved", out)
}

func (h *Handler) LookupLPN(c *gin.Context) {
	out, err := h.lpnService.Lookup(shared.ContextFromGin(c), lpnScope(c), c.Query("code"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN retrieved", out)
}

func (h *Handler) SplitLPN(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	var req usecase.SplitLPNInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.LPNCommandScope, req.SourceID = lpnScope(c), id
	out, err := h.lpnService.Split(shared.ContextFromGin(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "LPN split", out)
}

func (h *Handler) MergeLPN(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	var req usecase.MergeLPNInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.LPNCommandScope, req.TargetID = lpnScope(c), id
	out, err := h.lpnService.Merge(shared.ContextFromGin(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN merge completed", out)
}

func (h *Handler) RelabelLPN(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	var req usecase.RelabelLPNInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.LPNCommandScope, req.ID = lpnScope(c), id
	out, err := h.lpnService.Relabel(shared.ContextFromGin(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN relabeled", out)
}

func (h *Handler) ReprintLPN(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	if err := h.lpnService.Reprint(shared.ContextFromGin(c), lpnScope(c), id); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN label reprint recorded", nil)
}

func (h *Handler) TransitionLPN(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	var req usecase.TransitionLPNInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.LPNCommandScope, req.ID = lpnScope(c), id
	out, err := h.lpnService.Transition(shared.ContextFromGin(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN status updated", out)
}

func (h *Handler) GetLPNTree(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	out, err := h.lpnService.Tree(shared.ContextFromGin(c), lpnScope(c), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN containment tree retrieved", out)
}

func (h *Handler) AddLPNChild(c *gin.Context) {
	h.reparentLPN(c, true)
}

func (h *Handler) RemoveLPNChild(c *gin.Context) {
	h.reparentLPN(c, false)
}

func (h *Handler) reparentLPN(c *gin.Context, add bool) {
	parentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	var req usecase.ReparentLPNInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.LPNCommandScope, req.ParentID = lpnScope(c), parentID
	if req.ChildID == uuid.Nil {
		response.ValidationError(c, map[string]string{"child_id": "is required"})
		return
	}
	if add {
		err = h.lpnService.AddChild(shared.ContextFromGin(c), req)
	} else {
		err = h.lpnService.RemoveChild(shared.ContextFromGin(c), req)
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "LPN containment updated", nil)
}
