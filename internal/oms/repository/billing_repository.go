package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	wmsDomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BillingRepository interface {
	NextDocumentNumber(ctx context.Context, tenantID uuid.UUID, documentType, prefix string, now time.Time) (string, error)

	FindSalesOrderForInvoice(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.SalesOrder, error)
	FindSalesOrderForShipment(ctx context.Context, tenantID uuid.UUID, shipmentID uuid.UUID) (*domain.SalesOrder, error)
	FindShipmentForInvoice(ctx context.Context, tenantID uuid.UUID, shipmentID uuid.UUID) (*wmsDomain.WmsShipment, error)
	FindShipmentInvoiceLineSources(ctx context.Context, tenantID uuid.UUID, shipmentID uuid.UUID) ([]ShipmentInvoiceLineSource, error)
	FindExistingARInvoiceByIdempotency(ctx context.Context, tenantID uuid.UUID, key string) (*domain.ARInvoice, error)
	FindActiveARInvoiceForSalesOrder(ctx context.Context, tenantID, salesOrderID uuid.UUID) (*domain.ARInvoice, error)
	SaveARInvoice(ctx context.Context, invoice *domain.ARInvoice) error
	ListARInvoices(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.ARInvoiceStatus) ([]*domain.ARInvoice, int64, error)
	FindARInvoiceByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARInvoice, error)
	UpdateARInvoice(ctx context.Context, invoice *domain.ARInvoice) error
	UpdateARInvoiceLine(ctx context.Context, line *domain.ARInvoiceLine) error
	UpdateSalesOrderBillingStatus(ctx context.Context, tenantID, salesOrderID uuid.UUID, invoiceStatus domain.InvoiceStatus, paymentStatus domain.PaymentStatus) error

	FindPurchaseOrderForBill(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.PurchaseOrder, error)
	FindInboundForBill(ctx context.Context, tenantID uuid.UUID, ref string) (*wmsDomain.InboundHeader, error)
	SaveVendorBill(ctx context.Context, bill *domain.VendorBill) error
	ListVendorBills(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.VendorBillStatus) ([]*domain.VendorBill, int64, error)
	FindVendorBillByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.VendorBill, error)
	UpdateVendorBill(ctx context.Context, bill *domain.VendorBill) error
	ReplaceMatchingResults(ctx context.Context, tenantID, billID uuid.UUID, results []domain.InvoiceMatchingResult) error

	SaveInvoiceEvent(ctx context.Context, event *domain.InvoiceEvent) error
	ListInvoiceEvents(ctx context.Context, tenantID uuid.UUID, invoiceID uuid.UUID, limit int) ([]domain.InvoiceEvent, error)
	SaveInvoiceApproval(ctx context.Context, approval *domain.InvoiceApproval) error
	CreateTaxRule(ctx context.Context, rule *domain.TaxRule) error
	UpdateTaxRule(ctx context.Context, rule *domain.TaxRule) error
	ListTaxRules(ctx context.Context, tenantID uuid.UUID) ([]*domain.TaxRule, error)
	FindTaxRule(ctx context.Context, tenantID, id uuid.UUID) (*domain.TaxRule, error)
	FindApplicableTaxRules(ctx context.Context, tenantID uuid.UUID, customerCode, productCode, categoryCode, warehouseCode string, asOf time.Time) ([]domain.TaxRule, error)
	CreateDiscountRule(ctx context.Context, rule *domain.DiscountRule) error
	UpdateDiscountRule(ctx context.Context, rule *domain.DiscountRule) error
	ListDiscountRules(ctx context.Context, tenantID uuid.UUID) ([]*domain.DiscountRule, error)
	FindDiscountRule(ctx context.Context, tenantID, id uuid.UUID) (*domain.DiscountRule, error)
	FindApplicableDiscountRules(ctx context.Context, tenantID uuid.UUID, customerCode, productCode, categoryCode, promoCode string, qty, amount float64, asOf time.Time) ([]domain.DiscountRule, error)

	FindExistingARCreditMemoByIdempotency(ctx context.Context, tenantID uuid.UUID, key string) (*domain.ARCreditMemo, error)
	SaveARCreditMemo(ctx context.Context, memo *domain.ARCreditMemo) error
	UpdateARCreditMemo(ctx context.Context, memo *domain.ARCreditMemo) error
	FindARCreditMemoByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARCreditMemo, error)
}

