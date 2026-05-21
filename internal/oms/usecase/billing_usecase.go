package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	intdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BillingUseCase struct {
	uow  transaction.UnitOfWork
	repo repository.BillingRepository
	log  *zap.Logger
}

func NewBillingUseCase(uow transaction.UnitOfWork, repo repository.BillingRepository, log *zap.Logger) *BillingUseCase {
	return &BillingUseCase{uow: uow, repo: repo, log: log}
}

type GenerateARInvoiceInput struct {
	TenantID   uuid.UUID
	OrderRef   string
	ShipmentID *uuid.UUID
	CreatedBy  *uuid.UUID
}

type ListARInvoicesInput struct {
	TenantID uuid.UUID
	Limit    int
	Offset   int
	Status   *domain.ARInvoiceStatus
}

type ListARInvoicesOutput struct {
	Rows  []*domain.ARInvoice
	Total int64
}

type CreateVendorBillLineInput struct {
	POLineNo         int
	ProductCode      string
	InvoiceQty       float64
	InvoiceUnitPrice float64
	DiscountAmount   float64
	TaxAmount        float64
}

type CreateVendorBillInput struct {
	TenantID          uuid.UUID
	PORef             string
	InboundID         *uuid.UUID
	SupplierInvoiceNo string
	CurrencyCode      string
	QtyTolerance      float64
	PriceTolerancePct float64
	Lines             []CreateVendorBillLineInput
	CreatedBy         *uuid.UUID
}

type ListVendorBillsInput struct {
	TenantID uuid.UUID
	Limit    int
	Offset   int
	Status   *domain.VendorBillStatus
}

type ListVendorBillsOutput struct {
	Rows  []*domain.VendorBill
	Total int64
}

type CalculationLineInput struct {
	ProductCode  string  `json:"product_code"`
	CategoryCode string  `json:"category_code"`
	Qty          float64 `json:"qty"`
	UnitPrice    float64 `json:"unit_price"`
	LineDiscount float64 `json:"line_discount"`
}

type CalculateInvoiceInput struct {
	TenantID       uuid.UUID
	CustomerCode   string
	WarehouseCode  string
	PromoCode      string
	HeaderDiscount float64
	Lines          []CalculationLineInput
}

type CalculationResult struct {
	SubtotalAmount       float64        `json:"subtotal_amount"`
	DiscountAmount       float64        `json:"discount_amount"`
	TaxAmount            float64        `json:"tax_amount"`
	TotalAmount          float64        `json:"total_amount"`
	CalculationBreakdown map[string]any `json:"calculation_breakdown"`
}

