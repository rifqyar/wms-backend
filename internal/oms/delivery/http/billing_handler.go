package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/response"
	"github.com/rifqyar/wms-backend/pkg/validator"
)

type GenerateARInvoiceRequest struct {
	OrderNo      string `json:"order_no" validate:"required_without_all=SalesOrderID ShipmentID"`
	SalesOrderID string `json:"sales_order_id" validate:"omitempty,uuid"`
	ShipmentID   string `json:"shipment_id" validate:"omitempty,uuid"`
}

type InvoiceActionRequest struct {
	Reason string `json:"reason" validate:"omitempty"`
}

type EditARInvoiceLineRequest struct {
	ID             string  `json:"id" validate:"required,uuid"`
	InvoicedQty    float64 `json:"invoiced_qty" validate:"min=0"`
	UnitPrice      float64 `json:"unit_price" validate:"min=0"`
	DiscountAmount float64 `json:"discount_amount" validate:"min=0"`
	TaxAmount      float64 `json:"tax_amount" validate:"min=0"`
}

type EditARInvoiceRequest struct {
	DueAt        *time.Time                 `json:"due_at"`
	PaymentTerms *string                    `json:"payment_terms"`
	Notes        *string                    `json:"notes"`
	Lines        []EditARInvoiceLineRequest `json:"lines" validate:"required,min=1,dive"`
}

type CreateVendorBillLineRequest struct {
	POLineNo         int     `json:"po_line_no" validate:"required,min=1"`
	ProductCode      string  `json:"product_code" validate:"omitempty"`
	InvoiceQty       float64 `json:"invoice_qty" validate:"required,positive_qty"`
	InvoiceUnitPrice float64 `json:"invoice_unit_price" validate:"required,min=0"`
	DiscountAmount   float64 `json:"discount_amount" validate:"omitempty,min=0"`
	TaxAmount        float64 `json:"tax_amount" validate:"omitempty,min=0"`
}

type CreateVendorBillRequest struct {
	PONo              string                        `json:"po_no" validate:"required_without=PurchaseOrderID"`
	PurchaseOrderID   string                        `json:"purchase_order_id" validate:"omitempty,uuid"`
	InboundNo         string                        `json:"inbound_no" validate:"omitempty"`
	InboundID         string                        `json:"inbound_id" validate:"omitempty,uuid"`
	SupplierInvoiceNo string                        `json:"supplier_invoice_no" validate:"required"`
	CurrencyCode      string                        `json:"currency_code" validate:"omitempty,len=3"`
	QtyTolerance      float64                       `json:"qty_tolerance" validate:"omitempty,min=0"`
	PriceTolerancePct float64                       `json:"price_tolerance_pct" validate:"omitempty,min=0"`
	Lines             []CreateVendorBillLineRequest `json:"lines" validate:"required,min=1,dive"`
}

type TaxRuleRequest struct {
	RuleCode      string     `json:"rule_code" validate:"required"`
	RuleName      string     `json:"rule_name" validate:"required"`
	TaxType       string     `json:"tax_type" validate:"omitempty"`
	Rate          float64    `json:"rate" validate:"omitempty,min=0"`
	IsTaxExempt   bool       `json:"is_tax_exempt"`
	CustomerCode  string     `json:"customer_code"`
	ProductCode   string     `json:"product_code"`
	CategoryCode  string     `json:"category_code"`
	WarehouseCode string     `json:"warehouse_code"`
	Priority      int        `json:"priority"`
	EffectiveFrom *time.Time `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`
	IsActive      *bool      `json:"is_active"`
}

type DiscountRuleRequest struct {
	RuleCode      string     `json:"rule_code" validate:"required"`
	RuleName      string     `json:"rule_name" validate:"required"`
	DiscountType  string     `json:"discount_type" validate:"required"`
	DiscountScope string     `json:"discount_scope" validate:"required"`
	Rate          float64    `json:"rate" validate:"omitempty,min=0"`
	Amount        float64    `json:"amount" validate:"omitempty,min=0"`
	MinQty        *float64   `json:"min_qty"`
	MinAmount     *float64   `json:"min_amount"`
	CustomerCode  string     `json:"customer_code"`
	ProductCode   string     `json:"product_code"`
	CategoryCode  string     `json:"category_code"`
	PromoCode     string     `json:"promo_code"`
	Priority      int        `json:"priority"`
	EffectiveFrom *time.Time `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to"`
	IsActive      *bool      `json:"is_active"`
}

