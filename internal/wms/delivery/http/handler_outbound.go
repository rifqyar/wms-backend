package http

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// ---- Outbound Response DTOs ----------------------------------------------

type OutboundDetailResponse struct {
	ID                 uuid.UUID  `json:"id"`
	LineNo             int        `json:"line_no"`
	ProductID          uuid.UUID  `json:"product_id"`
	SalesOrderDetailID *uuid.UUID `json:"sales_order_detail_id,omitempty"`
	OrderedQty         float64    `json:"ordered_qty"`
	PickedQty          float64    `json:"picked_qty"`
	ShippedQty         float64    `json:"shipped_qty"`
	BatchNo            string     `json:"batch_no,omitempty"`
	SourceBinID        *uuid.UUID `json:"source_bin_id,omitempty"`
	LineStatus         int16      `json:"line_status"`
	AllocationStrategy *int16     `json:"allocation_strategy,omitempty"`
}

type OutboundHeaderResponse struct {
	ID             uuid.UUID                `json:"id"`
	TenantID       uuid.UUID                `json:"tenant_id"`
	WarehouseID    uuid.UUID                `json:"warehouse_id"`
	OutboundNo     string                   `json:"outbound_no"`
	OutboundType   int16                    `json:"outbound_type"`
	OutboundStatus int16                    `json:"outbound_status"`
	Priority       int16                    `json:"priority"`
	CustomerID     *uuid.UUID               `json:"customer_id,omitempty"`
	SalesOrderID   *uuid.UUID               `json:"sales_order_id,omitempty"`
	ApprovalStatus int16                    `json:"approval_status"`
	WaveID         *uuid.UUID               `json:"wave_id,omitempty"`
	CarrierID      *uuid.UUID               `json:"carrier_id,omitempty"`
	DockDoorID     *uuid.UUID               `json:"dock_door_id,omitempty"`
	StagingArea    *string                  `json:"staging_area,omitempty"`
	ReferenceNo    *string                  `json:"reference_no,omitempty"`
	Notes          *string                  `json:"notes,omitempty"`
	ShipmentDate   *time.Time               `json:"shipment_date,omitempty"`
	CreatedBy      *uuid.UUID               `json:"created_by,omitempty"`
	CreatedAt      time.Time                `json:"created_at"`
	Details        []OutboundDetailResponse `json:"details,omitempty"`
}

func toOutboundHeaderResponse(h *domain.OutboundHeader) OutboundHeaderResponse {
	resp := OutboundHeaderResponse{
		ID:             h.ID,
		TenantID:       h.TenantID,
		WarehouseID:    h.WarehouseID,
		OutboundNo:     h.OutboundNo,
		OutboundType:   int16(h.OutboundType),
		OutboundStatus: int16(h.OutboundStatus),
		Priority:       h.Priority,
		CustomerID:     h.CustomerID,
		SalesOrderID:   h.SalesOrderID,
		ApprovalStatus: int16(h.ApprovalStatus),
		WaveID:         h.WaveID,
		CarrierID:      h.CarrierID,
		DockDoorID:     h.DockDoorID,
		StagingArea:    h.StagingArea,
		ReferenceNo:    h.ReferenceNo,
		Notes:          h.Notes,
		ShipmentDate:   h.ShipmentDate,
		CreatedBy:      h.CreatedBy,
		CreatedAt:      h.CreatedAt,
	}
	if len(h.Details) > 0 {
		resp.Details = make([]OutboundDetailResponse, len(h.Details))
		for i, d := range h.Details {
			resp.Details[i] = OutboundDetailResponse{
				ID:                 d.ID,
				LineNo:             d.LineNo,
				ProductID:          d.ProductID,
				SalesOrderDetailID: d.SalesOrderDetailID,
				OrderedQty:         d.OrderedQty,
				PickedQty:          d.PickedQty,
				ShippedQty:         d.ShippedQty,
				BatchNo:            d.BatchNo,
				SourceBinID:        d.SourceBinID,
				LineStatus:         int16(d.LineStatus),
				AllocationStrategy: d.AllocationStrategy,
			}
		}
	}
	return resp
}

