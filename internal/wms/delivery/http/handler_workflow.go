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
	"github.com/rifqyar/wms-backend/pkg/validator"
)

// ---- Approval DTOs ---------------------------------------------------------

type RequestApprovalRequest struct {
	OutboundHeaderID string `json:"outbound_header_id" validate:"required,uuid"`
	ApprovalType     int16  `json:"approval_type"         validate:"required"`
	Remarks          string `json:"remarks,omitempty"`
}

func (h *Handler) RequestApproval(c *gin.Context) {
	var req RequestApprovalRequest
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

	var remarks *string
	if req.Remarks != "" {
		remarks = &req.Remarks
	}

	out, err := h.requestApprovalUC.Execute(ctx, usecase.RequestApprovalInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: outboundHeaderID,
		ApprovalType:     req.ApprovalType,
		Remarks:          remarks,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "approval requested", out)
}

type ResolveApprovalRequest struct {
	Remarks string `json:"remarks,omitempty"`
}

func (h *Handler) ApproveOutbound(c *gin.Context) {
	approvalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ResolveApprovalRequest
	_ = c.ShouldBindJSON(&req)

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var remarks *string
	if req.Remarks != "" {
		remarks = &req.Remarks
	}

	out, err := h.approveOutboundUC.Execute(ctx, usecase.ApproveOutboundInput{
		TenantID:   tenantID,
		ApprovalID: approvalID,
		Remarks:    remarks,
		UserID:     userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "approval approved", out)
}

func (h *Handler) RejectOutbound(c *gin.Context) {
	approvalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	type RejectRequest struct {
		Reason string `json:"reason" validate:"required"`
	}
	var req RejectRequest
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
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.rejectOutboundUC.Execute(ctx, usecase.RejectOutboundInput{
		TenantID:   tenantID,
		ApprovalID: approvalID,
		Reason:     req.Reason,
		UserID:     userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "approval rejected", out)
}

func (h *Handler) ListApprovals(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var outboundHeaderID *uuid.UUID
	if s := c.Query("outbound_header_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			outboundHeaderID = &id
		}
	}
	var statusPtr *domain.OutboundApprovalStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.OutboundApprovalStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listApprovalsUC.Execute(ctx, usecase.ListApprovalsInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		OutboundHeaderID: outboundHeaderID,
		Status:           statusPtr,
		Limit:            page.Limit,
		Offset:           page.Offset(),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "approvals retrieved", out.Approvals, pagination.NewMeta(page, out.Total))
}

// ---- Exception DTOs -------------------------------------------------------

type RecordExceptionRequest struct {
	ExceptionType    int16    `json:"exception_type"    validate:"required"`
	SourceType       int16    `json:"source_type"      validate:"required"`
	SourceID         string   `json:"source_id"         validate:"required,uuid"`
	OutboundHeaderID *string  `json:"outbound_header_id,omitempty" validate:"omitempty,uuid"`
	ProductID        *string  `json:"product_id,omitempty"    validate:"omitempty,uuid"`
	ProductCode      *string  `json:"product_code,omitempty"`
	BinID            *string  `json:"bin_id,omitempty"        validate:"omitempty,uuid"`
	ExpectedQty      *float64 `json:"expected_qty,omitempty"`
	ActualQty        float64  `json:"actual_qty"`
	Remarks          string   `json:"remarks,omitempty"`
}

func (h *Handler) RecordException(c *gin.Context) {
	var req RecordExceptionRequest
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

	sourceID, _ := uuid.Parse(req.SourceID)

	var outboundHeaderID *uuid.UUID
	if req.OutboundHeaderID != nil && *req.OutboundHeaderID != "" {
		id, _ := uuid.Parse(*req.OutboundHeaderID)
		outboundHeaderID = &id
	}
	var productID *uuid.UUID
	if req.ProductID != nil && *req.ProductID != "" {
		id, _ := uuid.Parse(*req.ProductID)
		productID = &id
	}
	var binID *uuid.UUID
	if req.BinID != nil && *req.BinID != "" {
		id, _ := uuid.Parse(*req.BinID)
		binID = &id
	}

	var remarks *string
	if req.Remarks != "" {
		remarks = &req.Remarks
	}

	out, err := h.recordExceptionUC.Execute(ctx, usecase.RecordExceptionInput{
		TenantID:         tenantID,
		WarehouseID:      warehouseID,
		ExceptionType:    req.ExceptionType,
		SourceType:       req.SourceType,
		SourceID:         sourceID,
		OutboundHeaderID: outboundHeaderID,
		ProductID:        productID,
		ProductCode:      req.ProductCode,
		BinID:            binID,
		ExpectedQty:      req.ExpectedQty,
		ActualQty:        req.ActualQty,
		Remarks:          remarks,
		UserID:           userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "exception recorded", out)
}

func (h *Handler) ResolveException(c *gin.Context) {
	exceptionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	type ResolveRequest struct {
		Resolution string `json:"resolution" validate:"required"`
	}
	var req ResolveRequest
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
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	out, err := h.resolveExceptionUC.Execute(ctx, usecase.ResolveExceptionInput{
		TenantID:    tenantID,
		ExceptionID: exceptionID,
		Resolution:  req.Resolution,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "exception resolved", out)
}

func (h *Handler) ListExceptions(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)

	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	var statusPtr *domain.OutboundExceptionStatus
	if s := c.Query("status"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			status := domain.OutboundExceptionStatus(parsed)
			statusPtr = &status
		}
	}

	out, err := h.listExceptionsUC.Execute(ctx, usecase.ListExceptionsInput{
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
	response.Paginated(c, "exceptions retrieved", out.Exceptions, pagination.NewMeta(page, out.Total))
}

// ---- Shipping Label DTOs --------------------------------------------------

type GenerateShippingLabelRequest struct {
	ShipmentID  string  `json:"shipment_id"  validate:"required,uuid"`
	LabelType   int16   `json:"label_type"`
	CarrierCode *string `json:"carrier_code,omitempty"`
	TrackingNo  *string `json:"tracking_no,omitempty"`
	LabelFormat string  `json:"label_format,omitempty"`
}

func (h *Handler) GenerateShippingLabel(c *gin.Context) {
	var req GenerateShippingLabelRequest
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
	shipmentID, _ := uuid.Parse(req.ShipmentID)

	out, err := h.generateShippingLabelUC.Execute(ctx, usecase.GenerateShippingLabelInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ShipmentID:  shipmentID,
		LabelType:   req.LabelType,
		CarrierCode: req.CarrierCode,
		TrackingNo:  req.TrackingNo,
		LabelFormat: req.LabelFormat,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "shipping label generated", out)
}

type GenerateShipmentLabelRequest struct {
	LabelType   int16   `json:"label_type"`
	CarrierCode *string `json:"carrier_code,omitempty"`
	TrackingNo  *string `json:"tracking_no,omitempty"`
	LabelFormat string  `json:"label_format,omitempty"`
}

func (h *Handler) GenerateShipmentLabel(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req GenerateShipmentLabelRequest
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

	out, err := h.generateShippingLabelUC.Execute(ctx, usecase.GenerateShippingLabelInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ShipmentID:  shipmentID,
		LabelType:   req.LabelType,
		CarrierCode: req.CarrierCode,
		TrackingNo:  req.TrackingNo,
		LabelFormat: req.LabelFormat,
		UserID:      userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "shipping label generated", out)
}

func (h *Handler) GetShippingLabels(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("shipmentId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.getShippingLabelsUC.Execute(ctx, usecase.GetShippingLabelsInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ShipmentID:  shipmentID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipping labels retrieved", out)
}

func (h *Handler) GetShipmentLabel(c *gin.Context) {
	shipmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	out, err := h.getShippingLabelsUC.Execute(ctx, usecase.GetShippingLabelsInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ShipmentID:  shipmentID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "shipping labels retrieved", out)
}
