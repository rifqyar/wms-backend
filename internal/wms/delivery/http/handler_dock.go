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

// ---- ASN Response DTO ---------------------------------------------------

type ASNResponse struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	WarehouseID     uuid.UUID  `json:"warehouse_id"`
	ASNNo           string     `json:"asn_no"`
	SupplierID      *uuid.UUID `json:"supplier_id,omitempty"`
	ExpectedArrival *time.Time `json:"expected_arrival,omitempty"`
	ASNStatus       int16      `json:"asn_status"`
	CreatedAt       time.Time  `json:"created_at"`
}

type DockResponse struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	WarehouseID uuid.UUID `json:"warehouse_id"`
	DockCode    string    `json:"dock_code"`
	DockType    *int16    `json:"dock_type,omitempty"`
	IsActive    bool      `json:"is_active"`
}

func toASNResponse(asn *domain.ASN) ASNResponse {
	return ASNResponse{
		ID:              asn.ID,
		TenantID:        asn.TenantID,
		WarehouseID:     asn.WarehouseID,
		ASNNo:           asn.ASNNo,
		SupplierID:      asn.SupplierID,
		ExpectedArrival: asn.ExpectedArrival,
		ASNStatus:       int16(asn.ASNStatus),
		CreatedAt:       asn.CreatedAt,
	}
}

func toDockResponse(dock *domain.Dock) DockResponse {
	var dockType *int16
	if dock.DockType != nil {
		value := int16(*dock.DockType)
		dockType = &value
	}
	return DockResponse{
		ID:          dock.ID,
		TenantID:    dock.TenantID,
		WarehouseID: dock.WarehouseID,
		DockCode:    dock.DockCode,
		DockType:    dockType,
		IsActive:    dock.IsActive,
	}
}

// ---- Dock Appointment Response DTO --------------------------------------