type billingRepository struct {
	defaultDB *gorm.DB
}

type ShipmentInvoiceLineSource struct {
	ShipmentDetailID   uuid.UUID
	OutboundDetailID   uuid.UUID
	SalesOrderDetailID uuid.UUID
	ShippedQty         float64
}

func NewBillingRepository(db *gorm.DB) BillingRepository {
	return &billingRepository{defaultDB: db}
}

func (r *billingRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *billingRepository) NextDocumentNumber(ctx context.Context, tenantID uuid.UUID, documentType, prefix string, now time.Time) (string, error) {
	year := now.UTC().Year()
	db := r.db(ctx).WithContext(ctx)
	var seq domain.InvoiceNumberSequence
	err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND document_type = ? AND fiscal_year = ?", tenantID, documentType, year).
		First(&seq).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		seq = domain.InvoiceNumberSequence{
			ID:           uuid.New(),
			TenantID:     tenantID,
			DocumentType: documentType,
			Prefix:       prefix,
			FiscalYear:   year,
			NextNumber:   1,
		}
		if err := db.Create(&seq).Error; err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	number := seq.NextNumber
	if err := db.Model(&domain.InvoiceNumberSequence{}).
		Where("id = ?", seq.ID).
		Updates(map[string]any{"next_number": number + 1, "updated_at": time.Now().UTC()}).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%d-%06d", prefix, year, number), nil
}

func (r *billingRepository) FindSalesOrderForInvoice(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.SalesOrder, error) {
	var order domain.SalesOrder
	q := r.db(ctx).WithContext(ctx).Preload("Details").Where("tenant_id = ?", tenantID)
	if id, err := uuid.Parse(ref); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("order_no = ?", ref)
	}
	err := q.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("sales order")
	}
	return &order, err
}

func (r *billingRepository) FindSalesOrderForShipment(ctx context.Context, tenantID uuid.UUID, shipmentID uuid.UUID) (*domain.SalesOrder, error) {
	var order domain.SalesOrder
	err := r.db(ctx).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Preload("Details").
		Joins("JOIN wms.wms_outbound_headers oh ON oh.sales_order_id = oms.oms_sales_orders.id AND oh.tenant_id = oms.oms_sales_orders.tenant_id").
		Joins("JOIN wms.wms_shipments sh ON sh.outbound_header_id = oh.id AND sh.tenant_id = oh.tenant_id").
		Where("oms.oms_sales_orders.tenant_id = ? AND sh.id = ?", tenantID, shipmentID).
		First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("sales order")
	}
	return &order, err
}

func (r *billingRepository) FindShipmentForInvoice(ctx context.Context, tenantID uuid.UUID, shipmentID uuid.UUID) (*wmsDomain.WmsShipment, error) {
	var shipment wmsDomain.WmsShipment
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ? AND id = ?", tenantID, shipmentID).
		First(&shipment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("shipment")
	}
	return &shipment, err
}

func (r *billingRepository) FindShipmentInvoiceLineSources(ctx context.Context, tenantID uuid.UUID, shipmentID uuid.UUID) ([]ShipmentInvoiceLineSource, error) {
	var rows []ShipmentInvoiceLineSource
	err := r.db(ctx).WithContext(ctx).
		Table("wms.wms_shipment_details sd").
		Select(`
			sd.id AS shipment_detail_id,
			sd.outbound_detail_id AS outbound_detail_id,
			od.sales_order_detail_id AS sales_order_detail_id,
			sd.shipped_qty AS shipped_qty
		`).
		Joins("JOIN wms.wms_shipments sh ON sh.id = sd.shipment_id AND sh.tenant_id = sd.tenant_id").
		Joins("JOIN wms.wms_outbound_details od ON od.id = sd.outbound_detail_id AND od.tenant_id = sd.tenant_id").
		Where("sd.tenant_id = ? AND sd.shipment_id = ? AND od.sales_order_detail_id IS NOT NULL", tenantID, shipmentID).
		Find(&rows).Error
	return rows, err
}