func (uc *BillingUseCase) GenerateARInvoice(ctx context.Context, input GenerateARInvoiceInput) (*domain.ARInvoice, error) {
	var invoice *domain.ARInvoice
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		var order *domain.SalesOrder
		var err error
		if strings.TrimSpace(input.OrderRef) == "" && input.ShipmentID != nil {
			order, err = uc.repo.FindSalesOrderForShipment(txCtx, input.TenantID, *input.ShipmentID)
		} else {
			order, err = uc.repo.FindSalesOrderForInvoice(txCtx, input.TenantID, input.OrderRef)
		}
		if err != nil {
			return err
		}
		if order.OrderStatus != domain.OrderStatusShipped &&
			order.OrderStatus != domain.OrderStatusCompleted &&
			order.OrderStatus != domain.OrderStatusDelivered &&
			order.OrderStatus != domain.OrderStatusPartiallyShipped {
			return apperr.ErrBadRequest("sales order must be shipped or delivered before invoicing")
		}

		idempotencyKey := fmt.Sprintf("AR:%s", order.ID)
		var shipmentNo string
		shipmentSources := map[uuid.UUID]repository.ShipmentInvoiceLineSource{}
		if input.ShipmentID != nil {
			shipment, err := uc.repo.FindShipmentForInvoice(txCtx, input.TenantID, *input.ShipmentID)
			if err != nil {
				return err
			}
			if shipment.OutboundHeaderID != uuid.Nil {
				sourceOrder, err := uc.repo.FindSalesOrderForShipment(txCtx, input.TenantID, shipment.ID)
				if err != nil {
					return err
				}
				if sourceOrder.ID != order.ID {
					return apperr.ErrBadRequest("shipment does not belong to the selected sales order")
				}
			}
			sources, err := uc.repo.FindShipmentInvoiceLineSources(txCtx, input.TenantID, shipment.ID)
			if err != nil {
				return err
			}
			for _, source := range sources {
				shipmentSources[source.SalesOrderDetailID] = source
			}
			shipmentNo = shipment.ShipmentNo
			idempotencyKey = fmt.Sprintf("AR:%s:%s", order.ID, shipment.ID)
		}
		if existing, err := uc.repo.FindExistingARInvoiceByIdempotency(txCtx, input.TenantID, idempotencyKey); err == nil {
			invoice = existing
			return nil
		} else if !isNotFound(err) {
			return err
		}

		lines := make([]domain.ARInvoiceLine, 0, len(order.Details))
		var subtotal, discount, tax, total float64
		for _, detail := range order.Details {
			var shipmentDetailID *uuid.UUID
			qty := detail.ShippedQty
			if input.ShipmentID != nil {
				source, ok := shipmentSources[detail.ID]
				if !ok || source.ShippedQty <= 0 {
					continue
				}
				qty = source.ShippedQty
				id := source.ShipmentDetailID
				shipmentDetailID = &id
			} else if qty <= 0 && order.OrderStatus == domain.OrderStatusCompleted {
				qty = detail.OrderedQty
			}
			if qty <= 0 {
				continue
			}
			base := qty * detail.UnitPrice
			lineDiscount := prorate(detail.DiscountAmount, detail.OrderedQty, qty)
			lineTax := prorate(detail.TaxAmount, detail.OrderedQty, qty)
			lineTotal := base - lineDiscount + lineTax
			breakdown, _ := json.Marshal(map[string]any{
				"source":          "sales_order_snapshot",
				"ordered_qty":     detail.OrderedQty,
				"shipped_qty":     qty,
				"base_amount":     base,
				"discount_amount": lineDiscount,
				"tax_amount":      lineTax,
			})
			lines = append(lines, domain.ARInvoiceLine{
				ID: uuid.New(), TenantID: input.TenantID, SalesOrderDetailID: detail.ID, ShipmentDetailID: shipmentDetailID,
				LineNo: detail.LineNo, ProductID: detail.ProductID, ShippedQty: qty, InvoicedQty: qty,
				UnitPrice: detail.UnitPrice, DiscountAmount: lineDiscount, TaxAmount: lineTax,
				LineTotal: lineTotal, CalculationBreakdown: breakdown,
			})
			subtotal += base
			discount += lineDiscount
			tax += lineTax
			total += lineTotal
		}
		if len(lines) == 0 {
			return apperr.ErrBadRequest("no shipped quantities are available for invoicing")
		}
		invoiceNo, err := uc.repo.NextDocumentNumber(txCtx, input.TenantID, "AR_INVOICE", "ARINV", time.Now().UTC())
		if err != nil {
			return err
		}
		breakdown, _ := json.Marshal(map[string]any{
			"source":          "sales_order_snapshot",
			"line_count":      len(lines),
			"idempotency_key": idempotencyKey,
		})
		now := time.Now().UTC()
		inv := &domain.ARInvoice{
			ID: uuid.New(), TenantID: input.TenantID, InvoiceNo: invoiceNo,
			SalesOrderID: order.ID, OrderNo: order.OrderNo, ShipmentID: input.ShipmentID, ShipmentNo: shipmentNo,
			BillToID: order.BillToID, BillToCode: firstNonBlank(order.BillToCode, order.CustomerCode),
			CustomerID: order.CustomerID, CustomerCode: order.CustomerCode, InvoiceStatus: domain.ARInvoiceStatusGenerated,
			CurrencyCode: "IDR", SubtotalAmount: subtotal, DiscountAmount: discount, TaxAmount: tax, TotalAmount: total,
			CalculationBreakdown: breakdown, IdempotencyKey: idempotencyKey, IssuedAt: &now, CreatedBy: input.CreatedBy,
			Lines: lines,
		}
		if err := uc.repo.SaveARInvoice(txCtx, inv); err != nil {
			return err
		}
		if err := uc.saveInvoiceEvent(txCtx, input.TenantID, "AR", inv.ID, "ARInvoiceGenerated", input.CreatedBy, map[string]any{"invoice_no": inv.InvoiceNo, "order_no": inv.OrderNo}); err != nil {
			uc.log.Warn("failed to save invoice event", zap.Error(err))
		}
		invoice = inv
		return nil
	})
	return invoice, err
}