type DockAppointmentResponse struct {
	ID                uuid.UUID  `json:"id"`
	AppointmentNo     string     `json:"appointment_no"`
	DockID            uuid.UUID  `json:"dock_id"`
	DockCode          string     `json:"dock_code,omitempty"`
	InboundHeaderID   *uuid.UUID `json:"inbound_header_id,omitempty"`
	AppointmentStatus int16      `json:"appointment_status"`
	StatusName        string     `json:"status_name"`
	AppointmentType   int16      `json:"appointment_type"`
	ScheduledStart    time.Time  `json:"scheduled_start"`
	ScheduledEnd      time.Time  `json:"scheduled_end"`
	CarrierName       string     `json:"carrier_name,omitempty"`
	VehicleNo         string     `json:"vehicle_no,omitempty"`
	DriverName        string     `json:"driver_name,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

func toAppointmentResponse(a *domain.DockAppointment) DockAppointmentResponse {
	resp := DockAppointmentResponse{
		ID:                a.ID,
		AppointmentNo:     a.AppointmentNo,
		DockID:            a.DockID,
		InboundHeaderID:   a.InboundHeaderID,
		AppointmentStatus: int16(a.AppointmentStatus),
		StatusName:        a.AppointmentStatus.String(),
		AppointmentType:   int16(a.AppointmentType),
		ScheduledStart:    a.ScheduledStart,
		ScheduledEnd:      a.ScheduledEnd,
		CarrierName:       a.CarrierName,
		VehicleNo:         a.VehicleNo,
		DriverName:        a.DriverName,
		CreatedAt:         a.CreatedAt,
	}
	if a.Dock != nil {
		resp.DockCode = a.Dock.DockCode
	}
	return resp
}

func toAppointmentListResponse(apts []*domain.DockAppointment) []DockAppointmentResponse {
	result := make([]DockAppointmentResponse, len(apts))
	for i, a := range apts {
		result[i] = toAppointmentResponse(a)
	}
	return result
}

// ---- Create ASN (POST /api/v1/wms/inbounds/:id/asn) ---------------------

type CreateASNRequest struct {
	SupplierID      *string `json:"supplier_id"       validate:"omitempty,uuid"`
	ExpectedArrival *string `json:"expected_arrival"`
}

func (h *Handler) ListASNs(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.ASNStatus
	if raw := c.Query("status"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.ValidationError(c, map[string]string{"status": "must be an integer"})
			return
		}
		status := domain.ASNStatus(parsed)
		statusPtr = &status
	}

	out, err := h.listASNUC.Execute(ctx, usecase.ListASNInput{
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
	dtos := make([]ASNResponse, 0, len(out.ASNs))
	for _, asn := range out.ASNs {
		dtos = append(dtos, toASNResponse(asn))
	}
	response.Paginated(c, "ASNs retrieved", dtos, pagination.NewMeta(page, out.Total))
}

func (h *Handler) CreateASN(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req CreateASNRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var suppPtr *uuid.UUID
	if req.SupplierID != nil {
		if id, err := uuid.Parse(*req.SupplierID); err == nil {
			suppPtr = &id
		}
	}

	out, err := h.createASNUC.Execute(ctx, usecase.CreateASNInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundID:       inboundID,
		SupplierID:      suppPtr,
		ExpectedArrival: req.ExpectedArrival,
		CreatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "ASN created", gin.H{
		"asn_id": out.ASNID,
		"asn_no": out.ASNNo,
	})
}

// ---- Create Dock Appointment (POST /api/v1/wms/dock/appointments) -------

type CreateDockAppointmentRequest struct {
	DockID          string  `json:"dock_id"          validate:"required,uuid"`
	InboundHeaderID *string `json:"inbound_header_id" validate:"omitempty,uuid"`
	AppointmentType int     `json:"appointment_type" validate:"required"`
	ScheduledStart  string  `json:"scheduled_start"  validate:"required"`
	ScheduledEnd    string  `json:"scheduled_end"    validate:"required"`
	CarrierName     string  `json:"carrier_name"`
	VehicleNo       string  `json:"vehicle_no"`
	DriverName      string  `json:"driver_name"`
	DriverPhone     string  `json:"driver_phone"`
	Notes           string  `json:"notes"`
}

func (h *Handler) CreateDockAppointment(c *gin.Context) {
	var req CreateDockAppointmentRequest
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

	dockID, _ := uuid.Parse(req.DockID)

	start, err := time.Parse(time.RFC3339, req.ScheduledStart)
	if err != nil {
		response.Error(c, err)
		return
	}
	end, err := time.Parse(time.RFC3339, req.ScheduledEnd)
	if err != nil {
		response.Error(c, err)
		return
	}

	var inboundPtr *uuid.UUID
	if req.InboundHeaderID != nil {
		if id, err := uuid.Parse(*req.InboundHeaderID); err == nil {
			inboundPtr = &id
		}
	}

	out, err := h.createDockAptUC.Execute(ctx, usecase.CreateDockAppointmentInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		DockID:          dockID,
		InboundHeaderID: inboundPtr,
		AppointmentType: req.AppointmentType,
		ScheduledStart:  start,
		ScheduledEnd:    end,
		CarrierName:     req.CarrierName,
		VehicleNo:       req.VehicleNo,
		DriverName:      req.DriverName,
		DriverPhone:     req.DriverPhone,
		Notes:           req.Notes,
		CreatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "dock appointment created", gin.H{
		"appointment_id": out.AppointmentID,
		"appointment_no": out.AppointmentNo,
	})
}

// ---- List Dock Appointments (GET /api/v1/wms/dock/appointments) ---------

func (h *Handler) ListDockAppointments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.AppointmentStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.AppointmentStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listDockAptsUC.Execute(ctx, usecase.ListDockAppointmentsInput{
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
	response.Paginated(c, "dock appointments retrieved",
		toAppointmentListResponse(out.Appointments),
		pagination.NewMeta(page, out.Total))
}

func (h *Handler) ListDocks(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	docks, err := h.listDocksUC.Execute(ctx, tenantID, warehouseID)
	if err != nil {
		response.Error(c, err)
		return
	}
	dtos := make([]DockResponse, 0, len(docks))
	for _, dock := range docks {
		dtos = append(dtos, toDockResponse(dock))
	}
	response.OK(c, "docks retrieved", dtos)
}

// ---- Truck Check-In (POST /api/v1/wms/truck/checkin) --------------------

type TruckCheckinRequest struct {
	AppointmentID   *string `json:"appointment_id"    validate:"omitempty,uuid"`
	InboundHeaderID *string `json:"inbound_header_id" validate:"omitempty,uuid"`
	VehicleNo       string  `json:"vehicle_no"        validate:"required"`
	DriverName      string  `json:"driver_name"`
	DriverLicense   string  `json:"driver_license"`
	SealNo          string  `json:"seal_no"`
	Notes           string  `json:"notes"`
}

func (h *Handler) TruckCheckin(c *gin.Context) {
	var req TruckCheckinRequest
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

	var aptPtr, inbPtr *uuid.UUID
	if req.AppointmentID != nil {
		if id, err := uuid.Parse(*req.AppointmentID); err == nil {
			aptPtr = &id
		}
	}
	if req.InboundHeaderID != nil {
		if id, err := uuid.Parse(*req.InboundHeaderID); err == nil {
			inbPtr = &id
		}
	}

	out, err := h.truckCheckinUC.Execute(ctx, usecase.TruckCheckinInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		AppointmentID:   aptPtr,
		InboundHeaderID: inbPtr,
		VehicleNo:       req.VehicleNo,
		DriverName:      req.DriverName,
		DriverLicense:   req.DriverLicense,
		SealNo:          req.SealNo,
		Notes:           req.Notes,
		CheckedInBy:     &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "truck checked in", gin.H{
		"checkin_id": out.CheckinID,
		"checkin_no": out.CheckinNo,
	})
}

// ---- Truck Arrival (POST /api/v1/wms/truck/arrival) ---------------------

type TruckArrivalRequest struct {
	InboundHeaderID string  `json:"inbound_header_id" validate:"required,uuid"`
	CheckinID       *string `json:"checkin_id"         validate:"omitempty,uuid"`
	DockID          *string `json:"dock_id"            validate:"omitempty,uuid"`
}

func (h *Handler) TruckArrival(c *gin.Context) {
	var req TruckArrivalRequest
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

	inboundID, _ := uuid.Parse(req.InboundHeaderID)

	var checkinPtr, dockPtr *uuid.UUID
	if req.CheckinID != nil {
		if id, err := uuid.Parse(*req.CheckinID); err == nil {
			checkinPtr = &id
		}
	}
	if req.DockID != nil {
		if id, err := uuid.Parse(*req.DockID); err == nil {
			dockPtr = &id
		}
	}

	out, err := h.truckArrivalUC.Execute(ctx, usecase.TruckArrivalInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		CheckinID:       checkinPtr,
		DockID:          dockPtr,
		ArrivedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "truck arrival processed", gin.H{
		"inbound_id": out.InboundID,
		"status":     out.Status,
	})
}
