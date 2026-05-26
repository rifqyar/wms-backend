package http

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// ---- Picking Response DTOs ----------------------------------------------

type PickingDetailResponse struct {
	ID               uuid.UUID  `json:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	PickingID        uuid.UUID  `json:"picking_id"`
	OutboundDetailID uuid.UUID  `json:"outbound_detail_id"`
	ProductID        uuid.UUID  `json:"product_id"`
	SourceBinID      uuid.UUID  `json:"source_bin_id"`
	TargetBinID      *uuid.UUID `json:"target_bin_id,omitempty"`
	PickedQty        float64    `json:"picked_qty"`
	ConfirmedQty     float64    `json:"confirmed_qty"`
	ShortQty         float64    `json:"short_qty"`
	BatchNo          string     `json:"batch_no,omitempty"`
	SerialNo         string     `json:"serial_no,omitempty"`
	LineStatus       int16      `json:"line_status"`
	DenialReason     *string    `json:"denial_reason,omitempty"`
}

type PickingResponse struct {
	ID               uuid.UUID               `json:"id"`
	TenantID         uuid.UUID               `json:"tenant_id"`
	WarehouseID      uuid.UUID               `json:"warehouse_id"`
	PickingNo        string                  `json:"picking_no"`
	OutboundHeaderID uuid.UUID               `json:"outbound_header_id"`
	WaveID           *uuid.UUID              `json:"wave_id,omitempty"`
	PickingStatus    int16                   `json:"picking_status"`
	PickedBy         *uuid.UUID              `json:"picked_by,omitempty"`
	PickedAt         *string                 `json:"picked_at,omitempty"`
	AssignedTo       *uuid.UUID              `json:"assigned_to,omitempty"`
	StartedAt        *string                 `json:"started_at,omitempty"`
	CompletedAt      *string                 `json:"completed_at,omitempty"`
	TotalLines       int                     `json:"total_lines"`
	TotalQty         float64                 `json:"total_qty"`
	PickedQty        float64                 `json:"picked_qty"`
	ShortQty         float64                 `json:"short_qty"`
	Details          []PickingDetailResponse `json:"details,omitempty"`
	Metadata         map[string]any          `json:"metadata,omitempty"`
	CreatedAt        string                  `json:"created_at"`
}

func toPickingResponse(p *domain.Picking) PickingResponse {
	resp := PickingResponse{
		ID:               p.ID,
		TenantID:         p.TenantID,
		WarehouseID:      p.WarehouseID,
		PickingNo:        p.PickingNo,
		OutboundHeaderID: p.OutboundHeaderID,
		WaveID:           p.WaveID,
		PickingStatus:    int16(p.PickingStatus),
		PickedBy:         p.PickedBy,
		AssignedTo:       p.AssignedTo,
		TotalLines:       p.TotalLines,
		TotalQty:         p.TotalQty,
		PickedQty:        p.PickedQty,
		ShortQty:         p.ShortQty,
		CreatedAt:        p.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if p.PickedAt != nil {
		s := p.PickedAt.Format("2006-01-02T15:04:05Z")
		resp.PickedAt = &s
	}
	if p.StartedAt != nil {
		s := p.StartedAt.Format("2006-01-02T15:04:05Z")
		resp.StartedAt = &s
	}
	if p.CompletedAt != nil {
		s := p.CompletedAt.Format("2006-01-02T15:04:05Z")
		resp.CompletedAt = &s
	}
	if len(p.ExtensionData) > 0 {
		var metadata map[string]any
		if err := json.Unmarshal(p.ExtensionData, &metadata); err == nil {
			resp.Metadata = metadata
		}
	}
	if len(p.Details) > 0 {
		resp.Details = make([]PickingDetailResponse, len(p.Details))
		for i, d := range p.Details {
			resp.Details[i] = PickingDetailResponse{
				ID:               d.ID,
				TenantID:         d.TenantID,
				PickingID:        d.PickingID,
				OutboundDetailID: d.OutboundDetailID,
				ProductID:        d.ProductID,
				SourceBinID:      d.SourceBinID,
				TargetBinID:      d.TargetBinID,
				PickedQty:        d.PickedQty,
				ConfirmedQty:     d.ConfirmedQty,
				ShortQty:         d.ShortQty,
				BatchNo:          d.BatchNo,
				SerialNo:         d.SerialNo,
				LineStatus:       int16(d.LineStatus),
				DenialReason:     d.DenialReason,
			}
		}
	}
	return resp
}

// ---- Generate Picking -----------------------------------------------------

type GeneratePickingRequest struct {
	WaveID          string `json:"wave_id" validate:"required,uuid"`
	PickingStrategy int16  `json:"picking_strategy,omitempty"`
	ClusterSize     int    `json:"cluster_size,omitempty"`
	CartID          string `json:"cart_id,omitempty"`
}

func (h *Handler) GeneratePicking(c *gin.Context) {
	var req GeneratePickingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	waveID, _ := uuid.Parse(req.WaveID)

	out, err := h.generatePickingUC.Execute(ctx, usecase.GeneratePickingInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		WaveID:          waveID,
		UserID:          userID,
		PickingStrategy: req.PickingStrategy,
		ClusterSize:     req.ClusterSize,
		CartID:          req.CartID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "picking tasks generated", out)
}

// ---- Start Picking -------------------------------------------------------

func (h *Handler) StartPicking(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.startPickingUC.Execute(ctx, usecase.StartPickingInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		PickingID:   pickingID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "picking started", out)
}

// ---- Confirm Pick Line ---------------------------------------------------

type ConfirmPickLineRequest struct {
	ConfirmedQty float64 `json:"confirmed_qty" validate:"required,positive_qty"`
	BatchNo      string  `json:"batch_no,omitempty"`
	SerialNo     string  `json:"serial_no,omitempty"`
}

func (h *Handler) ConfirmPickLine(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	detailID, err := uuid.Parse(c.Param("detailId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ConfirmPickLineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.confirmPickLineUC.Execute(ctx, usecase.ConfirmPickLineInput{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		PickingID:    pickingID,
		DetailID:     detailID,
		ConfirmedQty: req.ConfirmedQty,
		BatchNo:      req.BatchNo,
		SerialNo:     req.SerialNo,
		UserID:       userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "pick line confirmed", out)
}

// ---- Short Pick ----------------------------------------------------------

type ShortPickRequest struct {
	ShortQty     float64 `json:"short_qty"      validate:"required,positive_qty"`
	DenialReason string  `json:"denial_reason"   validate:"required"`
	DetailID     string  `json:"detail_id,omitempty" validate:"omitempty,uuid"`
}

func (h *Handler) ShortPick(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	detailID, err := uuid.Parse(c.Param("detailId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ShortPickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.shortPickUC.Execute(ctx, usecase.ShortPickInput{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		PickingID:    pickingID,
		DetailID:     detailID,
		ShortQty:     req.ShortQty,
		DenialReason: req.DenialReason,
		UserID:       userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "short pick recorded", out)
}

func (h *Handler) ShortPickTask(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req ShortPickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	picking, err := h.getPickingByIDUC.Execute(ctx, usecase.GetPickingByIDInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ID:          pickingID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	var detailID uuid.UUID
	if req.DetailID != "" {
		detailID, _ = uuid.Parse(req.DetailID)
	} else {
		for _, detail := range picking.Picking.Details {
			if detail.LineStatus == domain.PickingLinePending {
				detailID = detail.ID
				break
			}
		}
		if detailID == uuid.Nil {
			response.Error(c, apperr.ErrBadRequest("detail_id is required when no pending pick line exists"))
			return
		}
	}
	out, err := h.shortPickUC.Execute(ctx, usecase.ShortPickInput{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		PickingID:    pickingID,
		DetailID:     detailID,
		ShortQty:     req.ShortQty,
		DenialReason: req.DenialReason,
		UserID:       userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "short pick recorded", out)
}

func (h *Handler) GetShortPickAlternatives(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var detailID *uuid.UUID
	if raw := c.Query("detail_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.Error(c, err)
			return
		}
		detailID = &parsed
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.shortPickAlternativesUC.Execute(ctx, usecase.GetShortPickAlternativesInput{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		PickingID:   pickingID,
		DetailID:    detailID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "short-pick alternatives retrieved", out)
}

type GenerateShortPickReplenishmentRequest struct {
	DetailID string `json:"detail_id,omitempty" validate:"omitempty,uuid"`
}

func (h *Handler) GenerateShortPickReplenishment(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req GenerateShortPickReplenishmentRequest
	_ = c.ShouldBindJSON(&req)
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	var detailID *uuid.UUID
	if req.DetailID != "" {
		parsed, _ := uuid.Parse(req.DetailID)
		detailID = &parsed
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.generateShortPickReplenishmentUC.Execute(ctx, usecase.GenerateShortPickReplenishmentInput{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		PickingID:   pickingID,
		DetailID:    detailID,
		UserID:      uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "short-pick replenishment workflow generated", out)
}

// ---- Cancel Pick Line ---------------------------------------------------

type CancelPickLineRequest struct {
	DenialReason string `json:"denial_reason" validate:"required,min=3"`
}

func (h *Handler) CancelPickLine(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	detailID, err := uuid.Parse(c.Param("detailId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req CancelPickLineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.cancelPickLineUC.Execute(ctx, usecase.CancelPickLineInput{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		PickingID:    pickingID,
		DetailID:     detailID,
		DenialReason: req.DenialReason,
		UserID:       userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "pick line cancelled", out)
}

// ---- Complete Picking ----------------------------------------------------

func (h *Handler) CompletePicking(c *gin.Context) {
	pickingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.completePickingUC.Execute(ctx, usecase.CompletePickingInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		PickingID:   pickingID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "picking completed", out)
}

// ---- List Pickings -------------------------------------------------------

func (h *Handler) ListPickings(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.PickingStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.PickingStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listPickingsUC.Execute(ctx, usecase.ListPickingsInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		Limit:       page.Limit,
		Offset:      page.Offset(),
		Status:      statusPtr,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	pickings := make([]PickingResponse, len(out.Pickings))
	for i, p := range out.Pickings {
		pickings[i] = toPickingResponse(p)
	}
	response.Paginated(c, "pickings retrieved", pickings, pagination.NewMeta(page, out.Total))
}

// ---- Get Picking By ID ---------------------------------------------------

func (h *Handler) GetPickingByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getPickingByIDUC.Execute(ctx, usecase.GetPickingByIDInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ID:          id,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "picking retrieved", toPickingResponse(out.Picking))
}

// ---- Generate Replenishment -----------------------------------------------

type EvaluateReplenishmentRequest struct {
	TriggerType string                       `json:"trigger_type"`
	Demands     []ReplenishmentDemandRequest `json:"demands,omitempty"`
}

type ReplenishmentDemandRequest struct {
	ProductID   string  `json:"product_id" validate:"required,uuid"`
	TargetBinID string  `json:"target_bin_id" validate:"required,uuid"`
	Qty         float64 `json:"qty" validate:"required,positive_qty"`
	WaveID      string  `json:"wave_id,omitempty"`
}

func (h *Handler) EvaluateReplenishment(c *gin.Context) {
	var req EvaluateReplenishmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	demands, err := parseReplenishmentDemands(req.Demands)
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.evaluateReplenishmentUC.Execute(ctx, usecase.EvaluateReplenishmentInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		TriggerType: req.TriggerType, Demands: demands,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "replenishment evaluated", out)
}

func (h *Handler) GenerateEngineReplenishment(c *gin.Context) {
	var req EvaluateReplenishmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	demands, err := parseReplenishmentDemands(req.Demands)
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.generateEngineReplenishmentUC.Execute(ctx, usecase.GenerateEngineReplenishmentInput{
		EvaluateReplenishmentInput: usecase.EvaluateReplenishmentInput{
			TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
			TriggerType: req.TriggerType, Demands: demands,
		},
		UserID: uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "replenishment tasks generated", out)
}

func parseReplenishmentDemands(input []ReplenishmentDemandRequest) ([]usecase.ReplenishmentDemand, error) {
	demands := make([]usecase.ReplenishmentDemand, 0, len(input))
	for _, item := range input {
		if errs := validator.ValidateStruct(item); errs != nil {
			return nil, fmt.Errorf("invalid replenishment demand: %v", errs)
		}
		productID, err := uuid.Parse(item.ProductID)
		if err != nil {
			return nil, err
		}
		targetBinID, err := uuid.Parse(item.TargetBinID)
		if err != nil {
			return nil, err
		}
		var waveID *uuid.UUID
		if item.WaveID != "" {
			parsed, err := uuid.Parse(item.WaveID)
			if err != nil {
				return nil, err
			}
			waveID = &parsed
		}
		demands = append(demands, usecase.ReplenishmentDemand{
			ProductID: productID, TargetBinID: targetBinID, Qty: item.Qty, WaveID: waveID,
		})
	}
	return demands, nil
}

type GenerateReplenishmentRequest struct {
	ProductID   string  `json:"product_id"    validate:"required,uuid"`
	SourceBinID string  `json:"source_bin_id" validate:"required,uuid"`
	TargetBinID string  `json:"target_bin_id" validate:"required,uuid"`
	Qty         float64 `json:"qty"           validate:"required,positive_qty"`
	Priority    int16   `json:"priority,omitempty"`
}

func (h *Handler) GenerateReplenishment(c *gin.Context) {
	var req GenerateReplenishmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	productID, _ := uuid.Parse(req.ProductID)
	sourceBinID, _ := uuid.Parse(req.SourceBinID)
	targetBinID, _ := uuid.Parse(req.TargetBinID)

	priority := req.Priority
	if priority == 0 {
		priority = 3
	}

	out, err := h.generateReplenishmentUC.Execute(ctx, usecase.GenerateReplenishmentInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ProductID:   productID,
		SourceBinID: sourceBinID,
		TargetBinID: targetBinID,
		Qty:         req.Qty,
		Priority:    priority,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "replenishment task generated", out)
}

// ---- Start Replenishment --------------------------------------------------

func (h *Handler) StartReplenishment(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.startReplenishmentUC.Execute(ctx, usecase.StartReplenishmentInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "replenishment started", out)
}

// ---- Complete Replenishment -----------------------------------------------

func (h *Handler) CompleteReplenishment(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.completeReplenishmentUC.Execute(ctx, usecase.CompleteReplenishmentInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		TaskID:      taskID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "replenishment completed", out)
}

// ---- List Replenishments --------------------------------------------------

func (h *Handler) ListReplenishments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.listReplenishmentsUC.Execute(ctx, usecase.ListReplenishmentsInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "replenishment tasks retrieved", out)
}