func (r *billingRepository) FindExistingARInvoiceByIdempotency(ctx context.Context, tenantID uuid.UUID, key string) (*domain.ARInvoice, error) {
	var invoice domain.ARInvoice
	err := r.db(ctx).WithContext(ctx).
		Preload("Lines").
		Where("tenant_id = ? AND idempotency_key = ? AND invoice_status <> ?", tenantID, key, domain.ARInvoiceStatusCancelled).
		First(&invoice).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("ar invoice")
	}
	return &invoice, err
}

func (r *billingRepository) FindActiveARInvoiceForSalesOrder(ctx context.Context, tenantID, salesOrderID uuid.UUID) (*domain.ARInvoice, error) {
	var invoice domain.ARInvoice
	err := r.db(ctx).WithContext(ctx).
		Preload("Lines").
		Where("tenant_id = ? AND sales_order_id = ? AND invoice_status <> ?", tenantID, salesOrderID, domain.ARInvoiceStatusCancelled).
		Order("created_at ASC").
		First(&invoice).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("ar invoice")
	}
	return &invoice, err
}

func (r *billingRepository) SaveARInvoice(ctx context.Context, invoice *domain.ARInvoice) error {
	return r.db(ctx).WithContext(ctx).Create(invoice).Error
}

func (r *billingRepository) ListARInvoices(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.ARInvoiceStatus) ([]*domain.ARInvoice, int64, error) {
	var rows []*domain.ARInvoice
	var total int64
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID)
	if status != nil {
		q = q.Where("invoice_status = ?", *status)
	}
	q.Model(&domain.ARInvoice{}).Count(&total)
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *billingRepository) FindARInvoiceByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARInvoice, error) {
	var invoice domain.ARInvoice
	q := r.db(ctx).WithContext(ctx).Preload("Lines").Where("tenant_id = ?", tenantID)
	if id, err := uuid.Parse(ref); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("invoice_no = ?", ref)
	}
	err := q.First(&invoice).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("ar invoice")
	}
	return &invoice, err
}

func (r *billingRepository) UpdateARInvoice(ctx context.Context, invoice *domain.ARInvoice) error {
	updates := map[string]any{
		"invoice_no":            invoice.InvoiceNo,
		"sales_order_id":        invoice.SalesOrderID,
		"order_no":              invoice.OrderNo,
		"shipment_id":           invoice.ShipmentID,
		"shipment_no":           invoice.ShipmentNo,
		"bill_to_id":            invoice.BillToID,
		"bill_to_code":          invoice.BillToCode,
		"customer_id":           invoice.CustomerID,
		"customer_code":         invoice.CustomerCode,
		"customer_name":         invoice.CustomerName,
		"sold_to_code":          invoice.SoldToCode,
		"ship_to_code":          invoice.ShipToCode,
		"billing_address":       invoice.BillingAddress,
		"shipping_address":      invoice.ShippingAddress,
		"invoice_status":        invoice.InvoiceStatus,
		"currency_code":         invoice.CurrencyCode,
		"subtotal_amount":       invoice.SubtotalAmount,
		"discount_amount":       invoice.DiscountAmount,
		"tax_amount":            invoice.TaxAmount,
		"total_amount":          invoice.TotalAmount,
		"paid_amount":           invoice.PaidAmount,
		"calculation_breakdown": invoice.CalculationBreakdown,
		"idempotency_key":       invoice.IdempotencyKey,
		"issued_at":             invoice.IssuedAt,
		"due_at":                invoice.DueAt,
		"payment_terms":         invoice.PaymentTerms,
		"notes":                 invoice.Notes,
		"approved_at":           invoice.ApprovedAt,
		"approved_by":           invoice.ApprovedBy,
		"cancelled_at":          invoice.CancelledAt,
		"cancelled_by":          invoice.CancelledBy,
		"cancel_reason":         invoice.CancelReason,
		"pdf_document_id":       invoice.PDFDocumentID,
		"pdf_status":            invoice.PDFStatus,
		"pdf_generated_at":      invoice.PDFGeneratedAt,
		"pdf_error":             invoice.PDFError,
		"paid_at":               invoice.PaidAt,
		"updated_at":            invoice.UpdatedAt,
	}
	return r.db(ctx).WithContext(ctx).
		Model(&domain.ARInvoice{}).
		Where("tenant_id = ? AND id = ?", invoice.TenantID, invoice.ID).
		Updates(updates).Error
}