type CalculateInvoiceRequest struct {
	CustomerCode   string                         `json:"customer_code"`
	WarehouseCode  string                         `json:"warehouse_code"`
	PromoCode      string                         `json:"promo_code"`
	HeaderDiscount float64                        `json:"header_discount"`
	Lines          []usecase.CalculationLineInput `json:"lines" validate:"required,min=1,dive"`
}

func (h *Handler) GenerateARInvoice(c *gin.Context) {
	var req GenerateARInvoiceRequest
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
	var shipmentID *uuid.UUID
	if req.ShipmentID != "" {
		parsed, _ := uuid.Parse(req.ShipmentID)
		shipmentID = &parsed
	}
	ref := req.OrderNo
	if ref == "" {
		ref = req.SalesOrderID
	}
	invoice, err := h.billingUC.GenerateARInvoice(ctx, usecase.GenerateARInvoiceInput{TenantID: tenantID, OrderRef: ref, ShipmentID: shipmentID, CreatedBy: &userID})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "AR invoice generated", invoice)
}

func (h *Handler) ListARInvoices(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	var status *domain.ARInvoiceStatus
	if raw := c.Query("status"); raw != "" {
		value := domain.ARInvoiceStatus(raw)
		status = &value
	}
	out, err := h.billingUC.ListARInvoices(ctx, usecase.ListARInvoicesInput{TenantID: tenantID, Limit: page.Limit, Offset: page.Offset(), Status: status})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "AR invoices retrieved", out.Rows, pagination.NewMeta(page, out.Total))
}

func (h *Handler) GetARInvoice(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	invoice, err := h.billingUC.GetARInvoice(ctx, tenantID, c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "AR invoice retrieved", invoice)
}

func (h *Handler) ListARInvoiceEvents(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	events, err := h.billingUC.ListARInvoiceEvents(ctx, tenantID, c.Param("id"), 50)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "AR invoice events retrieved", events)
}

func (h *Handler) ExportARInvoicePDF(c *gin.Context) {
	h.DownloadARInvoicePDF(c)
}

func (h *Handler) DownloadARInvoicePDF(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	file, err := h.billingUC.DownloadARInvoicePDF(ctx, tenantID, c.Param("id"), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Content-Type", file.MimeType)
	c.FileAttachment(file.FilePath, file.FileName)
}

func (h *Handler) RegenerateARInvoicePDF(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	invoice, err := h.billingUC.RegenerateARInvoicePDF(ctx, tenantID, c.Param("id"), &userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "AR invoice PDF regenerated", invoice)
}

func (h *Handler) EditARInvoice(c *gin.Context) {
	var req EditARInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string]string{"body": "invalid request body"})
		return
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}
	lines := make([]usecase.EditARInvoiceLineInput, 0, len(req.Lines))
	for _, line := range req.Lines {
		id, err := uuid.Parse(line.ID)
		if err != nil {
			response.ValidationError(c, map[string]string{"lines.id": "invalid uuid"})
			return
		}
		lines = append(lines, usecase.EditARInvoiceLineInput{
			ID:             id,
			InvoicedQty:    line.InvoicedQty,
			UnitPrice:      line.UnitPrice,
			DiscountAmount: line.DiscountAmount,
			TaxAmount:      line.TaxAmount,
		})
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	invoice, err := h.billingUC.EditARInvoice(ctx, usecase.EditARInvoiceInput{
		TenantID:     tenantID,
		Ref:          c.Param("id"),
		DueAt:        req.DueAt,
		PaymentTerms: req.PaymentTerms,
		Notes:        req.Notes,
		Lines:        lines,
		UserID:       &userID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "AR invoice updated", invoice)
}

func (h *Handler) ApproveARInvoice(c *gin.Context) {
	h.runARAction(c, h.billingUC.ApproveARInvoice, "AR invoice approved")
}
func (h *Handler) MarkARInvoicePaid(c *gin.Context) {
	h.runARAction(c, h.billingUC.MarkARInvoicePaid, "AR invoice paid")
}

func (h *Handler) CancelARInvoice(c *gin.Context) {
	var req InvoiceActionRequest
	_ = c.ShouldBindJSON(&req)
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	invoice, err := h.billingUC.CancelARInvoice(ctx, tenantID, c.Param("id"), &userID, req.Reason)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "AR invoice cancelled", invoice)
}

