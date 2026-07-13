package http

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// ---- Packing Response DTOs ----------------------------------------------

type PackingDetailResponse struct {
	ID               uuid.UUID  `json:"id"`
	PackingID        uuid.UUID  `json:"packing_id"`
	OutboundDetailID uuid.UUID  `json:"outbound_detail_id"`
	ProductID        uuid.UUID  `json:"product_id"`
	PackedQty        float64    `json:"packed_qty"`
	Weight           float64    `json:"weight"`
	Volume           float64    `json:"volume"`
	CartonNo         string     `json:"carton_no,omitempty"`
	PalletNo         string     `json:"pallet_no,omitempty"`
	BatchNo          string     `json:"batch_no,omitempty"`
	PackedBy         *uuid.UUID `json:"packed_by,omitempty"`
	PackedAt         *string    `json:"packed_at,omitempty"`
}

type PackingResponse struct {
	ID               uuid.UUID               `json:"id"`
	TenantID         uuid.UUID               `json:"tenant_id"`
	WarehouseID      uuid.UUID               `json:"warehouse_id"`
	PackingNo        string                  `json:"packing_no"`
	OutboundHeaderID uuid.UUID               `json:"outbound_header_id"`
	PackingStatus    int16                   `json:"packing_status"`
	CartonCount      int                     `json:"carton_count"`
	PalletCount      int                     `json:"pallet_count"`
	TotalWeight      float64                 `json:"total_weight"`
	TotalVolume      float64                 `json:"total_volume"`
	PackedBy         *uuid.UUID              `json:"packed_by,omitempty"`
	StartedAt        *string                 `json:"started_at,omitempty"`
	CompletedAt      *string                 `json:"completed_at,omitempty"`
	Details          []PackingDetailResponse `json:"details,omitempty"`
}

func toPackingResponse(p *domain.Packing) PackingResponse {
	resp := PackingResponse{
		ID:               p.ID,
		TenantID:         p.TenantID,
		WarehouseID:      p.WarehouseID,
		PackingNo:        p.PackingNo,
		OutboundHeaderID: p.OutboundHeaderID,
		PackingStatus:    int16(p.PackingStatus),
		CartonCount:      p.CartonCount,
		PalletCount:      p.PalletCount,
		TotalWeight:      p.TotalWeight,
		TotalVolume:      p.TotalVolume,
		PackedBy:         p.PackedBy,
	}
	if p.StartedAt != nil {
		s := p.StartedAt.Format("2006-01-02T15:04:05Z")
		resp.StartedAt = &s
	}
	if p.CompletedAt != nil {
		s := p.CompletedAt.Format("2006-01-02T15:04:05Z")
		resp.CompletedAt = &s
	}
	if len(p.Details) > 0 {
		resp.Details = make([]PackingDetailResponse, len(p.Details))
		for i, d := range p.Details {
			resp.Details[i] = PackingDetailResponse{
				ID:               d.ID,
				PackingID:        d.PackingID,
				OutboundDetailID: d.OutboundDetailID,
				ProductID:        d.ProductID,
				PackedQty:        d.PackedQty,
				Weight:           d.Weight,
				Volume:           d.Volume,
				CartonNo:         d.CartonNo,
				PalletNo:         d.PalletNo,
				BatchNo:          d.BatchNo,
				PackedBy:         d.PackedBy,
			}
			if d.PackedAt != nil {
				s := d.PackedAt.Format("2006-01-02T15:04:05Z")
				resp.Details[i].PackedAt = &s
			}
		}
	}
	return resp
}

// ---- Shipment Response DTOs ---------------------------------------------

type ShipmentDetailResponse struct {
	ID               uuid.UUID `json:"id"`
	ShipmentID       uuid.UUID `json:"shipment_id"`
	OutboundDetailID uuid.UUID `json:"outbound_detail_id"`
	ShippedQty       float64   `json:"shipped_qty"`
}