func (r *billingRepository) UpdateARInvoiceLine(ctx context.Context, line *domain.ARInvoiceLine) error {
	return r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", line.TenantID, line.ID).Save(line).Error
}

func (r *billingRepository) UpdateSalesOrderBillingStatus(ctx context.Context, tenantID, salesOrderID uuid.UUID, invoiceStatus domain.InvoiceStatus, paymentStatus domain.PaymentStatus) error {
	now := time.Now().UTC()
	updates := map[string]any{
		"invoice_status": invoiceStatus,
		"payment_status": paymentStatus,
		"updated_at":     now,
	}
	if paymentStatus == domain.PaymentStatusPaid {
		var coverage struct {
			Required  float64
			Delivered float64
			Backorder float64
			Invoiced  float64
			Paid      float64
		}
		if err := r.db(ctx).WithContext(ctx).Raw(`
			SELECT COALESCE(lines.required, 0) AS required,
			       COALESCE(lines.delivered, 0) AS delivered,
			       COALESCE(lines.backorder, 0) AS backorder,
			       COALESCE(invoices.invoiced, 0) AS invoiced,
			       COALESCE(invoices.paid, 0) AS paid
			FROM (
				SELECT SUM(ordered_qty - cancelled_qty) AS required,
				       SUM(delivered_qty) AS delivered,
				       SUM(backorder_qty) AS backorder
				FROM oms.oms_sales_order_details
				WHERE tenant_id = ? AND sales_order_id = ? AND line_status <> ?
			) lines
			CROSS JOIN (
				SELECT SUM(CASE WHEN ai.invoice_status <> 'CANCELLED' THEN ail.invoiced_qty ELSE 0 END) AS invoiced,
				       SUM(CASE WHEN ai.invoice_status = 'PAID' THEN ail.invoiced_qty ELSE 0 END) AS paid
				FROM oms.ar_invoice_lines ail
				JOIN oms.ar_invoices ai ON ai.id = ail.ar_invoice_id AND ai.tenant_id = ail.tenant_id
				WHERE ai.tenant_id = ? AND ai.sales_order_id = ?
			) invoices
		`, tenantID, salesOrderID, domain.LineStatusCancelled, tenantID, salesOrderID).Scan(&coverage).Error; err != nil {
			return err
		}
		if coverage.Required > 0 && coverage.Paid >= coverage.Required &&
			coverage.Invoiced >= coverage.Required {
			updates["invoice_status"] = domain.InvoiceStatusPaid
			updates["payment_status"] = domain.PaymentStatusPaid
			if coverage.Delivered >= coverage.Required && coverage.Backorder <= 0 {
				updates["order_status"] = domain.OrderStatusCompleted
			}
		} else if coverage.Paid > 0 {
			updates["invoice_status"] = domain.InvoiceStatusIssued
			updates["payment_status"] = domain.PaymentStatusPartiallyPaid
		}
	} else {
		var current domain.PaymentStatus
		if err := r.db(ctx).Table("oms.oms_sales_orders").Select("payment_status").
			Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).Scan(&current).Error; err != nil {
			return err
		}
		if current == domain.PaymentStatusPartiallyPaid {
			updates["payment_status"] = current
		}
	}
	return r.db(ctx).WithContext(ctx).
		Table("oms.oms_sales_orders").
		Where("tenant_id = ? AND id = ?", tenantID, salesOrderID).
		UpdateColumns(updates).Error
}

func (r *billingRepository) FindPurchaseOrderForBill(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.PurchaseOrder, error) {
	var order domain.PurchaseOrder
	q := r.db(ctx).WithContext(ctx).Preload("Details").Where("tenant_id = ?", tenantID)
	if id, err := uuid.Parse(ref); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("po_no = ?", ref)
	}
	err := q.First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("purchase order")
	}
	return &order, err
}