func (uc *BillingUseCase) HandleShipmentDispatched(ctx context.Context, record *intdomain.IntegrationOutbox) error {
	shipmentID := record.AggregateID
	if shipmentID == uuid.Nil {
		var payload struct {
			ShipmentID string `json:"shipment_id"`
		}
		if err := json.Unmarshal(record.EventPayload, &payload); err != nil {
			return err
		}
		parsed, err := uuid.Parse(payload.ShipmentID)
		if err != nil {
			return err
		}
		shipmentID = parsed
	}
	_, err := uc.GenerateARInvoice(ctx, GenerateARInvoiceInput{
		TenantID:   record.TenantID,
		ShipmentID: &shipmentID,
	})
	if err != nil && isNotFound(err) {
		uc.log.Warn("shipment dispatched event did not resolve to a sales order", zap.String("shipment_id", shipmentID.String()), zap.Error(err))
		return nil
	}
	return err
}

func (uc *BillingUseCase) ListARInvoices(ctx context.Context, input ListARInvoicesInput) (*ListARInvoicesOutput, error) {
	rows, total, err := uc.repo.ListARInvoices(ctx, input.TenantID, input.Limit, input.Offset, input.Status)
	return &ListARInvoicesOutput{Rows: rows, Total: total}, err
}

func (uc *BillingUseCase) GetARInvoice(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARInvoice, error) {
	return uc.repo.FindARInvoiceByRef(ctx, tenantID, ref)
}

func (uc *BillingUseCase) ApproveARInvoice(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.ARInvoice, error) {
	return uc.updateARStatus(ctx, tenantID, ref, userID, domain.ARInvoiceStatusApproved, "ARInvoiceApproved", "")
}

func (uc *BillingUseCase) CancelARInvoice(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID, reason string) (*domain.ARInvoice, error) {
	return uc.updateARStatus(ctx, tenantID, ref, userID, domain.ARInvoiceStatusCancelled, "ARInvoiceCancelled", reason)
}

func (uc *BillingUseCase) MarkARInvoicePaid(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.ARInvoice, error) {
	return uc.updateARStatus(ctx, tenantID, ref, userID, domain.ARInvoiceStatusPaid, "ARInvoicePaid", "")
}

func (uc *BillingUseCase) updateARStatus(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID, status domain.ARInvoiceStatus, eventType, reason string) (*domain.ARInvoice, error) {
	var invoice *domain.ARInvoice
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		inv, err := uc.repo.FindARInvoiceByRef(txCtx, tenantID, ref)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		switch status {
		case domain.ARInvoiceStatusApproved:
			if inv.InvoiceStatus != domain.ARInvoiceStatusGenerated && inv.InvoiceStatus != domain.ARInvoiceStatusDraft {
				return apperr.ErrBadRequest("only draft/generated invoices can be approved")
			}
			inv.ApprovedAt = &now
			inv.ApprovedBy = userID
		case domain.ARInvoiceStatusCancelled:
			if inv.InvoiceStatus == domain.ARInvoiceStatusPaid {
				return apperr.ErrBadRequest("paid invoices cannot be cancelled")
			}
			inv.CancelledAt = &now
			inv.CancelledBy = userID
			inv.CancelReason = strings.TrimSpace(reason)
		case domain.ARInvoiceStatusPaid:
			if inv.InvoiceStatus != domain.ARInvoiceStatusApproved && inv.InvoiceStatus != domain.ARInvoiceStatusSent && inv.InvoiceStatus != domain.ARInvoiceStatusPartiallyPaid {
				return apperr.ErrBadRequest("invoice must be approved or sent before payment")
			}
			inv.PaidAt = &now
			inv.PaidAmount = inv.TotalAmount
		}
		inv.InvoiceStatus = status
		inv.UpdatedAt = now
		if err := uc.repo.UpdateARInvoice(txCtx, inv); err != nil {
			return err
		}
		_ = uc.saveInvoiceEvent(txCtx, tenantID, "AR", inv.ID, eventType, userID, map[string]any{"invoice_no": inv.InvoiceNo, "reason": reason})
		invoice = inv
		return nil
	})
	return invoice, err
}