type ShipmentResponse struct {
	ID                    uuid.UUID                `json:"id"`
	TenantID              uuid.UUID                `json:"tenant_id"`
	WarehouseID           uuid.UUID                `json:"warehouse_id"`
	ShipmentNo            string                   `json:"shipment_no"`
	OutboundHeaderID      uuid.UUID                `json:"outbound_header_id"`
	ShipmentStatus        int16                    `json:"shipment_status"`
	CarrierID             *uuid.UUID               `json:"carrier_id,omitempty"`
	VehicleNo             string                   `json:"vehicle_no,omitempty"`
	DriverName            string                   `json:"driver_name,omitempty"`
	LoadPlanID            *uuid.UUID               `json:"load_plan_id,omitempty"`
	LabelGeneratedAt      *string                  `json:"label_generated_at,omitempty"`
	DispatchedBy          *uuid.UUID               `json:"dispatched_by,omitempty"`
	DepartureTime         *string                  `json:"departure_time,omitempty"`
	InTransitAt           *string                  `json:"in_transit_at,omitempty"`
	DeliveredAt           *string                  `json:"delivered_at,omitempty"`
	ReceiverName          string                   `json:"receiver_name,omitempty"`
	DeliveryNotes         string                   `json:"delivery_notes,omitempty"`
	PODReference          string                   `json:"pod_reference,omitempty"`
	PODProofURL           string                   `json:"pod_proof_url,omitempty"`
	PODDriverName         string                   `json:"pod_driver_name,omitempty"`
	PODConfirmedVia       string                   `json:"pod_confirmed_via,omitempty"`
	DeliveryFailedAt      *string                  `json:"delivery_failed_at,omitempty"`
	DeliveryFailureReason string                   `json:"delivery_failure_reason,omitempty"`
	Details               []ShipmentDetailResponse `json:"details,omitempty"`
	CreatedAt             string                   `json:"created_at"`
}

