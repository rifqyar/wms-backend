package http

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/tms/domain"
	"github.com/rifqyar/wms-backend/internal/tms/usecase"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	service *usecase.Service
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMw gin.HandlerFunc) {
	group := rg.Group("/tms")
	group.Use(authMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		group.GET("/carriers", h.ListCarriers)
		group.POST("/carriers", h.CreateCarrier)
		group.GET("/carriers/:carrierID/vehicles", h.ListVehicles)
		group.POST("/carriers/:carrierID/vehicles", h.CreateVehicle)
		group.GET("/carriers/:carrierID/drivers", h.ListDrivers)
		group.POST("/carriers/:carrierID/drivers", h.CreateDriver)
		group.GET("/appointments", h.ListAppointments)
		group.POST("/appointments", h.CreateAppointment)
	}
}

type createCarrierRequest struct {
	CarrierCode string `json:"carrier_code"`
	CarrierName string `json:"carrier_name"`
	ContactName string `json:"contact_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
}

type createVehicleRequest struct {
	PlateNo        string  `json:"plate_no"`
	VehicleType    string  `json:"vehicle_type"`
	CapacityWeight float64 `json:"capacity_weight"`
	CapacityVolume float64 `json:"capacity_volume"`
	Status         string  `json:"status"`
}

type createDriverRequest struct {
	DriverName string `json:"driver_name"`
	Phone      string `json:"phone"`
	LicenseNo  string `json:"license_no"`
	Status     string `json:"status"`
}

type createAppointmentRequest struct {
	AppointmentType    string  `json:"appointment_type"`
	CarrierID          string  `json:"carrier_id"`
	VehicleID          *string `json:"vehicle_id"`
	DriverID           *string `json:"driver_id"`
	TrailerNumber      string  `json:"trailer_number"`
	IsDropAndHook      bool    `json:"is_drop_and_hook"`
	InboundSealNumber  string  `json:"inbound_seal_number"`
	OutboundSealNumber string  `json:"outbound_seal_number"`
	ScheduledTime      string  `json:"scheduled_time"`
}

type carrierResponse struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	CarrierCode string    `json:"carrier_code"`
	CarrierName string    `json:"carrier_name"`
	ContactName string    `json:"contact_name"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type vehicleResponse struct {
	ID             uuid.UUID `json:"id"`
	CarrierID      uuid.UUID `json:"carrier_id"`
	PlateNo        string    `json:"plate_no"`
	VehicleType    string    `json:"vehicle_type"`
	CapacityWeight float64   `json:"capacity_weight"`
	CapacityVolume float64   `json:"capacity_volume"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type driverResponse struct {
	ID         uuid.UUID `json:"id"`
	CarrierID  uuid.UUID `json:"carrier_id"`
	DriverName string    `json:"driver_name"`
	Phone      string    `json:"phone"`
	LicenseNo  string    `json:"license_no"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type appointmentResponse struct {
	ID                 uuid.UUID  `json:"id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	WarehouseID        uuid.UUID  `json:"warehouse_id"`
	AppointmentNo      string     `json:"appointment_no"`
	AppointmentType    string     `json:"appointment_type"`
	CarrierID          uuid.UUID  `json:"carrier_id"`
	CarrierCode        string     `json:"carrier_code,omitempty"`
	CarrierName        string     `json:"carrier_name,omitempty"`
	VehicleID          *uuid.UUID `json:"vehicle_id,omitempty"`
	PlateNo            string     `json:"plate_no,omitempty"`
	DriverID           *uuid.UUID `json:"driver_id,omitempty"`
	DriverName         string     `json:"driver_name,omitempty"`
	TrailerNumber      string     `json:"trailer_number"`
	IsDropAndHook      bool       `json:"is_drop_and_hook"`
	InboundSealNumber  string     `json:"inbound_seal_number,omitempty"`
	OutboundSealNumber string     `json:"outbound_seal_number,omitempty"`
	ScheduledTime      time.Time  `json:"scheduled_time"`
	Status             string     `json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
}

func (h *Handler) CreateCarrier(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	var req createCarrierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid carrier payload").WithCause(err))
		return
	}
	carrier, err := h.service.CreateCarrier(ctx, usecase.CreateCarrierInput{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		CarrierCode: req.CarrierCode,
		CarrierName: req.CarrierName,
		ContactName: req.ContactName,
		Phone:       req.Phone,
		Email:       req.Email,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Carrier created successfully", toCarrierResponse(*carrier))
}

func (h *Handler) ListCarriers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.service.ListCarriers(ctx, uuid.UUID(shared.MustTenantID(ctx)), c.Query("search"), page.Limit, page.Offset())
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]carrierResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCarrierResponse(row))
	}
	response.Paginated(c, "Carriers retrieved successfully", out, pagination.NewMeta(page, total))
}

func (h *Handler) CreateVehicle(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	carrierID, ok := parseUUIDParam(c, "carrierID")
	if !ok {
		return
	}
	var req createVehicleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid vehicle payload").WithCause(err))
		return
	}
	vehicle, err := h.service.CreateVehicle(ctx, usecase.CreateVehicleInput{
		TenantID:       uuid.UUID(shared.MustTenantID(ctx)),
		CarrierID:      carrierID,
		PlateNo:        req.PlateNo,
		VehicleType:    req.VehicleType,
		CapacityWeight: req.CapacityWeight,
		CapacityVolume: req.CapacityVolume,
		Status:         req.Status,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Vehicle created successfully", toVehicleResponse(*vehicle))
}

func (h *Handler) ListVehicles(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	carrierID, ok := parseUUIDParam(c, "carrierID")
	if !ok {
		return
	}
	rows, err := h.service.ListVehicles(ctx, uuid.UUID(shared.MustTenantID(ctx)), carrierID)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]vehicleResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVehicleResponse(row))
	}
	response.OK(c, "Vehicles retrieved successfully", out)
}