func (uc *BillingUseCase) CreateVendorBill(ctx context.Context, input CreateVendorBillInput) (*domain.VendorBill, error) {
	var bill *domain.VendorBill
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		po, err := uc.repo.FindPurchaseOrderForBill(txCtx, input.TenantID, input.PORef)
		if err != nil {
			return err
		}
		if strings.TrimSpace(input.SupplierInvoiceNo) == "" {
			return apperr.ErrBadRequest("supplier_invoice_no is required")
		}
		billNo, err := uc.repo.NextDocumentNumber(txCtx, input.TenantID, "AP_BILL", "APBILL", time.Now().UTC())
		if err != nil {
			return err
		}
		inboundNo := ""
		if input.InboundID != nil {
			inbound, err := uc.repo.FindInboundForBill(txCtx, input.TenantID, *input.InboundID)
			if err != nil {
				return err
			}
			inboundNo = inbound.InboundNo
		}
		lines, subtotal, discount, tax, total, err := buildVendorBillLines(input.TenantID, po, input.Lines)
		if err != nil {
			return err
		}
		if len(lines) == 0 {
			return apperr.ErrBadRequest("at least one bill line is required")
		}
		breakdown, _ := json.Marshal(map[string]any{"source": "supplier_invoice_entry", "line_count": len(lines)})
		now := time.Now().UTC()
		vb := &domain.VendorBill{
			ID: uuid.New(), TenantID: input.TenantID, BillNo: billNo, SupplierInvoiceNo: strings.TrimSpace(input.SupplierInvoiceNo),
			PurchaseOrderID: po.ID, PONo: po.PONo, InboundHeaderID: input.InboundID, InboundNo: inboundNo,
			SupplierID: po.SupplierID, SupplierCode: po.SupplierCode, BillStatus: domain.VendorBillStatusReceived,
			MatchingStatus: domain.MatchingStatusPending, CurrencyCode: firstNonBlank(input.CurrencyCode, "IDR"),
			SubtotalAmount: subtotal, DiscountAmount: discount, TaxAmount: tax, TotalAmount: total,
			QtyTolerance: input.QtyTolerance, PriceTolerancePct: input.PriceTolerancePct, CalculationBreakdown: breakdown,
			ReceivedAt: &now, CreatedBy: input.CreatedBy, Lines: lines,
		}
		if err := uc.repo.SaveVendorBill(txCtx, vb); err != nil {
			return err
		}
		_ = uc.saveInvoiceEvent(txCtx, input.TenantID, "AP", vb.ID, "VendorBillCreated", input.CreatedBy, map[string]any{"bill_no": vb.BillNo, "po_no": vb.PONo})
		bill = vb
		return nil
	})
	return bill, err
}

func (uc *BillingUseCase) ListVendorBills(ctx context.Context, input ListVendorBillsInput) (*ListVendorBillsOutput, error) {
	rows, total, err := uc.repo.ListVendorBills(ctx, input.TenantID, input.Limit, input.Offset, input.Status)
	return &ListVendorBillsOutput{Rows: rows, Total: total}, err
}

func (uc *BillingUseCase) GetVendorBill(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.VendorBill, error) {
	return uc.repo.FindVendorBillByRef(ctx, tenantID, ref)
}