func toShipmentResponse(s *domain.WmsShipment) ShipmentResponse {
	resp := ShipmentResponse{
		ID:               s.ID,
		TenantID:         s.TenantID,
		WarehouseID:      s.WarehouseID,
		ShipmentNo:       s.ShipmentNo,
		OutboundHeaderID: s.OutboundHeaderID,
		ShipmentStatus:   int16(s.ShipmentStatus),
		CarrierID:        s.CarrierID,
		VehicleNo:        s.VehicleNo,
		DriverName:       s.DriverName,
		LoadPlanID:       s.LoadPlanID,
		DispatchedBy:     s.DispatchedBy,
		CreatedAt:        s.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if s.DepartureTime != nil {
		dt := s.DepartureTime.Format("2006-01-02T15:04:05Z")
		resp.DepartureTime = &dt
	}
	if s.LabelGeneratedAt != nil {
		v := s.LabelGeneratedAt.Format("2006-01-02T15:04:05Z")
		resp.LabelGeneratedAt = &v
	}
	if s.InTransitAt != nil {
		v := s.InTransitAt.Format("2006-01-02T15:04:05Z")
		resp.InTransitAt = &v
	}
	if s.DeliveredAt != nil {
		v := s.DeliveredAt.Format("2006-01-02T15:04:05Z")
		resp.DeliveredAt = &v
	}
	if s.DeliveryFailedAt != nil {
		v := s.DeliveryFailedAt.Format("2006-01-02T15:04:05Z")
		resp.DeliveryFailedAt = &v
	}
	resp.ReceiverName = s.ReceiverName
	resp.DeliveryNotes = s.DeliveryNotes
	resp.PODReference = s.PODReference
	resp.PODProofURL = s.PODProofURL
	resp.PODDriverName = s.PODDriverName
	resp.PODConfirmedVia = s.PODConfirmedVia
	resp.DeliveryFailureReason = s.DeliveryFailureReason
	if len(s.Details) > 0 {
		resp.Details = make([]ShipmentDetailResponse, len(s.Details))
		for i, d := range s.Details {
			resp.Details[i] = ShipmentDetailResponse{
				ID:               d.ID,
				ShipmentID:       d.ShipmentID,
				OutboundDetailID: d.OutboundDetailID,
				ShippedQty:       d.ShippedQty,
			}
		}
	}
	return resp
}

func (h *Handler) MarkShipmentInTransit(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.markShipmentInTransitUC.Execute(ctx, usecase.MarkShipmentInTransitInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), ShipmentID: shipmentID, UserID: uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipment marked in transit", out)
}

type ConfirmDeliveryRequest struct {
	ReceiverName  string `json:"receiver_name" validate:"required"`
	ReceivedAt    string `json:"received_at,omitempty"`
	DeliveryNotes string `json:"delivery_notes,omitempty"`
	PODReference  string `json:"pod_reference,omitempty"`
}

func (h *Handler) ConfirmShipmentDelivery(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req ConfirmDeliveryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	var receivedAt *time.Time
	if req.ReceivedAt != "" {
		t, err := time.Parse(time.RFC3339, req.ReceivedAt)
		if err != nil {
			response.Error(c, err)
			return
		}
		receivedAt = &t
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.confirmDeliveryUC.Execute(ctx, usecase.ConfirmDeliveryInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), ShipmentID: shipmentID,
		ReceiverName: req.ReceiverName, ReceivedAt: receivedAt, DeliveryNotes: req.DeliveryNotes, PODReference: req.PODReference, UserID: uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipment delivery confirmed", out)
}

type DeliveryFailureRequest struct {
	Reason string `json:"reason" validate:"required"`
}

func (h *Handler) FailShipmentDelivery(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req DeliveryFailureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	ctx := shared.ContextFromGin(c)
	out, err := h.failDeliveryUC.Execute(ctx, usecase.FailDeliveryInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), ShipmentID: shipmentID, Reason: req.Reason, UserID: uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipment delivery failed", out)
}

func (h *Handler) ReturnShipmentToWarehouse(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	var req DeliveryFailureRequest
	_ = c.ShouldBindJSON(&req)
	ctx := shared.ContextFromGin(c)
	out, err := h.returnToWarehouseUC.Execute(ctx, usecase.ReturnToWarehouseInput{
		TenantID: uuid.UUID(shared.MustTenantID(ctx)), WarehouseID: uuid.UUID(shared.WarehouseIDFrom(ctx)), ShipmentID: shipmentID, Reason: req.Reason, UserID: uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipment returned to warehouse", out)
}

// ---- Start Packing --------------------------------------------------------

type StartPackingRequest struct {
	OutboundHeaderID string `json:"outbound_header_id" validate:"required,uuid"`
}

func (h *Handler) StartPacking(c *gin.Context) {
	var req StartPackingRequest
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
	outboundHeaderID, _ := uuid.Parse(req.OutboundHeaderID)

	out, err := h.startPackingUC.Execute(ctx, usecase.StartPackingInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: outboundHeaderID,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "packing started", out)
}

func (h *Handler) StartPackingForOutbound(c *gin.Context) {
	outboundIDParam := c.Param("outboundID")
	if outboundIDParam == "" {
		outboundIDParam = c.Param("id")
	}
	outboundHeaderID, err := uuid.Parse(outboundIDParam)
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.startPackingUC.Execute(ctx, usecase.StartPackingInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: outboundHeaderID,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "packing started", out)
}

// ---- Confirm Packing Detail -----------------------------------------------

type ConfirmPackingDetailRequest struct {
	PackedQty float64 `json:"packed_qty"         validate:"required,positive_qty"`
	Weight    float64 `json:"weight"              validate:"omitempty"`
	Volume    float64 `json:"volume"              validate:"omitempty"`
	CartonNo  string  `json:"carton_no,omitempty"`
	PalletNo  string  `json:"pallet_no,omitempty"`
}

func (h *Handler) ConfirmPackingDetail(c *gin.Context) {
	packingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	detailID, err := uuid.Parse(c.Param("detailId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ConfirmPackingDetailRequest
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

	out, err := h.confirmPackingDetailUC.Execute(ctx, usecase.ConfirmPackingDetailInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		PackingID:   packingID,
		DetailID:    detailID,
		PackedQty:   req.PackedQty,
		Weight:      req.Weight,
		Volume:      req.Volume,
		CartonNo:    req.CartonNo,
		PalletNo:    req.PalletNo,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "packing detail confirmed", out)
}

// ---- Complete Packing ----------------------------------------------------

func (h *Handler) CompletePacking(c *gin.Context) {
	packingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.completePackingUC.Execute(ctx, usecase.CompletePackingInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		PackingID:   packingID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "packing completed", out)
}

// ---- List Packings --------------------------------------------------------

func (h *Handler) ListPackings(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.PackingStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.PackingStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listPackingsUC.Execute(ctx, usecase.ListPackingsInput{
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

	packings := make([]PackingResponse, len(out.Packings))
	for i, p := range out.Packings {
		packings[i] = toPackingResponse(p)
	}
	response.Paginated(c, "packings retrieved", packings, pagination.NewMeta(page, out.Total))
}

// ---- Get Packing By ID ----------------------------------------------------

func (h *Handler) GetPackingByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getPackingByIDUC.Execute(ctx, usecase.GetPackingByIDInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ID:          id,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "packing retrieved", toPackingResponse(out.Packing))
}

// ---- Create Shipment ------------------------------------------------------

type CreateShipmentRequest struct {
	OutboundHeaderID string  `json:"outbound_header_id"  validate:"required,uuid"`
	LoadPlanID       *string `json:"load_plan_id,omitempty" validate:"omitempty,uuid"`
	CarrierID        *string `json:"carrier_id,omitempty"  validate:"omitempty,uuid"`
	VehicleNo        *string `json:"vehicle_no,omitempty"`
	DriverName       *string `json:"driver_name,omitempty"`
	DockDoorID       *string `json:"dock_door_id,omitempty" validate:"omitempty,uuid"`
	StagingArea      *string `json:"staging_area,omitempty"`
}

func (h *Handler) CreateShipment(c *gin.Context) {
	var req CreateShipmentRequest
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

	outboundHeaderID, _ := uuid.Parse(req.OutboundHeaderID)

	var loadPlanID *uuid.UUID
	if req.LoadPlanID != nil && *req.LoadPlanID != "" {
		lid, _ := uuid.Parse(*req.LoadPlanID)
		loadPlanID = &lid
	}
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

	out, err := h.createShipmentUC.Execute(ctx, usecase.CreateShipmentInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: outboundHeaderID,
		LoadPlanID:       loadPlanID,
		CarrierID:        carrierID,
		VehicleNo:        req.VehicleNo,
		DriverName:       req.DriverName,
		DockDoorID:       dockDoorID,
		StagingArea:      req.StagingArea,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "shipment created", out)
}

// ---- Dispatch Shipment ----------------------------------------------------

func (h *Handler) DispatchShipment(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.dispatchShipmentUC.Execute(ctx, usecase.DispatchShipmentInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ShipmentID:  shipmentID,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipment dispatched", out)
}

// ---- List Shipments -------------------------------------------------------

func (h *Handler) ListShipments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.WmsShipmentStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.WmsShipmentStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listShipmentsUC.Execute(ctx, usecase.ListShipmentsInput{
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

	shipments := make([]ShipmentResponse, len(out.Shipments))
	for i, s := range out.Shipments {
		shipments[i] = toShipmentResponse(s)
	}
	response.Paginated(c, "shipments retrieved", shipments, pagination.NewMeta(page, out.Total))
}

// ---- Get Shipment By ID ---------------------------------------------------

func (h *Handler) GetShipmentByID(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out, err := h.getShipmentByIDUC.Execute(ctx, usecase.GetShipmentByIDInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ID:          id,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipment retrieved", toShipmentResponse(out.Shipment))
}
