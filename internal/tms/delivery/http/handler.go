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
	"github.com/rifqyar/wms-backend/pkg/rbac"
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
		group.GET("/carriers", middleware.RequireAnyPermission(rbac.PermissionCarrierManage, rbac.PermissionYardView, rbac.PermissionAppointmentManage), h.ListCarriers)
		group.POST("/carriers", middleware.RequirePermission(rbac.PermissionCarrierManage), h.CreateCarrier)
		group.GET("/carriers/:carrierID/vehicles", middleware.RequireAnyPermission(rbac.PermissionCarrierManage, rbac.PermissionYardView, rbac.PermissionAppointmentManage), h.ListVehicles)
		group.POST("/carriers/:carrierID/vehicles", middleware.RequirePermission(rbac.PermissionCarrierManage), h.CreateVehicle)
		group.GET("/carriers/:carrierID/drivers", middleware.RequireAnyPermission(rbac.PermissionCarrierManage, rbac.PermissionYardView, rbac.PermissionAppointmentManage), h.ListDrivers)
		group.POST("/carriers/:carrierID/drivers", middleware.RequirePermission(rbac.PermissionCarrierManage), h.CreateDriver)
		group.GET("/appointments", middleware.RequireAnyPermission(rbac.PermissionYardView, rbac.PermissionAppointmentManage), h.ListAppointments)
		group.POST("/appointments", middleware.RequirePermission(rbac.PermissionAppointmentManage), h.CreateAppointment)
		group.GET("/yard-slots", middleware.RequirePermission(rbac.PermissionYardView), h.ListYardSlots)
		group.POST("/yard-slots", middleware.RequirePermission(rbac.PermissionYardManage), h.CreateYardSlot)
		group.GET("/dock-doors", middleware.RequirePermission(rbac.PermissionDockView), h.ListDockDoors)
		group.POST("/dock-doors", middleware.RequirePermission(rbac.PermissionYardManage), h.CreateDockDoor)
		group.GET("/yard-movements", middleware.RequirePermission(rbac.PermissionYardView), h.ListYardMovements)
		group.GET("/yard-control-tower", middleware.RequirePermission(rbac.PermissionYardView), h.GetYardControlTower)
		group.GET("/dock-control-tower", middleware.RequirePermission(rbac.PermissionDockView), h.GetDockControlTower)
		group.POST("/analytics/refresh", middleware.RequirePermission(rbac.PermissionYardView), h.RefreshYardAnalytics)
		group.POST("/gate/check-in", middleware.RequirePermission(rbac.PermissionYardCheckIn), h.GateCheckIn)
		group.POST("/gate/check-out", middleware.RequirePermission(rbac.PermissionYardCheckOut), h.GateCheckOut)
		group.POST("/dock/assign", middleware.RequirePermission(rbac.PermissionDockAssign), h.AssignDock)
		group.POST("/dock/loading/start", middleware.RequirePermission(rbac.PermissionDockExecute), h.StartLoading)
		group.POST("/dock/loading/complete", middleware.RequirePermission(rbac.PermissionDockExecute), h.CompleteLoading)
		group.POST("/dock/unloading/start", middleware.RequirePermission(rbac.PermissionDockExecute), h.StartUnloading)
		group.POST("/dock/unloading/complete", middleware.RequirePermission(rbac.PermissionDockExecute), h.CompleteUnloading)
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

type createYardSlotRequest struct {
	SlotCode string `json:"slot_code"`
	SlotType string `json:"slot_type"`
	Status   string `json:"status"`
}

type createDockDoorRequest struct {
	DockCode string `json:"dock_code"`
	DockType string `json:"dock_type"`
	Status   string `json:"status"`
}

type gateCheckInRequest struct {
	AppointmentID     string  `json:"appointment_id"`
	YardSlotID        *string `json:"yard_slot_id"`
	InboundSealNumber string  `json:"inbound_seal_number"`
	CheckinTime       string  `json:"checkin_time"`
}

type gateCheckOutRequest struct {
	MovementID     string `json:"movement_id"`
	ReleaseTrailer bool   `json:"release_trailer"`
	CheckoutTime   string `json:"checkout_time"`
}