func (uc *BillingUseCase) MatchVendorBill(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.VendorBill, error) {
	var bill *domain.VendorBill
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		vb, err := uc.repo.FindVendorBillByRef(txCtx, tenantID, ref)
		if err != nil {
			return err
		}
		results := make([]domain.InvoiceMatchingResult, 0, len(vb.Lines))
		hasMismatch := false
		for _, line := range vb.Lines {
			code, severity := matchLine(line, vb.QtyTolerance, vb.PriceTolerancePct)
			if code != domain.MatchingResultMatched {
				hasMismatch = true
			}
			details, _ := json.Marshal(map[string]any{
				"po_qty": line.POQty, "received_qty": line.ReceivedQty, "invoice_qty": line.InvoiceQty,
				"po_unit_price": line.POUnitPrice, "invoice_unit_price": line.InvoiceUnitPrice,
			})
			tolerance, _ := json.Marshal(map[string]any{"qty_tolerance": vb.QtyTolerance, "price_tolerance_pct": vb.PriceTolerancePct})
			lineID := line.ID
			status := domain.MatchingStatusMatched
			if code != domain.MatchingResultMatched {
				status = domain.MatchingStatusMismatch
			}
			results = append(results, domain.InvoiceMatchingResult{
				ID: uuid.New(), TenantID: tenantID, APVendorBillID: vb.ID, APVendorBillLineID: &lineID,
				MatchingStatus: status, ResultCode: code, Severity: severity, Details: details, ToleranceSnapshot: tolerance, CreatedBy: userID,
			})
		}
		if err := uc.repo.ReplaceMatchingResults(txCtx, tenantID, vb.ID, results); err != nil {
			return err
		}
		now := time.Now().UTC()
		vb.UpdatedAt = now
		if hasMismatch {
			vb.BillStatus = domain.VendorBillStatusMismatch
			vb.MatchingStatus = domain.MatchingStatusMismatch
		} else {
			vb.BillStatus = domain.VendorBillStatusMatched
			vb.MatchingStatus = domain.MatchingStatusMatched
		}
		if err := uc.repo.UpdateVendorBill(txCtx, vb); err != nil {
			return err
		}
		eventType := "VendorBillMatched"
		if hasMismatch {
			eventType = "VendorBillMismatchDetected"
		}
		_ = uc.saveInvoiceEvent(txCtx, tenantID, "AP", vb.ID, eventType, userID, map[string]any{"bill_no": vb.BillNo, "matching_status": vb.MatchingStatus})
		bill, err = uc.repo.FindVendorBillByRef(txCtx, tenantID, vb.BillNo)
		return err
	})
	return bill, err
}

func (uc *BillingUseCase) ApproveVendorBill(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.VendorBill, error) {
	return uc.updateVendorBillStatus(ctx, tenantID, ref, userID, domain.VendorBillStatusApproved, "VendorBillApproved", "")
}

func (uc *BillingUseCase) RejectVendorBill(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID, reason string) (*domain.VendorBill, error) {
	return uc.updateVendorBillStatus(ctx, tenantID, ref, userID, domain.VendorBillStatusRejected, "VendorBillRejected", reason)
}

func (uc *BillingUseCase) MarkVendorBillPaid(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.VendorBill, error) {
	return uc.updateVendorBillStatus(ctx, tenantID, ref, userID, domain.VendorBillStatusPaid, "VendorBillPaid", "")
}

func (uc *BillingUseCase) updateVendorBillStatus(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID, status domain.VendorBillStatus, eventType, reason string) (*domain.VendorBill, error) {
	var bill *domain.VendorBill
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		vb, err := uc.repo.FindVendorBillByRef(txCtx, tenantID, ref)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		switch status {
		case domain.VendorBillStatusApproved:
			if vb.MatchingStatus == domain.MatchingStatusMismatch {
				return apperr.ErrBadRequest("vendor bill has blocking matching mismatches")
			}
			vb.ApprovedAt = &now
			vb.ApprovedBy = userID
		case domain.VendorBillStatusRejected:
			vb.RejectedAt = &now
			vb.RejectedBy = userID
			vb.RejectReason = strings.TrimSpace(reason)
			vb.MatchingStatus = domain.MatchingStatusRejected
		case domain.VendorBillStatusPaid:
			if vb.BillStatus != domain.VendorBillStatusApproved {
				return apperr.ErrBadRequest("vendor bill must be approved before payment")
			}
			vb.PaidAt = &now
			vb.PaidAmount = vb.TotalAmount
		}
		vb.BillStatus = status
		vb.UpdatedAt = now
		if err := uc.repo.UpdateVendorBill(txCtx, vb); err != nil {
			return err
		}
		_ = uc.saveInvoiceEvent(txCtx, tenantID, "AP", vb.ID, eventType, userID, map[string]any{"bill_no": vb.BillNo, "reason": reason})
		bill = vb
		return nil
	})
	return bill, err
}