func (h *Handler) CreateDriver(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	carrierID, ok := parseUUIDParam(c, "carrierID")
	if !ok {
		return
	}
	var req createDriverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid driver payload").WithCause(err))
		return
	}
	driver, err := h.service.CreateDriver(ctx, usecase.CreateDriverInput{
		TenantID:   uuid.UUID(shared.MustTenantID(ctx)),
		CarrierID:  carrierID,
		DriverName: req.DriverName,
		Phone:      req.Phone,
		LicenseNo:  req.LicenseNo,
		Status:     req.Status,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Driver created successfully", toDriverResponse(*driver))
}

func (h *Handler) ListDrivers(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	carrierID, ok := parseUUIDParam(c, "carrierID")
	if !ok {
		return
	}
	rows, err := h.service.ListDrivers(ctx, uuid.UUID(shared.MustTenantID(ctx)), carrierID)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]driverResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDriverResponse(row))
	}
	response.OK(c, "Drivers retrieved successfully", out)
}

func (h *Handler) CreateAppointment(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req createAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid appointment payload").WithCause(err))
		return
	}
	carrierID, err := uuid.Parse(strings.TrimSpace(req.CarrierID))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("carrier_id must be a valid UUID"))
		return
	}
	scheduledTime, err := time.Parse(time.RFC3339, req.ScheduledTime)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("scheduled_time must be RFC3339"))
		return
	}
	vehicleID, err := optionalUUID(req.VehicleID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("vehicle_id must be a valid UUID"))
		return
	}
	driverID, err := optionalUUID(req.DriverID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("driver_id must be a valid UUID"))
		return
	}
	appointment, err := h.service.CreateAppointment(ctx, usecase.CreateAppointmentInput{
		TenantID:           uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID:        warehouseID,
		AppointmentType:    req.AppointmentType,
		CarrierID:          carrierID,
		VehicleID:          vehicleID,
		DriverID:           driverID,
		TrailerNumber:      req.TrailerNumber,
		IsDropAndHook:      req.IsDropAndHook,
		InboundSealNumber:  req.InboundSealNumber,
		OutboundSealNumber: req.OutboundSealNumber,
		ScheduledTime:      scheduledTime,
		CreatedBy:          nil,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Appointment created successfully", toAppointmentResponse(*appointment))
}

func (h *Handler) ListAppointments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	page := pagination.FromGin(c)
	rows, total, err := h.service.ListAppointments(
		ctx,
		uuid.UUID(shared.MustTenantID(ctx)),
		warehouseID,
		c.Query("status"),
		c.Query("appointment_type"),
		page.Limit,
		page.Offset(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]appointmentResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAppointmentResponse(row))
	}
	response.Paginated(c, "Appointments retrieved successfully", out, pagination.NewMeta(page, total))
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest(name+" must be a valid UUID"))
		return uuid.Nil, false
	}
	return id, true
}

func optionalUUID(raw *string) (*uuid.UUID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func toCarrierResponse(row domain.Carrier) carrierResponse {
	return carrierResponse{
		ID:          row.ID,
		TenantID:    row.TenantID,
		CarrierCode: row.CarrierCode,
		CarrierName: row.CarrierName,
		ContactName: row.ContactName,
		Phone:       row.Phone,
		Email:       row.Email,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
	}
}

func toVehicleResponse(row domain.Vehicle) vehicleResponse {
	return vehicleResponse{
		ID:             row.ID,
		CarrierID:      row.CarrierID,
		PlateNo:        row.PlateNo,
		VehicleType:    row.VehicleType,
		CapacityWeight: row.CapacityWeight,
		CapacityVolume: row.CapacityVolume,
		Status:         row.Status,
		CreatedAt:      row.CreatedAt,
	}
}

func toDriverResponse(row domain.Driver) driverResponse {
	return driverResponse{
		ID:         row.ID,
		CarrierID:  row.CarrierID,
		DriverName: row.DriverName,
		Phone:      row.Phone,
		LicenseNo:  row.LicenseNo,
		Status:     row.Status,
		CreatedAt:  row.CreatedAt,
	}
}

func toAppointmentResponse(row domain.Appointment) appointmentResponse {
	dto := appointmentResponse{
		ID:                 row.ID,
		TenantID:           row.TenantID,
		WarehouseID:        row.WarehouseID,
		AppointmentNo:      row.AppointmentNo,
		AppointmentType:    row.AppointmentType,
		CarrierID:          row.CarrierID,
		VehicleID:          row.VehicleID,
		DriverID:           row.DriverID,
		TrailerNumber:      row.TrailerNumber,
		IsDropAndHook:      row.IsDropAndHook,
		InboundSealNumber:  row.InboundSealNumber,
		OutboundSealNumber: row.OutboundSealNumber,
		ScheduledTime:      row.ScheduledTime,
		Status:             row.Status,
		CreatedAt:          row.CreatedAt,
	}
	if row.Carrier != nil {
		dto.CarrierCode = row.Carrier.CarrierCode
		dto.CarrierName = row.Carrier.CarrierName
	}
	if row.Vehicle != nil {
		dto.PlateNo = row.Vehicle.PlateNo
	}
	if row.Driver != nil {
		dto.DriverName = row.Driver.DriverName
	}
	return dto
}