type assignDockRequest struct {
	MovementID string  `json:"movement_id"`
	DockID     *string `json:"dock_id"`
	AssignedAt string  `json:"assigned_at"`
}

type startDockExecutionRequest struct {
	MovementID                string `json:"movement_id"`
	VerifiedInboundSealNumber string `json:"verified_inbound_seal_number"`
	StartedAt                 string `json:"started_at"`
}

type completeDockExecutionRequest struct {
	MovementID                string `json:"movement_id"`
	VerifiedInboundSealNumber string `json:"verified_inbound_seal_number"`
	OutboundSealNumber        string `json:"outbound_seal_number"`
	CompletedAt               string `json:"completed_at"`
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

type yardSlotResponse struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	WarehouseID uuid.UUID `json:"warehouse_id"`
	SlotCode    string    `json:"slot_code"`
	SlotType    string    `json:"slot_type"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type dockDoorResponse struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	WarehouseID uuid.UUID `json:"warehouse_id"`
	DockCode    string    `json:"dock_code"`
	DockType    string    `json:"dock_type"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type yardMovementResponse struct {
	ID                 uuid.UUID  `json:"id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	WarehouseID        uuid.UUID  `json:"warehouse_id"`
	AppointmentID      uuid.UUID  `json:"appointment_id"`
	AppointmentNo      string     `json:"appointment_no,omitempty"`
	AppointmentType    string     `json:"appointment_type,omitempty"`
	YardSlotID         *uuid.UUID `json:"yard_slot_id,omitempty"`
	SlotCode           string     `json:"slot_code,omitempty"`
	DockID             *uuid.UUID `json:"dock_id,omitempty"`
	DockCode           string     `json:"dock_code,omitempty"`
	TrailerNumber      string     `json:"trailer_number"`
	IsDropAndHook      bool       `json:"is_drop_and_hook"`
	InboundSealNumber  string     `json:"inbound_seal_number,omitempty"`
	OutboundSealNumber string     `json:"outbound_seal_number,omitempty"`
	CheckinTime        *time.Time `json:"checkin_time,omitempty"`
	DockArrivalTime    *time.Time `json:"dock_arrival_time,omitempty"`
	LoadingStartTime   *time.Time `json:"loading_start_time,omitempty"`
	LoadingEndTime     *time.Time `json:"loading_end_time,omitempty"`
	CheckoutTime       *time.Time `json:"checkout_time,omitempty"`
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

func (h *Handler) CreateYardSlot(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req createYardSlotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid yard slot payload").WithCause(err))
		return
	}
	slot, err := h.service.CreateYardSlot(ctx, usecase.CreateYardSlotInput{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID: warehouseID,
		SlotCode:    req.SlotCode,
		SlotType:    req.SlotType,
		Status:      req.Status,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Yard slot created successfully", toYardSlotResponse(*slot))
}

func (h *Handler) ListYardSlots(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	page := pagination.FromGin(c)
	rows, total, err := h.service.ListYardSlots(
		ctx,
		uuid.UUID(shared.MustTenantID(ctx)),
		warehouseID,
		c.Query("status"),
		c.Query("slot_type"),
		page.Limit,
		page.Offset(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]yardSlotResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toYardSlotResponse(row))
	}
	response.Paginated(c, "Yard slots retrieved successfully", out, pagination.NewMeta(page, total))
}

func (h *Handler) CreateDockDoor(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req createDockDoorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid dock door payload").WithCause(err))
		return
	}
	dock, err := h.service.CreateDockDoor(ctx, usecase.CreateDockDoorInput{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID: warehouseID,
		DockCode:    req.DockCode,
		DockType:    req.DockType,
		Status:      req.Status,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Dock door created successfully", toDockDoorResponse(*dock))
}

func (h *Handler) ListDockDoors(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	page := pagination.FromGin(c)
	rows, total, err := h.service.ListDockDoors(
		ctx,
		uuid.UUID(shared.MustTenantID(ctx)),
		warehouseID,
		c.Query("status"),
		c.Query("dock_type"),
		page.Limit,
		page.Offset(),
	)
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]dockDoorResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDockDoorResponse(row))
	}
	response.Paginated(c, "Dock doors retrieved successfully", out, pagination.NewMeta(page, total))
}

func (h *Handler) GateCheckIn(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req gateCheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid check-in payload").WithCause(err))
		return
	}
	appointmentID, err := uuid.Parse(strings.TrimSpace(req.AppointmentID))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("appointment_id must be a valid UUID"))
		return
	}
	yardSlotID, err := optionalUUID(req.YardSlotID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("yard_slot_id must be a valid UUID"))
		return
	}
	checkinTime, err := optionalTime(req.CheckinTime)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("checkin_time must be RFC3339"))
		return
	}
	movement, err := h.service.GateCheckIn(ctx, usecase.GateCheckInInput{
		TenantID:          uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID:       warehouseID,
		AppointmentID:     appointmentID,
		YardSlotID:        yardSlotID,
		InboundSealNumber: req.InboundSealNumber,
		CheckedInAt:       checkinTime,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Truck checked in successfully", toYardMovementResponse(*movement))
}

func (h *Handler) GateCheckOut(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req gateCheckOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid check-out payload").WithCause(err))
		return
	}
	movementID, err := uuid.Parse(strings.TrimSpace(req.MovementID))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("movement_id must be a valid UUID"))
		return
	}
	checkoutTime, err := optionalTime(req.CheckoutTime)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("checkout_time must be RFC3339"))
		return
	}
	movement, err := h.service.GateCheckOut(ctx, usecase.GateCheckOutInput{
		TenantID:       uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID:    warehouseID,
		MovementID:     movementID,
		ReleaseTrailer: req.ReleaseTrailer,
		CheckedOutAt:   checkoutTime,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Truck checked out successfully", toYardMovementResponse(*movement))
}

func (h *Handler) ListYardMovements(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	page := pagination.FromGin(c)
	rows, total, err := h.service.ListYardMovements(ctx, uuid.UUID(shared.MustTenantID(ctx)), warehouseID, c.Query("status"), page.Limit, page.Offset())
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]yardMovementResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toYardMovementResponse(row))
	}
	response.Paginated(c, "Yard movements retrieved successfully", out, pagination.NewMeta(page, total))
}

func (h *Handler) GetYardControlTower(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	data, err := h.service.GetYardControlTower(ctx, uuid.UUID(shared.MustTenantID(ctx)), warehouseID)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=30")
	response.OK(c, "Yard control tower retrieved successfully", data)
}

func (h *Handler) GetDockControlTower(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	data, err := h.service.GetDockControlTower(ctx, uuid.UUID(shared.MustTenantID(ctx)), warehouseID)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=30")
	response.OK(c, "Dock control tower retrieved successfully", data)
}

func (h *Handler) RefreshYardAnalytics(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	if err := h.service.RefreshYardAnalytics(ctx, uuid.UUID(shared.MustTenantID(ctx)), warehouseID); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Yard analytics refreshed successfully", gin.H{"warehouse_id": warehouseID})
}

func (h *Handler) AssignDock(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req assignDockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid dock assignment payload").WithCause(err))
		return
	}
	movementID, err := uuid.Parse(strings.TrimSpace(req.MovementID))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("movement_id must be a valid UUID"))
		return
	}
	dockID, err := optionalUUID(req.DockID)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("dock_id must be a valid UUID"))
		return
	}
	assignedAt, err := optionalTime(req.AssignedAt)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("assigned_at must be RFC3339"))
		return
	}
	movement, err := h.service.AssignDock(ctx, usecase.AssignDockInput{
		TenantID:    uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID: warehouseID,
		MovementID:  movementID,
		DockID:      dockID,
		AssignedAt:  assignedAt,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Dock assigned successfully", toYardMovementResponse(*movement))
}

func (h *Handler) StartLoading(c *gin.Context) {
	h.startDockExecution(c, true)
}

func (h *Handler) CompleteLoading(c *gin.Context) {
	h.completeDockExecution(c, true)
}

func (h *Handler) StartUnloading(c *gin.Context) {
	h.startDockExecution(c, false)
}

func (h *Handler) CompleteUnloading(c *gin.Context) {
	h.completeDockExecution(c, false)
}

func (h *Handler) startDockExecution(c *gin.Context, loading bool) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req startDockExecutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid dock execution payload").WithCause(err))
		return
	}
	movementID, err := uuid.Parse(strings.TrimSpace(req.MovementID))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("movement_id must be a valid UUID"))
		return
	}
	startedAt, err := optionalTime(req.StartedAt)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("started_at must be RFC3339"))
		return
	}
	input := usecase.StartDockExecutionInput{
		TenantID:                  uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID:               warehouseID,
		MovementID:                movementID,
		VerifiedInboundSealNumber: req.VerifiedInboundSealNumber,
		StartedAt:                 startedAt,
	}
	var movement *domain.YardMovement
	if loading {
		movement, err = h.service.StartLoading(ctx, input)
	} else {
		movement, err = h.service.StartUnloading(ctx, input)
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	message := "Unloading started successfully"
	if loading {
		message = "Loading started successfully"
	}
	response.OK(c, message, toYardMovementResponse(*movement))
}

func (h *Handler) completeDockExecution(c *gin.Context, loading bool) {
	ctx := shared.ContextFromGin(c)
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	if warehouseID == uuid.Nil {
		response.Error(c, apperr.ErrBadRequest("warehouse scope is required"))
		return
	}
	var req completeDockExecutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid dock execution payload").WithCause(err))
		return
	}
	movementID, err := uuid.Parse(strings.TrimSpace(req.MovementID))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("movement_id must be a valid UUID"))
		return
	}
	completedAt, err := optionalTime(req.CompletedAt)
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("completed_at must be RFC3339"))
		return
	}
	input := usecase.CompleteDockExecutionInput{
		TenantID:                  uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID:               warehouseID,
		MovementID:                movementID,
		VerifiedInboundSealNumber: req.VerifiedInboundSealNumber,
		OutboundSealNumber:        req.OutboundSealNumber,
		CompletedAt:               completedAt,
	}
	var movement *domain.YardMovement
	if loading {
		movement, err = h.service.CompleteLoading(ctx, input)
	} else {
		movement, err = h.service.CompleteUnloading(ctx, input)
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	message := "Unloading completed successfully"
	if loading {
		message = "Loading completed successfully"
	}
	response.OK(c, message, toYardMovementResponse(*movement))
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

func optionalTime(raw string) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, strings.TrimSpace(raw))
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

func toYardSlotResponse(row domain.YardSlot) yardSlotResponse {
	return yardSlotResponse{
		ID:          row.ID,
		TenantID:    row.TenantID,
		WarehouseID: row.WarehouseID,
		SlotCode:    row.SlotCode,
		SlotType:    row.SlotType,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt,
	}
}

func toDockDoorResponse(row domain.DockDoor) dockDoorResponse {
	return dockDoorResponse{
		ID:          row.ID,
		TenantID:    row.TenantID,
		WarehouseID: row.WarehouseID,
		DockCode:    row.DockCode,
		DockType:    row.DockType,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt,
	}
}

func toYardMovementResponse(row domain.YardMovement) yardMovementResponse {
	dto := yardMovementResponse{
		ID:                 row.ID,
		TenantID:           row.TenantID,
		WarehouseID:        row.WarehouseID,
		AppointmentID:      row.AppointmentID,
		YardSlotID:         row.YardSlotID,
		DockID:             row.DockID,
		TrailerNumber:      row.TrailerNumber,
		IsDropAndHook:      row.IsDropAndHook,
		InboundSealNumber:  row.InboundSealNumber,
		OutboundSealNumber: row.OutboundSealNumber,
		CheckinTime:        row.CheckinTime,
		DockArrivalTime:    row.DockArrivalTime,
		LoadingStartTime:   row.LoadingStartTime,
		LoadingEndTime:     row.LoadingEndTime,
		CheckoutTime:       row.CheckoutTime,
		Status:             row.Status,
		CreatedAt:          row.CreatedAt,
	}
	if row.Appointment != nil {
		dto.AppointmentNo = row.Appointment.AppointmentNo
		dto.AppointmentType = row.Appointment.AppointmentType
	}
	if row.YardSlot != nil {
		dto.SlotCode = row.YardSlot.SlotCode
	}
	if row.DockDoor != nil {
		dto.DockCode = row.DockDoor.DockCode
	}
	return dto
}