func (h *Handler) runARAction(c *gin.Context, fn func(context.Context, uuid.UUID, string, *uuid.UUID) (*domain.ARInvoice, error), message string) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	invoice, err := fn(ctx, tenantID, c.Param("id"), &userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, message, invoice)
}

func (h *Handler) CreateVendorBill(c *gin.Context) {
	var req CreateVendorBillRequest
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
	lines := make([]usecase.CreateVendorBillLineInput, len(req.Lines))
	for i, line := range req.Lines {
		lines[i] = usecase.CreateVendorBillLineInput{POLineNo: line.POLineNo, ProductCode: line.ProductCode, InvoiceQty: line.InvoiceQty, InvoiceUnitPrice: line.InvoiceUnitPrice, DiscountAmount: line.DiscountAmount, TaxAmount: line.TaxAmount}
	}
	ref := req.PONo
	if ref == "" {
		ref = req.PurchaseOrderID
	}
	inboundRef := req.InboundNo
	if inboundRef == "" {
		inboundRef = req.InboundID
	}
	bill, err := h.billingUC.CreateVendorBill(ctx, usecase.CreateVendorBillInput{TenantID: tenantID, PORef: ref, InboundRef: inboundRef, SupplierInvoiceNo: req.SupplierInvoiceNo, CurrencyCode: req.CurrencyCode, QtyTolerance: req.QtyTolerance, PriceTolerancePct: req.PriceTolerancePct, Lines: lines, CreatedBy: &userID})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "vendor bill created", bill)
}

func (h *Handler) ListVendorBills(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	var status *domain.VendorBillStatus
	if raw := c.Query("status"); raw != "" {
		value := domain.VendorBillStatus(raw)
		status = &value
	}
	out, err := h.billingUC.ListVendorBills(ctx, usecase.ListVendorBillsInput{TenantID: tenantID, Limit: page.Limit, Offset: page.Offset(), Status: status})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "vendor bills retrieved", out.Rows, pagination.NewMeta(page, out.Total))
}

func (h *Handler) GetVendorBill(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	bill, err := h.billingUC.GetVendorBill(ctx, tenantID, c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "vendor bill retrieved", bill)
}

func (h *Handler) ExportVendorBillPDF(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	file, err := h.billingUC.ExportVendorBillPDF(ctx, tenantID, c.Param("id"), &userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	writePDF(c, file)
}

func (h *Handler) MatchVendorBill(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	bill, err := h.billingUC.MatchVendorBill(ctx, tenantID, c.Param("id"), &userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "vendor bill matched", bill)
}

func (h *Handler) ApproveVendorBill(c *gin.Context) {
	h.runVendorBillAction(c, h.billingUC.ApproveVendorBill, "vendor bill approved")
}
func (h *Handler) MarkVendorBillPaid(c *gin.Context) {
	h.runVendorBillAction(c, h.billingUC.MarkVendorBillPaid, "vendor bill paid")
}

func (h *Handler) RejectVendorBill(c *gin.Context) {
	var req InvoiceActionRequest
	_ = c.ShouldBindJSON(&req)
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	bill, err := h.billingUC.RejectVendorBill(ctx, tenantID, c.Param("id"), &userID, req.Reason)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "vendor bill rejected", bill)
}

func (h *Handler) runVendorBillAction(c *gin.Context, fn func(context.Context, uuid.UUID, string, *uuid.UUID) (*domain.VendorBill, error), message string) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	bill, err := fn(ctx, tenantID, c.Param("id"), &userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, message, bill)
}

func (h *Handler) CreateTaxRule(c *gin.Context) {
	rule, ok := h.bindTaxRule(c, uuid.Nil)
	if !ok {
		return
	}
	if err := h.billingUC.CreateTaxRule(shared.ContextFromGin(c), rule); err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "tax rule created", rule)
}