func (r *billingRepository) FindInboundForBill(ctx context.Context, tenantID uuid.UUID, ref string) (*wmsDomain.InboundHeader, error) {
	var inbound wmsDomain.InboundHeader
	q := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("tenant_id = ?", tenantID)
	if id, err := uuid.Parse(ref); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("inbound_no = ?", ref)
	}
	err := q.First(&inbound).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("inbound")
	}
	return &inbound, err
}

func (r *billingRepository) SaveVendorBill(ctx context.Context, bill *domain.VendorBill) error {
	return r.db(ctx).WithContext(ctx).Create(bill).Error
}

func (r *billingRepository) ListVendorBills(ctx context.Context, tenantID uuid.UUID, limit, offset int, status *domain.VendorBillStatus) ([]*domain.VendorBill, int64, error) {
	var rows []*domain.VendorBill
	var total int64
	q := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID)
	if status != nil {
		q = q.Where("bill_status = ?", *status)
	}
	q.Model(&domain.VendorBill{}).Count(&total)
	err := q.Preload("Lines").Preload("MatchingResults").Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *billingRepository) FindVendorBillByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.VendorBill, error) {
	var bill domain.VendorBill
	q := r.db(ctx).WithContext(ctx).Preload("Lines").Preload("MatchingResults").Where("tenant_id = ?", tenantID)
	if id, err := uuid.Parse(ref); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("bill_no = ? OR supplier_invoice_no = ?", ref, ref)
	}
	err := q.First(&bill).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("vendor bill")
	}
	return &bill, err
}

func (r *billingRepository) UpdateVendorBill(ctx context.Context, bill *domain.VendorBill) error {
	return r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", bill.TenantID, bill.ID).Save(bill).Error
}

func (r *billingRepository) ReplaceMatchingResults(ctx context.Context, tenantID, billID uuid.UUID, results []domain.InvoiceMatchingResult) error {
	db := r.db(ctx).WithContext(ctx)
	if err := db.Where("tenant_id = ? AND ap_vendor_bill_id = ?", tenantID, billID).Delete(&domain.InvoiceMatchingResult{}).Error; err != nil {
		return err
	}
	if len(results) == 0 {
		return nil
	}
	return db.Create(&results).Error
}

func (r *billingRepository) SaveInvoiceEvent(ctx context.Context, event *domain.InvoiceEvent) error {
	return r.db(ctx).WithContext(ctx).Create(event).Error
}

func (r *billingRepository) ListInvoiceEvents(ctx context.Context, tenantID uuid.UUID, invoiceID uuid.UUID, limit int) ([]domain.InvoiceEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []domain.InvoiceEvent
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND invoice_id = ?", tenantID, invoiceID).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *billingRepository) SaveInvoiceApproval(ctx context.Context, approval *domain.InvoiceApproval) error {
	return r.db(ctx).WithContext(ctx).Create(approval).Error
}

func (r *billingRepository) CreateTaxRule(ctx context.Context, rule *domain.TaxRule) error {
	return r.db(ctx).WithContext(ctx).Create(rule).Error
}

func (r *billingRepository) UpdateTaxRule(ctx context.Context, rule *domain.TaxRule) error {
	return r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", rule.TenantID, rule.ID).Save(rule).Error
}

func (r *billingRepository) ListTaxRules(ctx context.Context, tenantID uuid.UUID) ([]*domain.TaxRule, error) {
	var rows []*domain.TaxRule
	err := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID).Order("priority ASC, rule_code ASC").Find(&rows).Error
	return rows, err
}

func (r *billingRepository) FindTaxRule(ctx context.Context, tenantID, id uuid.UUID) (*domain.TaxRule, error) {
	var rule domain.TaxRule
	err := r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&rule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("tax rule")
	}
	return &rule, err
}

