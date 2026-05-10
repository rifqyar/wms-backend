package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/usecase"
	"github.com/rifqyar/wms-backend/pkg/response"
)

// ---- Create Receiving Task (POST /api/v1/wms/receiving) ----------------

type CreateReceivingRequest struct {
	InboundHeaderID string `json:"inbound_header_id" validate:"required,uuid"`
}

func (h *Handler) CreateReceiving(c *gin.Context) {
	var req CreateReceivingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	inboundID, _ := uuid.Parse(req.InboundHeaderID)

	out, err := h.createReceivingUC.Execute(ctx, usecase.CreateReceivingInput{
		TenantID:        tenantID,
		WarehouseID:     warehouseID,
		InboundHeaderID: inboundID,
		CreatedBy:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "receiving task created", gin.H{
		"receiving_id": out.ReceivingID,
		"receiving_no": out.ReceivingNo,
	})
}

// ---- Confirm Receiving Task (POST /api/v1/wms/receiving/:id/confirm) ---

type ConfirmReceivingItemReq struct {
	ReceivingDetailID string  `json:"receiving_detail_id" validate:"required,uuid"`
	ReceivedQty       float64 `json:"received_qty" validate:"min=0"`
	DamagedQty        float64 `json:"damaged_qty" validate:"min=0"`
	RejectedQty       float64 `json:"rejected_qty" validate:"min=0"`
	BatchNo           string  `json:"batch_no"`
	SerialNo          string  `json:"serial_no"`
	ExpiryDate        *string `json:"expiry_date"`
	DockBinID         string  `json:"dock_bin_id" validate:"required,uuid"`
}

type ConfirmReceivingRequest struct {
	Items []ConfirmReceivingItemReq `json:"items" validate:"required,gt=0"`
}

func (h *Handler) ConfirmReceiving(c *gin.Context) {
	receivingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	var req ConfirmReceivingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	warehouseID := uuid.UUID(shared.WarehouseIDFrom(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	var items []usecase.ConfirmReceivingItem
	for _, it := range req.Items {
		detailID, _ := uuid.Parse(it.ReceivingDetailID)
		dockBinID, _ := uuid.Parse(it.DockBinID)
		
		var expDate *time.Time
		if it.ExpiryDate != nil && *it.ExpiryDate != "" {
			t, err := time.Parse("2006-01-02", *it.ExpiryDate)
			if err == nil {
				expDate = &t
			}
		}

		items = append(items, usecase.ConfirmReceivingItem{
			ReceivingDetailID: detailID,
			ReceivedQty:       it.ReceivedQty,
			DamagedQty:        it.DamagedQty,
			RejectedQty:       it.RejectedQty,
			BatchNo:           it.BatchNo,
			SerialNo:          it.SerialNo,
			ExpiryDate:        expDate,
			DockBinID:         dockBinID,
		})
	}

	err = h.confirmReceivingUC.Execute(ctx, usecase.ConfirmReceivingInput{
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		ReceivingID: receivingID,
		Items:       items,
		ConfirmedBy: &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "receiving task confirmed", nil)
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