func (h *Handler) UpdateTaxRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	rule, ok := h.bindTaxRule(c, id)
	if !ok {
		return
	}
	if err := h.billingUC.UpdateTaxRule(shared.ContextFromGin(c), rule); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "tax rule updated", rule)
}

func (h *Handler) ListTaxRules(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	rows, err := h.billingUC.ListTaxRules(ctx, tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "tax rules retrieved", rows)
}

func (h *Handler) CreateDiscountRule(c *gin.Context) {
	rule, ok := h.bindDiscountRule(c, uuid.Nil)
	if !ok {
		return
	}
	if err := h.billingUC.CreateDiscountRule(shared.ContextFromGin(c), rule); err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "discount rule created", rule)
}

func (h *Handler) UpdateDiscountRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, map[string]string{"id": "invalid uuid"})
		return
	}
	rule, ok := h.bindDiscountRule(c, id)
	if !ok {
		return
	}
	if err := h.billingUC.UpdateDiscountRule(shared.ContextFromGin(c), rule); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "discount rule updated", rule)
}

func (h *Handler) ListDiscountRules(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	rows, err := h.billingUC.ListDiscountRules(ctx, tenantID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "discount rules retrieved", rows)
}

func (h *Handler) CalculateInvoice(c *gin.Context) {
	var req CalculateInvoiceRequest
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
	result, err := h.billingUC.Calculate(ctx, usecase.CalculateInvoiceInput{TenantID: tenantID, CustomerCode: req.CustomerCode, WarehouseCode: req.WarehouseCode, PromoCode: req.PromoCode, HeaderDiscount: req.HeaderDiscount, Lines: req.Lines})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "invoice calculated", result)
}

func (h *Handler) bindTaxRule(c *gin.Context, id uuid.UUID) (*domain.TaxRule, bool) {
	var req TaxRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return nil, false
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return nil, false
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	effectiveFrom := time.Now().UTC()
	if req.EffectiveFrom != nil {
		effectiveFrom = *req.EffectiveFrom
	}
	return &domain.TaxRule{ID: id, TenantID: tenantID, RuleCode: req.RuleCode, RuleName: req.RuleName, TaxType: defaultString(req.TaxType, "VAT"), Rate: req.Rate, IsTaxExempt: req.IsTaxExempt, CustomerCode: req.CustomerCode, ProductCode: req.ProductCode, CategoryCode: req.CategoryCode, WarehouseCode: req.WarehouseCode, Priority: defaultInt(req.Priority, 100), EffectiveFrom: effectiveFrom, EffectiveTo: req.EffectiveTo, IsActive: active, CreatedBy: &userID}, true
}

func (h *Handler) bindDiscountRule(c *gin.Context, id uuid.UUID) (*domain.DiscountRule, bool) {
	var req DiscountRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return nil, false
	}
	if errs := validator.ValidateStruct(req); errs != nil {
		response.ValidationError(c, errs)
		return nil, false
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	effectiveFrom := time.Now().UTC()
	if req.EffectiveFrom != nil {
		effectiveFrom = *req.EffectiveFrom
	}
	return &domain.DiscountRule{ID: id, TenantID: tenantID, RuleCode: req.RuleCode, RuleName: req.RuleName, DiscountType: req.DiscountType, DiscountScope: req.DiscountScope, Rate: req.Rate, Amount: req.Amount, MinQty: req.MinQty, MinAmount: req.MinAmount, CustomerCode: req.CustomerCode, ProductCode: req.ProductCode, CategoryCode: req.CategoryCode, PromoCode: req.PromoCode, Priority: defaultInt(req.Priority, 100), EffectiveFrom: effectiveFrom, EffectiveTo: req.EffectiveTo, IsActive: active, CreatedBy: &userID}, true
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func defaultInt(value, fallback int) int {
	if value == 0 {
		return fallback
	}
	return value
}

func writePDF(c *gin.Context, file *usecase.BillingPDFExport) {
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, file.FileName))
	c.Data(http.StatusOK, file.MimeType, file.Content)
}
