package http

import (
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// ---- Start Receiving (POST /api/v1/wms/inbounds/:id/receive) -------------

func (h *Handler) StartReceiving(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	err = h.startReceivingUC.Execute(ctx, usecase.StartReceivingInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		UserID:          &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "receiving started and tasks generated", nil)
}

// ---- Scan Receiving (POST /api/v1/wms/inbounds/:id/receive/scan) ---------

type ScanReceivingRequest struct {
	ReceivingID     string          `json:"receiving_id" validate:"required,uuid"`
	InboundDetailID string          `json:"inbound_detail_id" validate:"required,uuid"`
	ProductID       string          `json:"product_id" validate:"required,uuid"`
	SourceBinID     *string         `json:"source_bin_id" validate:"omitempty,uuid"`
	ReceivedQty     float64         `json:"received_qty" validate:"min=0"`
	DamagedQty      float64         `json:"damaged_qty" validate:"min=0"`
	RejectedQty     float64         `json:"rejected_qty" validate:"min=0"`
	BatchNo         string          `json:"batch_no"`
	SerialNo        string          `json:"serial_no"`
	ExpiryDate      *string         `json:"expiry_date"`
	FormVersionID   *string         `json:"form_version_id" validate:"omitempty,uuid"`
	FormData        json.RawMessage `json:"form_data"` // Dynamic schema-driven data
}

func (h *Handler) ScanReceiving(c *gin.Context) {
	var req ScanReceivingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	rcvID, _ := uuid.Parse(req.ReceivingID)
	inbDetID, _ := uuid.Parse(req.InboundDetailID)
	prodID, _ := uuid.Parse(req.ProductID)
	
	var srcBinID *uuid.UUID
	if req.SourceBinID != nil && *req.SourceBinID != "" {
		uid, _ := uuid.Parse(*req.SourceBinID)
		srcBinID = &uid
	}

	var formVerID *uuid.UUID
	if req.FormVersionID != nil && *req.FormVersionID != "" {
		uid, _ := uuid.Parse(*req.FormVersionID)
		formVerID = &uid
	}

	var expDate *time.Time
	if req.ExpiryDate != nil && *req.ExpiryDate != "" {
		t, err := time.Parse("2006-01-02", *req.ExpiryDate)
		if err == nil {
			expDate = &t
		}
	}

	err := h.scanReceivingUC.Execute(ctx, usecase.ScanReceivingInput{
		TenantID:        tenantID,
		ReceivingID:     rcvID,
		InboundDetailID: inbDetID,
		ProductID:       prodID,
		SourceBinID:     srcBinID,
		ReceivedQty:     req.ReceivedQty,
		DamagedQty:      req.DamagedQty,
		RejectedQty:     req.RejectedQty,
		BatchNo:         req.BatchNo,
		SerialNo:        req.SerialNo,
		ExpiryDate:      expDate,
		FormVersionID:   formVerID,
		FormData:        req.FormData,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "receiving scan recorded", nil)
}

// ---- Confirm Receiving (POST /api/v1/wms/inbounds/:id/receive/confirm) ---

type ConfirmReceivingRequest struct {
	ReceivingID string `json:"receiving_id" validate:"required,uuid"`
}

func (h *Handler) ConfirmReceiving(c *gin.Context) {
	var req ConfirmReceivingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))

	rcvID, _ := uuid.Parse(req.ReceivingID)

	err := h.confirmReceivingUC.Execute(ctx, usecase.ConfirmReceivingInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ReceivingID: rcvID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "receiving confirmed and ledger updated", nil)
}

// ---- Create Putaway Task (POST /api/v1/wms/putaway) --------------------

type CreatePutawayRequest struct {
	InboundHeaderID string `json:"inbound_header_id" validate:"required,uuid"`
	ReceivingID     string `json:"receiving_id" validate:"required,uuid"`
}

func (h *Handler) CreatePutaway(c *gin.Context) {
	var req CreatePutawayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	inboundID, _ := uuid.Parse(req.InboundHeaderID)
	rcvID, _ := uuid.Parse(req.ReceivingID)

	out, err := h.createPutawayUC.Execute(ctx, usecase.CreatePutawayInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		ReceivingID:     rcvID,
		CreatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "putaway task created", gin.H{
		"putaway_id": out.PutawayID,
		"putaway_no": out.PutawayNo,
	})
}

// ---- Confirm Putaway Task (POST /api/v1/wms/putaway/:id/confirm) -------

type ConfirmPutawayItemReq struct {
	PutawayDetailID string  `json:"putaway_detail_id" validate:"required,uuid"`
	TargetBinID     string  `json:"target_bin_id" validate:"required,uuid"`
	Qty             float64 `json:"qty" validate:"required,gt=0"`
}

type ConfirmPutawayRequest struct {
	InboundHeaderID string                  `json:"inbound_header_id" validate:"required,uuid"`
	Items           []ConfirmPutawayItemReq `json:"items" validate:"required,gt=0"`
}

func (h *Handler) ConfirmPutaway(c *gin.Context) {
	putawayID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ConfirmPutawayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	inboundID, _ := uuid.Parse(req.InboundHeaderID)

	var items []usecase.ConfirmPutawayItem
	for _, it := range req.Items {
		detailID, _ := uuid.Parse(it.PutawayDetailID)
		targetBinID, _ := uuid.Parse(it.TargetBinID)

		items = append(items, usecase.ConfirmPutawayItem{
			PutawayDetailID: detailID,
			TargetBinID:     targetBinID,
			Qty:             it.Qty,
		})
	}

	err = h.confirmPutawayUC.Execute(ctx, usecase.ConfirmPutawayInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		PutawayID:   putawayID,
		InboundID:   inboundID,
		Items:       items,
		ConfirmedBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "putaway task confirmed", nil)
}

// ---- List Receiving Tasks (GET /api/v1/wms/inbounds/:id/receiving-tasks) ---

func (h *Handler) ListReceivingTasks(c *gin.Context) {
	inboundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))

	tasks, err := h.listReceivingTasksUC.Execute(ctx, usecase.ListReceivingTasksInput{
		TenantID:        tenantID,
		InboundHeaderID: inboundID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "receiving tasks retrieved", tasks)
}