type WaveResponse struct {
	ID               uuid.UUID  `json:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	WarehouseID      uuid.UUID  `json:"warehouse_id"`
	WaveNo           string     `json:"wave_no"`
	WaveStatus       int16      `json:"wave_status"`
	WaveType         *int16     `json:"wave_type,omitempty"`
	Priority         int16      `json:"priority"`
	TotalOrders      int        `json:"total_orders"`
	TotalLines       int        `json:"total_lines"`
	TotalQty         float64    `json:"total_qty"`
	PlannedShipDate  *time.Time `json:"planned_ship_date,omitempty"`
	CarrierRoute     *string    `json:"carrier_route,omitempty"`
	TemperatureClass *string    `json:"temperature_class,omitempty"`
	ReleasedAt       *time.Time `json:"released_at,omitempty"`
	CreatedBy        *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

func toWaveResponse(w *domain.Wave) WaveResponse {
	var waveType *int16
	if w.WaveType != nil {
		wt := int16(*w.WaveType)
		waveType = &wt
	}
	return WaveResponse{
		ID:               w.ID,
		TenantID:         w.TenantID,
		WarehouseID:      w.WarehouseID,
		WaveNo:           w.WaveNo,
		WaveStatus:       int16(w.WaveStatus),
		WaveType:         waveType,
		Priority:         w.Priority,
		TotalOrders:      w.TotalOrders,
		TotalLines:       w.TotalLines,
		TotalQty:         w.TotalQty,
		PlannedShipDate:  w.PlannedShipDate,
		CarrierRoute:     w.CarrierRoute,
		TemperatureClass: w.TemperatureClass,
		ReleasedAt:       w.ReleasedAt,
		CreatedBy:        w.CreatedBy,
		CreatedAt:        w.CreatedAt,
	}
}

type LoadPlanDetailResponse struct {
	ID               uuid.UUID `json:"id"`
	LoadPlanID       uuid.UUID `json:"load_plan_id"`
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
	LoadSequence     int       `json:"load_sequence"`
}

type LoadPlanResponse struct {
	ID               uuid.UUID                `json:"id"`
	TenantID         uuid.UUID                `json:"tenant_id"`
	WarehouseID      uuid.UUID                `json:"warehouse_id"`
	LoadPlanNo       string                   `json:"load_plan_no"`
	WaveID           uuid.UUID                `json:"wave_id"`
	CarrierID        *uuid.UUID               `json:"carrier_id,omitempty"`
	VehicleNo        *string                  `json:"vehicle_no,omitempty"`
	DockDoorID       *uuid.UUID               `json:"dock_door_id,omitempty"`
	StagingArea      *string                  `json:"staging_area,omitempty"`
	LoadSequence     int                      `json:"load_sequence"`
	LoadStatus       int16                    `json:"load_status"`
	PlannedDeparture *time.Time               `json:"planned_departure,omitempty"`
	Details          []LoadPlanDetailResponse `json:"details,omitempty"`
	CreatedBy        *uuid.UUID               `json:"created_by,omitempty"`
	CreatedAt        time.Time                `json:"created_at"`
}

func toLoadPlanResponse(lp *domain.LoadPlan) LoadPlanResponse {
	resp := LoadPlanResponse{
		ID:               lp.ID,
		TenantID:         lp.TenantID,
		WarehouseID:      lp.WarehouseID,
		LoadPlanNo:       lp.LoadPlanNo,
		WaveID:           lp.WaveID,
		CarrierID:        lp.CarrierID,
		VehicleNo:        lp.VehicleNo,
		DockDoorID:       lp.DockDoorID,
		StagingArea:      lp.StagingArea,
		LoadSequence:     lp.LoadSequence,
		LoadStatus:       int16(lp.LoadStatus),
		PlannedDeparture: lp.PlannedDeparture,
		CreatedBy:        lp.CreatedBy,
		CreatedAt:        lp.CreatedAt,
	}
	if len(lp.Details) > 0 {
		resp.Details = make([]LoadPlanDetailResponse, len(lp.Details))
		for i, d := range lp.Details {
			resp.Details[i] = LoadPlanDetailResponse{
				ID:               d.ID,
				LoadPlanID:       d.LoadPlanID,
				OutboundHeaderID: d.OutboundHeaderID,
				LoadSequence:     d.LoadSequence,
			}
		}
	}
	return resp
}

type AllocationPreferenceResponse struct {
	ID                     uuid.UUID  `json:"id"`
	TenantID               uuid.UUID  `json:"tenant_id"`
	WarehouseID            uuid.UUID  `json:"warehouse_id"`
	ScopeLevel             int16      `json:"scope_level"`
	CategoryID             *uuid.UUID `json:"category_id,omitempty"`
	ProductID              *uuid.UUID `json:"product_id,omitempty"`
	AllocationStrategy     int16      `json:"allocation_strategy"`
	AllowPartialAllocation bool       `json:"allow_partial_allocation"`
	ShortageBehavior       int16      `json:"shortage_behavior"`
	RespectHold            bool       `json:"respect_hold"`
	RespectExpiry          bool       `json:"respect_expiry"`
	MinShelfLifeDays       int        `json:"min_shelf_life_days"`
	PriorityOrder          int        `json:"priority_order"`
	IsActive               bool       `json:"is_active"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

func toAllocationPreferenceResponse(pref domain.AllocationPreference) AllocationPreferenceResponse {
	return AllocationPreferenceResponse{
		ID:                     pref.ID,
		TenantID:               pref.TenantID,
		WarehouseID:            pref.WarehouseID,
		ScopeLevel:             int16(pref.ScopeLevel),
		CategoryID:             pref.CategoryID,
		ProductID:              pref.ProductID,
		AllocationStrategy:     pref.AllocationStrategy,
		AllowPartialAllocation: pref.AllowPartialAllocation,
		ShortageBehavior:       int16(pref.ShortageBehavior),
		RespectHold:            pref.RespectHold,
		RespectExpiry:          pref.RespectExpiry,
		MinShelfLifeDays:       pref.MinShelfLifeDays,
		PriorityOrder:          pref.PriorityOrder,
		IsActive:               pref.IsActive,
		CreatedAt:              pref.CreatedAt,
		UpdatedAt:              pref.UpdatedAt,
	}
}

// ---- List Outbounds -----------------------------------------------------

func (h *Handler) ListOutbounds(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.OutboundStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.OutboundStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listOutboundsUC.Execute(ctx, usecase.ListOutboundsInput{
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

	headers := make([]OutboundHeaderResponse, len(out.Outbounds))
	for i, oh := range out.Outbounds {
		headers[i] = toOutboundHeaderResponse(oh)
	}
	response.Paginated(c, "outbounds retrieved", headers, pagination.NewMeta(page, out.Total))
}

// ---- Get Outbound By ID ------------------------------------------------

func (h *Handler) GetOutboundByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getOutboundByIDUC.Execute(ctx, usecase.GetOutboundByIDInput{
		TenantID: tenantID,
		ID:       id,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "outbound retrieved", toOutboundHeaderResponse(out.Outbound))
}

// ---- Evaluate Allocation (preview) --------------------------------------

type EvaluateAllocationLineRequest struct {
	ProductID  string  `json:"product_id"    validate:"required,uuid"`
	CategoryID *string `json:"category_id"   validate:"omitempty,uuid"`
	Qty        float64 `json:"qty"           validate:"required,positive_qty"`
}

type EvaluateAllocationRequest struct {
	SalesOrderID string                          `json:"sales_order_id" validate:"required,uuid"`
	Lines        []EvaluateAllocationLineRequest `json:"lines"          validate:"required,min=1,dive"`
}

func (h *Handler) EvaluateAllocation(c *gin.Context) {
	var req EvaluateAllocationRequest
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

	salesOrderID, _ := uuid.Parse(req.SalesOrderID)

	lines := make([]usecase.AllocationLineInput, len(req.Lines))
	for i, l := range req.Lines {
		productID, _ := uuid.Parse(l.ProductID)
		var categoryID *uuid.UUID
		if l.CategoryID != nil && *l.CategoryID != "" {
			cid, _ := uuid.Parse(*l.CategoryID)
			categoryID = &cid
		}
		lines[i] = usecase.AllocationLineInput{
			ProductID:  productID,
			CategoryID: categoryID,
			Qty:        l.Qty,
		}
	}

	out, err := h.evaluateAllocationUC.Execute(ctx, usecase.EvaluateAllocationInput{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		SalesOrderID: salesOrderID,
		Lines:        lines,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "allocation evaluation completed", out)
}

// ---- Allocate (create outbound + reservations) --------------------------

type AllocateLineRequest struct {
	ProductID          string  `json:"product_id"            validate:"required,uuid"`
	CategoryID         *string `json:"category_id"           validate:"omitempty,uuid"`
	SalesOrderDetailID *string `json:"sales_order_detail_id" validate:"omitempty,uuid"`
	OrderedQty         float64 `json:"ordered_qty"           validate:"required,positive_qty"`
}

type AllocateRequest struct {
	SalesOrderID     string                `json:"sales_order_id"      validate:"required,uuid"`
	OutboundHeaderID string                `json:"outbound_header_id"  validate:"omitempty,uuid"`
	Strategy         *int16                `json:"strategy,omitempty"`
	Lines            []AllocateLineRequest `json:"lines"               validate:"required,min=1,dive"`
}

func (h *Handler) AllocateOutbound(c *gin.Context) {
	var req AllocateRequest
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
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse selection is required for outbound allocation"))
		return
	}

	salesOrderID, _ := uuid.Parse(req.SalesOrderID)
	var outboundHeaderID *uuid.UUID
	if req.OutboundHeaderID != "" {
		parsed, _ := uuid.Parse(req.OutboundHeaderID)
		outboundHeaderID = &parsed
	}

	lines := make([]usecase.AllocateLineInput, len(req.Lines))
	for i, l := range req.Lines {
		productID, _ := uuid.Parse(l.ProductID)
		var categoryID *uuid.UUID
		if l.CategoryID != nil && *l.CategoryID != "" {
			cid, _ := uuid.Parse(*l.CategoryID)
			categoryID = &cid
		}
		var salesOrderDetailID *uuid.UUID
		if l.SalesOrderDetailID != nil && *l.SalesOrderDetailID != "" {
			sid, _ := uuid.Parse(*l.SalesOrderDetailID)
			salesOrderDetailID = &sid
		}
		lines[i] = usecase.AllocateLineInput{
			ProductID:          productID,
			CategoryID:         categoryID,
			SalesOrderDetailID: salesOrderDetailID,
			OrderedQty:         l.OrderedQty,
		}
	}

	out, err := h.allocateUC.Execute(ctx, usecase.AllocateInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		SalesOrderID:     salesOrderID,
		OutboundHeaderID: outboundHeaderID,
		Strategy:         req.Strategy,
		Lines:            lines,
		UserID:           userID,
	})
	if err != nil {
		log := zap.L()
		if h.allocateUC != nil && h.allocateUC.Log != nil {
			log = h.allocateUC.Log
		}
		log.Error("failed to allocate outbound",
			zap.Error(err),
			zap.String("request_id", c.GetString("request_id")),
			zap.String("tenant_id", tenantID.String()),
			zap.String("warehouse_id", warehouseID.String()),
			zap.String("sales_order_id", salesOrderID.String()),
			zap.Int("line_count", len(lines)),
		)
		response.Error(c, err)
		return
	}
	response.Created(c, "allocation created", out)
}

// ---- Release Allocation -------------------------------------------------

func (h *Handler) ReleaseAllocation(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.releaseAllocationUC.Execute(ctx, usecase.ReleaseAllocationInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: id,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "allocation released", out)
}

type ReleaseAllocationRequest struct {
	OutboundHeaderID string `json:"outbound_header_id" validate:"required,uuid"`
}

func (h *Handler) ReleaseAllocationByBody(c *gin.Context) {
	var req ReleaseAllocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	id, _ := uuid.Parse(req.OutboundHeaderID)
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.releaseAllocationUC.Execute(ctx, usecase.ReleaseAllocationInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: id,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "allocation released", out)
}

// ---- Get Allocation By Sales Order ---------------------------------------

func (h *Handler) GetAllocationByOrder(c *gin.Context) {
	salesOrderID, err := uuid.Parse(c.Param("salesOrderId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.getAllocationByOrderUC.Execute(ctx, tenantID, warehouseID, salesOrderID)
	if err != nil {
		response.Error(c, err)
		return
	}
	if out.OutboundHeader == nil {
		response.OK(c, "no allocation found", nil)
		return
	}
	response.OK(c, "allocation retrieved", toOutboundHeaderResponse(out.OutboundHeader))
}

// ---- Allocation Preferences ----------------------------------------------

type UpsertAllocationPreferenceRequest struct {
	ScopeLevel             int16   `json:"scope_level"               validate:"min=0,max=2"`
	CategoryID             *string `json:"category_id,omitempty"     validate:"omitempty,uuid"`
	ProductID              *string `json:"product_id,omitempty"       validate:"omitempty,uuid"`
	AllocationStrategy     int16   `json:"allocation_strategy"        validate:"required,min=1,max=3"`
	AllowPartialAllocation bool    `json:"allow_partial_allocation"`
	ShortageBehavior       int16   `json:"shortage_behavior"          validate:"required,min=1,max=4"`
	RespectHold            bool    `json:"respect_hold"`
	RespectExpiry          bool    `json:"respect_expiry"`
	MinShelfLifeDays       int     `json:"min_shelf_life_days"        validate:"min=0"`
	PriorityOrder          int     `json:"priority_order"             validate:"min=0"`
}

func (h *Handler) UpsertAllocationPreference(c *gin.Context) {
	var req UpsertAllocationPreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	if req.ScopeLevel == int16(domain.AllocPrefScopeCategory) && (req.CategoryID == nil || *req.CategoryID == "") {
		response.ValidationError(c, map[string]string{"category_id": "category_id is required for category scope"})
		return
	}
	if req.ScopeLevel == int16(domain.AllocPrefScopeProduct) && (req.ProductID == nil || *req.ProductID == "") {
		response.ValidationError(c, map[string]string{"product_id": "product_id is required for product scope"})
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var categoryID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		cid, _ := uuid.Parse(*req.CategoryID)
		categoryID = &cid
	}
	var productID *uuid.UUID
	if req.ProductID != nil && *req.ProductID != "" {
		pid, _ := uuid.Parse(*req.ProductID)
		productID = &pid
	}

	out, err := h.upsertAllocationPrefUC.Execute(ctx, usecase.UpsertAllocationPreferenceInput{
		TenantID:               tenantID,
		WarehouseID:            warehouseID,
		ScopeLevel:             req.ScopeLevel,
		CategoryID:             categoryID,
		ProductID:              productID,
		AllocationStrategy:     req.AllocationStrategy,
		AllowPartialAllocation: req.AllowPartialAllocation,
		ShortageBehavior:       req.ShortageBehavior,
		RespectHold:            req.RespectHold,
		RespectExpiry:          req.RespectExpiry,
		MinShelfLifeDays:       req.MinShelfLifeDays,
		PriorityOrder:          req.PriorityOrder,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "allocation preference saved", toAllocationPreferenceResponse(*out.Preference))
}

func (h *Handler) ListAllocationPreferences(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.listAllocationPrefsUC.Execute(ctx, tenantID, warehouseID)
	if err != nil {
		response.Error(c, err)
		return
	}
	total := len(out.Preferences)
	start := page.Offset()
	if start > total {
		start = total
	}
	end := start + page.Limit
	if end > total {
		end = total
	}
	preferences := out.Preferences[start:end]
	items := make([]AllocationPreferenceResponse, len(preferences))
	for i, pref := range preferences {
		items[i] = toAllocationPreferenceResponse(pref)
	}
	response.Paginated(c, "allocation preferences retrieved", items, pagination.NewMeta(page, int64(total)))
}

// ---- Generate Wave -------------------------------------------------------

type WaveGroupingRequest struct {
	Strategy         string   `json:"strategy,omitempty"`
	ShipmentDate     *string  `json:"shipment_date,omitempty"`
	TruckDeparture   *string  `json:"truck_departure,omitempty"`
	CarrierID        *string  `json:"carrier_id,omitempty"`
	RouteID          *string  `json:"route_id,omitempty"`
	CarrierRoute     *string  `json:"carrier_route,omitempty"`
	CustomerPriority *int     `json:"customer_priority,omitempty"`
	SLADeadline      *string  `json:"sla_deadline,omitempty"`
	WarehouseZone    *string  `json:"warehouse_zone,omitempty"`
	ZoneCodes        []string `json:"zone_codes,omitempty"`
	OrderPriority    *int     `json:"order_priority,omitempty"`
	TemperatureClass *string  `json:"temperature_class,omitempty"`
	ProductCategory  *string  `json:"product_category,omitempty"`
	MaxOrders        *int     `json:"max_orders,omitempty"`
	MaxLines         *int     `json:"max_lines,omitempty"`
	MaxWorkload      *float64 `json:"max_estimated_workload,omitempty"`
	PriorityLevels   []int16  `json:"priority_levels,omitempty"`
}

type GenerateWaveRequest struct {
	WaveType             *int16              `json:"wave_type,omitempty"`
	Priority             *int16              `json:"priority,omitempty"`
	Plan                 bool                `json:"plan,omitempty"`
	Strategy             string              `json:"strategy,omitempty"`
	ShipDate             *string             `json:"ship_date,omitempty"`
	CarrierID            *string             `json:"carrier_id,omitempty"`
	RouteID              *string             `json:"route_id,omitempty"`
	MaxOrders            *int                `json:"max_orders,omitempty"`
	MaxLines             *int                `json:"max_lines,omitempty"`
	MaxEstimatedWorkload *float64            `json:"max_estimated_workload,omitempty"`
	ZoneCodes            []string            `json:"zone_codes,omitempty"`
	PriorityLevels       []int16             `json:"priority_levels,omitempty"`
	Grouping             WaveGroupingRequest `json:"grouping"`
	OutboundIDs          []string            `json:"outbound_ids"`
}

func (h *Handler) GenerateWave(c *gin.Context) {
	var req GenerateWaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	outboundIDs := make([]uuid.UUID, len(req.OutboundIDs))
	for i, idStr := range req.OutboundIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, err)
			return
		}
		outboundIDs[i] = id
	}

	var shipmentDate *time.Time
	shipmentDateRaw := firstStringPtr(req.Grouping.ShipmentDate, req.ShipDate)
	if shipmentDateRaw != nil {
		t, err := parseWaveTime(*shipmentDateRaw)
		if err != nil {
			response.Error(c, err)
			return
		} else {
			shipmentDate = &t
		}
	}
	var truckDeparture *time.Time
	if req.Grouping.TruckDeparture != nil {
		t, err := parseWaveTime(*req.Grouping.TruckDeparture)
		if err != nil {
			response.Error(c, err)
			return
		} else {
			truckDeparture = &t
		}
	}
	var slaDeadline *time.Time
	if req.Grouping.SLADeadline != nil {
		t, err := parseWaveTime(*req.Grouping.SLADeadline)
		if err != nil {
			response.Error(c, err)
			return
		} else {
			slaDeadline = &t
		}
	}
	var carrierID *uuid.UUID
	carrierIDRaw := firstStringPtr(req.Grouping.CarrierID, req.CarrierID)
	if carrierIDRaw != nil && *carrierIDRaw != "" {
		id, err := uuid.Parse(*carrierIDRaw)
		if err != nil {
			response.Error(c, err)
			return
		}
		carrierID = &id
	}
	routeID := firstStringPtr(req.Grouping.RouteID, req.RouteID)
	maxOrders := firstIntPtr(req.Grouping.MaxOrders, req.MaxOrders)
	maxLines := firstIntPtr(req.Grouping.MaxLines, req.MaxLines)
	maxWorkload := firstFloatPtr(req.Grouping.MaxWorkload, req.MaxEstimatedWorkload)
	zoneCodes := req.Grouping.ZoneCodes
	if len(zoneCodes) == 0 {
		zoneCodes = req.ZoneCodes
	}
	priorityLevels := req.Grouping.PriorityLevels
	if len(priorityLevels) == 0 {
		priorityLevels = req.PriorityLevels
	}
	strategy := req.Grouping.Strategy
	if strategy == "" {
		strategy = req.Strategy
	}

	out, err := h.generateWaveUC.Execute(ctx, usecase.GenerateWaveInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		WaveType:    req.WaveType,
		Priority:    req.Priority,
		Plan:        req.Plan,
		Grouping: usecase.WaveGroupingCriteria{
			Strategy:         strategy,
			ShipmentDate:     shipmentDate,
			TruckDeparture:   truckDeparture,
			CarrierID:        carrierID,
			RouteID:          routeID,
			CarrierRoute:     req.Grouping.CarrierRoute,
			CustomerPriority: req.Grouping.CustomerPriority,
			SLADeadline:      slaDeadline,
			WarehouseZone:    req.Grouping.WarehouseZone,
			ZoneCodes:        zoneCodes,
			OrderPriority:    req.Grouping.OrderPriority,
			PriorityLevels:   priorityLevels,
			TemperatureClass: req.Grouping.TemperatureClass,
			ProductCategory:  req.Grouping.ProductCategory,
			MaxOrders:        maxOrders,
			MaxLines:         maxLines,
			MaxWorkload:      maxWorkload,
		},
		OutboundIDs: outboundIDs,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "wave generated", out)
}

func parseWaveTime(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", raw)
}

func firstStringPtr(values ...*string) *string {
	for _, value := range values {
		if value != nil && *value != "" {
			return value
		}
	}
	return nil
}

func firstIntPtr(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func firstFloatPtr(values ...*float64) *float64 {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

// ---- List Waves ----------------------------------------------------------

func (h *Handler) ListWaves(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.WaveStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.WaveStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listWavesUC.Execute(ctx, usecase.ListWavesInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		Limit:           page.Limit,
		Offset:          page.Offset(),
		Status:          statusPtr,
		ValidForPicking: c.Query("valid_for_picking") == "true",
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	waves := make([]WaveResponse, len(out.Waves))
	for i, w := range out.Waves {
		waves[i] = toWaveResponse(w)
	}
	response.Paginated(c, "waves retrieved", waves, pagination.NewMeta(page, out.Total))
}

// ---- Get Wave By ID ------------------------------------------------------

func (h *Handler) GetWaveByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getWaveByIDUC.Execute(ctx, usecase.GetWaveByIDInput{
		TenantID:    tenantID,
		WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		ID:          id,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "wave retrieved", toWaveResponse(out.Wave))
}

// ---- Plan Wave -----------------------------------------------------------

func (h *Handler) PlanWave(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.planWaveUC.Execute(ctx, usecase.PlanWaveInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		WaveID:      id,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "wave planned", out)
}

// ---- Release Wave --------------------------------------------------------

func (h *Handler) ReleaseWave(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.releaseWaveUC.Execute(ctx, usecase.ReleaseWaveInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		WaveID:      id,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	pickingOut, pickErr := h.generatePickingUC.Execute(ctx, usecase.GeneratePickingInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		WaveID:          id,
		UserID:          userID,
		PickingStrategy: int16(usecase.PickingStrategyOrder),
	})
	if pickErr != nil {
		response.Error(c, pickErr)
		return
	}

	response.OK(c, "wave released and picking tasks generated", gin.H{
		"wave":          out,
		"picking_tasks": pickingOut.PickingTasks,
	})
}

// ---- Cancel Wave ---------------------------------------------------------

type CancelWaveRequest struct {
	Reason string `json:"reason"`
}

func (h *Handler) CancelWave(c *gin.Context) {
	h.cancelWave(c, false)
}

func (h *Handler) SupervisorCancelWave(c *gin.Context) {
	h.cancelWave(c, true)
}

func (h *Handler) cancelWave(c *gin.Context, supervisorOverride bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req CancelWaveRequest
	_ = c.ShouldBindJSON(&req)

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.cancelWaveUC.Execute(ctx, usecase.CancelWaveInput{
		TenantID:           tenantID,
		WarehouseID:        warehouseID,
		WaveID:             id,
		UserID:             userID,
		Reason:             req.Reason,
		SupervisorOverride: supervisorOverride,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "wave cancelled", out)
}

// ---- Create Load Plan ----------------------------------------------------

type CreateLoadPlanRequest struct {
	WaveID            string   `json:"wave_id"             validate:"required,uuid"`
	CarrierID         *string  `json:"carrier_id,omitempty" validate:"omitempty,uuid"`
	VehicleNo         *string  `json:"vehicle_no,omitempty"`
	DockDoorID        *string  `json:"dock_door_id,omitempty" validate:"omitempty,uuid"`
	StagingArea       *string  `json:"staging_area,omitempty"`
	LoadSequence      int      `json:"load_sequence"`
	PlannedDeparture  *string  `json:"planned_departure,omitempty"`
	OutboundHeaderIDs []string `json:"outbound_header_ids" validate:"required,min=1"`
}

func (h *Handler) CreateLoadPlan(c *gin.Context) {
	var req CreateLoadPlanRequest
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

	var carrierID *uuid.UUID
	if req.CarrierID != nil && *req.CarrierID != "" {
		cid, _ := uuid.Parse(*req.CarrierID)
		carrierID = &cid
	}
	var dockDoorID *uuid.UUID
	if req.DockDoorID != nil && *req.DockDoorID != "" {
		did, _ := uuid.Parse(*req.DockDoorID)
		dockDoorID = &did
	}
	var plannedDeparture *time.Time
	if req.PlannedDeparture != nil {
		t, err := time.Parse(time.RFC3339, *req.PlannedDeparture)
		if err == nil {
			plannedDeparture = &t
		}
	}

	outboundIDs := make([]uuid.UUID, len(req.OutboundHeaderIDs))
	for i, idStr := range req.OutboundHeaderIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, err)
			return
		}
		outboundIDs[i] = id
	}

	out, err := h.createLoadPlanUC.Execute(ctx, usecase.CreateLoadPlanInput{
		TenantID:          tenantID,
		WarehouseID:       warehouseID,
		WaveID:            waveID,
		CarrierID:         carrierID,
		VehicleNo:         req.VehicleNo,
		DockDoorID:        dockDoorID,
		StagingArea:       req.StagingArea,
		LoadSequence:      req.LoadSequence,
		PlannedDeparture:  plannedDeparture,
		OutboundHeaderIDs: outboundIDs,
		UserID:            userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "load plan created", out)
}

// ---- List Load Plans -----------------------------------------------------

func (h *Handler) ListLoadPlans(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.LoadPlanStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.LoadPlanStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listLoadPlansUC.Execute(ctx, usecase.ListLoadPlansInput{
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

	plans := make([]LoadPlanResponse, len(out.LoadPlans))
	for i, lp := range out.LoadPlans {
		plans[i] = toLoadPlanResponse(lp)
	}
	response.Paginated(c, "load plans retrieved", plans, pagination.NewMeta(page, out.Total))
}

// ---- Get Load Plan By ID ------------------------------------------------

func (h *Handler) GetLoadPlanByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getLoadPlanByIDUC.Execute(ctx, usecase.GetLoadPlanByIDInput{
		TenantID:    tenantID,
		WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)),
		ID:          id,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "load plan retrieved", toLoadPlanResponse(out.LoadPlan))
}