func (r *billingRepository) FindApplicableTaxRules(ctx context.Context, tenantID uuid.UUID, customerCode, productCode, categoryCode, warehouseCode string, asOf time.Time) ([]domain.TaxRule, error) {
	var rows []domain.TaxRule
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND is_active = TRUE", tenantID).
		Where("effective_from <= ? AND (effective_to IS NULL OR effective_to >= ?)", asOf, asOf).
		Where("(customer_code IS NULL OR customer_code = '' OR customer_code = ?)", customerCode).
		Where("(product_code IS NULL OR product_code = '' OR product_code = ?)", productCode).
		Where("(category_code IS NULL OR category_code = '' OR category_code = ?)", categoryCode).
		Where("(warehouse_code IS NULL OR warehouse_code = '' OR warehouse_code = ?)", warehouseCode).
		Order("priority ASC, rate DESC").
		Find(&rows).Error
	return rows, err
}

func (r *billingRepository) CreateDiscountRule(ctx context.Context, rule *domain.DiscountRule) error {
	return r.db(ctx).WithContext(ctx).Create(rule).Error
}

func (r *billingRepository) UpdateDiscountRule(ctx context.Context, rule *domain.DiscountRule) error {
	return r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", rule.TenantID, rule.ID).Save(rule).Error
}

func (r *billingRepository) ListDiscountRules(ctx context.Context, tenantID uuid.UUID) ([]*domain.DiscountRule, error) {
	var rows []*domain.DiscountRule
	err := r.db(ctx).WithContext(ctx).Where("tenant_id = ?", tenantID).Order("priority ASC, rule_code ASC").Find(&rows).Error
	return rows, err
}

func (r *billingRepository) FindDiscountRule(ctx context.Context, tenantID, id uuid.UUID) (*domain.DiscountRule, error) {
	var rule domain.DiscountRule
	err := r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&rule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("discount rule")
	}
	return &rule, err
}

func (r *billingRepository) FindApplicableDiscountRules(ctx context.Context, tenantID uuid.UUID, customerCode, productCode, categoryCode, promoCode string, qty, amount float64, asOf time.Time) ([]domain.DiscountRule, error) {
	var rows []domain.DiscountRule
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND is_active = TRUE", tenantID).
		Where("effective_from <= ? AND (effective_to IS NULL OR effective_to >= ?)", asOf, asOf).
		Where("(customer_code IS NULL OR customer_code = '' OR customer_code = ?)", customerCode).
		Where("(product_code IS NULL OR product_code = '' OR product_code = ?)", productCode).
		Where("(category_code IS NULL OR category_code = '' OR category_code = ?)", categoryCode).
		Where("(promo_code IS NULL OR promo_code = '' OR promo_code = ?)", promoCode).
		Where("(min_qty IS NULL OR min_qty <= ?)", qty).
		Where("(min_amount IS NULL OR min_amount <= ?)", amount).
		Order("priority ASC").
		Find(&rows).Error
	return rows, err
}

func (r *billingRepository) FindExistingARCreditMemoByIdempotency(ctx context.Context, tenantID uuid.UUID, key string) (*domain.ARCreditMemo, error) {
	var memo domain.ARCreditMemo
	err := r.db(ctx).WithContext(ctx).
		Preload("Lines").
		Where("tenant_id = ? AND idempotency_key = ? AND credit_memo_status <> ?", tenantID, key, domain.CreditMemoStatusCancelled).
		First(&memo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("ar credit memo")
	}
	return &memo, err
}

func (r *billingRepository) SaveARCreditMemo(ctx context.Context, memo *domain.ARCreditMemo) error {
	return r.db(ctx).WithContext(ctx).Create(memo).Error
}

func (r *billingRepository) UpdateARCreditMemo(ctx context.Context, memo *domain.ARCreditMemo) error {
	return r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", memo.TenantID, memo.ID).Save(memo).Error
}

func (r *billingRepository) FindARCreditMemoByRef(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARCreditMemo, error) {
	var memo domain.ARCreditMemo
	q := r.db(ctx).WithContext(ctx).Preload("Lines").Where("tenant_id = ?", tenantID)
	if id, err := uuid.Parse(ref); err == nil {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("credit_memo_no = ?", ref)
	}
	err := q.First(&memo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("ar credit memo")
	}
	return &memo, err
}