func (uc *BillingUseCase) CreateTaxRule(ctx context.Context, rule *domain.TaxRule) error {
	if rule.ID == uuid.Nil {
		rule.ID = uuid.New()
	}
	if rule.EffectiveFrom.IsZero() {
		rule.EffectiveFrom = time.Now().UTC()
	}
	return uc.repo.CreateTaxRule(ctx, rule)
}

func (uc *BillingUseCase) UpdateTaxRule(ctx context.Context, rule *domain.TaxRule) error {
	existing, err := uc.repo.FindTaxRule(ctx, rule.TenantID, rule.ID)
	if err != nil {
		return err
	}
	rule.CreatedAt = existing.CreatedAt
	return uc.repo.UpdateTaxRule(ctx, rule)
}

func (uc *BillingUseCase) ListTaxRules(ctx context.Context, tenantID uuid.UUID) ([]*domain.TaxRule, error) {
	return uc.repo.ListTaxRules(ctx, tenantID)
}

func (uc *BillingUseCase) CreateDiscountRule(ctx context.Context, rule *domain.DiscountRule) error {
	if rule.ID == uuid.Nil {
		rule.ID = uuid.New()
	}
	if rule.EffectiveFrom.IsZero() {
		rule.EffectiveFrom = time.Now().UTC()
	}
	return uc.repo.CreateDiscountRule(ctx, rule)
}

func (uc *BillingUseCase) UpdateDiscountRule(ctx context.Context, rule *domain.DiscountRule) error {
	existing, err := uc.repo.FindDiscountRule(ctx, rule.TenantID, rule.ID)
	if err != nil {
		return err
	}
	rule.CreatedAt = existing.CreatedAt
	return uc.repo.UpdateDiscountRule(ctx, rule)
}

func (uc *BillingUseCase) ListDiscountRules(ctx context.Context, tenantID uuid.UUID) ([]*domain.DiscountRule, error) {
	return uc.repo.ListDiscountRules(ctx, tenantID)
}

func (uc *BillingUseCase) Calculate(ctx context.Context, input CalculateInvoiceInput) (*CalculationResult, error) {
	var subtotal, discount, tax float64
	lineBreakdowns := make([]map[string]any, 0, len(input.Lines))
	for _, line := range input.Lines {
		base := line.Qty * line.UnitPrice
		discountRules, err := uc.repo.FindApplicableDiscountRules(ctx, input.TenantID, input.CustomerCode, line.ProductCode, line.CategoryCode, input.PromoCode, line.Qty, base, time.Now().UTC())
		if err != nil {
			return nil, err
		}
		lineDiscount := line.LineDiscount + applyDiscounts(base, discountRules)
		taxable := base - lineDiscount
		taxRules, err := uc.repo.FindApplicableTaxRules(ctx, input.TenantID, input.CustomerCode, line.ProductCode, line.CategoryCode, input.WarehouseCode, time.Now().UTC())
		if err != nil {
			return nil, err
		}
		lineTax, taxRuleCode := applyTax(taxable, taxRules)
		subtotal += base
		discount += lineDiscount
		tax += lineTax
		lineBreakdowns = append(lineBreakdowns, map[string]any{
			"product_code": line.ProductCode, "base_amount": base, "discount_amount": lineDiscount,
			"tax_amount": lineTax, "tax_rule": taxRuleCode,
		})
	}
	discount += input.HeaderDiscount
	total := subtotal - discount + tax
	return &CalculationResult{
		SubtotalAmount: subtotal, DiscountAmount: discount, TaxAmount: tax, TotalAmount: total,
		CalculationBreakdown: map[string]any{"lines": lineBreakdowns, "header_discount": input.HeaderDiscount},
	}, nil
}

func (uc *BillingUseCase) saveInvoiceEvent(ctx context.Context, tenantID uuid.UUID, invoiceType string, invoiceID uuid.UUID, eventType string, userID *uuid.UUID, payload map[string]any) error {
	raw, _ := json.Marshal(payload)
	if err := uc.repo.SaveInvoiceEvent(ctx, &domain.InvoiceEvent{
		ID: uuid.New(), TenantID: tenantID, InvoiceType: invoiceType, InvoiceID: invoiceID, EventType: eventType, EventPayload: raw, CreatedBy: userID,
	}); err != nil {
		return err
	}
	return transaction.GetTx(ctx, nil).Create(&intdomain.IntegrationOutbox{
		ID: uuid.New(), TenantID: tenantID, AggregateType: invoiceType + "Invoice", AggregateID: invoiceID, EventType: eventType, EventPayload: raw,
	}).Error
}

func buildVendorBillLines(tenantID uuid.UUID, po *domain.PurchaseOrder, input []CreateVendorBillLineInput) ([]domain.VendorBillLine, float64, float64, float64, float64, error) {
	poByLine := map[int]domain.PurchaseOrderDetail{}
	for _, line := range po.Details {
		poByLine[line.LineNo] = line
	}
	lines := make([]domain.VendorBillLine, 0, len(input))
	var subtotal, discount, tax, total float64
	for i, req := range input {
		poLine, ok := poByLine[req.POLineNo]
		if !ok {
			return nil, 0, 0, 0, 0, apperr.ErrBadRequest(fmt.Sprintf("po_line_no %d does not exist on purchase order", req.POLineNo))
		}
		base := req.InvoiceQty * req.InvoiceUnitPrice
		lineTotal := base - req.DiscountAmount + req.TaxAmount
		breakdown, _ := json.Marshal(map[string]any{"source": "supplier_invoice_entry", "po_line_no": req.POLineNo, "base_amount": base})
		var poDetailID *uuid.UUID
		if poLine.ID != uuid.Nil {
			id := poLine.ID
			poDetailID = &id
		}
		lines = append(lines, domain.VendorBillLine{
			ID: uuid.New(), TenantID: tenantID, PurchaseOrderDetailID: poDetailID, LineNo: i + 1,
			ProductID: poLine.ProductID, ProductCode: req.ProductCode, POQty: poLine.OrderedQty, ReceivedQty: poLine.ReceivedQty,
			InvoiceQty: req.InvoiceQty, POUnitPrice: poLine.UnitPrice, InvoiceUnitPrice: req.InvoiceUnitPrice,
			DiscountAmount: req.DiscountAmount, TaxAmount: req.TaxAmount, LineTotal: lineTotal, CalculationBreakdown: breakdown,
		})
		subtotal += base
		discount += req.DiscountAmount
		tax += req.TaxAmount
		total += lineTotal
	}
	return lines, subtotal, discount, tax, total, nil
}

func matchLine(line domain.VendorBillLine, qtyTolerance, priceTolerancePct float64) (domain.MatchingResultCode, string) {
	if line.InvoiceQty > line.POQty+qtyTolerance {
		return domain.MatchingResultOverBilled, "ERROR"
	}
	if line.InvoiceQty > line.ReceivedQty+qtyTolerance {
		return domain.MatchingResultUnderReceived, "ERROR"
	}
	if math.Abs(line.InvoiceQty-line.POQty) > qtyTolerance {
		return domain.MatchingResultQtyMismatch, "ERROR"
	}
	if line.POUnitPrice > 0 {
		diffPct := math.Abs(line.InvoiceUnitPrice-line.POUnitPrice) / line.POUnitPrice * 100
		if diffPct > priceTolerancePct {
			return domain.MatchingResultPriceMismatch, "ERROR"
		}
	}
	return domain.MatchingResultMatched, "INFO"
}

func applyDiscounts(base float64, rules []domain.DiscountRule) float64 {
	var total float64
	for _, rule := range rules {
		total += rule.Amount
		if rule.Rate > 0 {
			total += base * rule.Rate / 100
		}
	}
	if total > base {
		return base
	}
	return total
}

func applyTax(amount float64, rules []domain.TaxRule) (float64, string) {
	if len(rules) == 0 {
		return amount * 0.11, "DEFAULT_PPN_11"
	}
	rule := rules[0]
	if rule.IsTaxExempt {
		return 0, rule.RuleCode
	}
	return amount * rule.Rate / 100, rule.RuleCode
}

func prorate(amount, orderedQty, qty float64) float64 {
	if orderedQty <= 0 {
		return amount
	}
	return amount * qty / orderedQty
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
