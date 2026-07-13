package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	intdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

func TestApplyDiscountsSeparatesHeaderAndLineRules(t *testing.T) {
	rules := []domain.DiscountRule{
		{RuleCode: "LINE10", RuleName: "Line 10", DiscountType: "PERCENT", DiscountScope: "LINE", Rate: 10, Priority: 10},
		{RuleCode: "HDR5", RuleName: "Header 5", DiscountType: "PERCENT", DiscountScope: "HEADER", Rate: 5, Priority: 20},
	}

	lineDiscount, lineApplications := applyDiscounts(1000, rules, false)
	if lineDiscount != 100 {
		t.Fatalf("expected line discount 100, got %v", lineDiscount)
	}
	if len(lineApplications) != 1 || lineApplications[0]["rule_code"] != "LINE10" {
		t.Fatalf("expected only LINE10 application, got %#v", lineApplications)
	}

	headerDiscount, headerApplications := applyDiscounts(1000, rules, true)
	if headerDiscount != 50 {
		t.Fatalf("expected header discount 50, got %v", headerDiscount)
	}
	if len(headerApplications) != 1 || headerApplications[0]["rule_code"] != "HDR5" {
		t.Fatalf("expected only HDR5 application, got %#v", headerApplications)
	}
}

func TestApplyTaxDefaultsAndExemption(t *testing.T) {
	defaultTax, defaultApplication := applyTax(1000, nil)
	if defaultTax != 110 {
		t.Fatalf("expected default PPN 11 tax of 110, got %v", defaultTax)
	}
	if defaultApplication["rule_code"] != "DEFAULT_PPN_11" {
		t.Fatalf("expected DEFAULT_PPN_11 application, got %#v", defaultApplication)
	}

	exemptTax, exemptApplication := applyTax(1000, []domain.TaxRule{{RuleCode: "EXEMPT", IsTaxExempt: true, Rate: 12}})
	if exemptTax != 0 {
		t.Fatalf("expected exempt tax 0, got %v", exemptTax)
	}
	if exemptApplication["is_tax_exempt"] != true {
		t.Fatalf("expected exempt application, got %#v", exemptApplication)
	}
}

func TestGenerateARInvoiceReturnsExistingActiveInvoiceForSalesOrder(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	existing := &domain.ARInvoice{
		ID:            uuid.New(),
		TenantID:      tenantID,
		InvoiceNo:     "ARINV-2026-000001",
		SalesOrderID:  orderID,
		OrderNo:       "SO-001",
		InvoiceStatus: domain.ARInvoiceStatusGenerated,
	}
	repo := &fakeBillingRepo{
		order: &domain.SalesOrder{
			ID:          orderID,
			TenantID:    tenantID,
			OrderNo:     "SO-001",
			OrderStatus: domain.OrderStatusShipped,
		},
		activeInvoice: existing,
	}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	out, err := uc.GenerateARInvoice(context.Background(), GenerateARInvoiceInput{TenantID: tenantID, OrderRef: "SO-001"})
	if err != nil {
		t.Fatalf("GenerateARInvoice returned error: %v", err)
	}
	if out != existing {
		t.Fatalf("expected existing invoice to be returned")
	}
	if repo.savedInvoice != nil {
		t.Fatalf("expected no new invoice to be saved")
	}
}

func TestGenerateARInvoiceCopiesProductSnapshotToLines(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	lineID := uuid.New()
	productID := uuid.New()
	snapshot, _ := json.Marshal(map[string]any{
		"sku_code": "SKU-001",
		"sku_name": "Frozen Chicken",
		"uom":      "PCS",
	})
	billingAddress := []byte(`{"street":"Billing Street"}`)
	shippingAddress := []byte(`{"street":"Shipping Street"}`)
	repo := &fakeBillingRepo{
		order: &domain.SalesOrder{
			ID:              orderID,
			TenantID:        tenantID,
			OrderNo:         "SO-002",
			CustomerID:      uuid.New(),
			CustomerCode:    "CUST-001",
			SoldToCode:      "SOLD-001",
			ShipToCode:      "SHIP-001",
			BillToCode:      "BILL-001",
			BillingAddress:  billingAddress,
			DeliveryAddress: shippingAddress,
			OrderStatus:     domain.OrderStatusShipped,
			Details: []domain.SalesOrderDetail{{
				ID:              lineID,
				TenantID:        tenantID,
				SalesOrderID:    orderID,
				LineNo:          1,
				ProductID:       productID,
				ProductSnapshot: snapshot,
				OrderedQty:      5,
				ShippedQty:      5,
				UnitPrice:       100,
				TaxAmount:       55,
			}},
		},
		notFoundActive: true,
		notFoundByKey:  true,
		nextNumber:     "ARINV-2026-000002",
	}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	out, err := uc.GenerateARInvoice(context.Background(), GenerateARInvoiceInput{TenantID: tenantID, OrderRef: "SO-002"})
	if err != nil {
		t.Fatalf("GenerateARInvoice returned error: %v", err)
	}
	if out == nil || repo.savedInvoice == nil {
		t.Fatalf("expected invoice to be saved")
	}
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 invoice line, got %d", len(out.Lines))
	}
	line := out.Lines[0]
	if line.ProductCode != "SKU-001" || line.Description != "Frozen Chicken" {
		t.Fatalf("expected product snapshot copied to invoice line, got code=%q description=%q", line.ProductCode, line.Description)
	}
	if line.UOM != "PCS" {
		t.Fatalf("expected UOM snapshot copied to invoice line, got %q", line.UOM)
	}
	if line.ShipmentDetailID != nil {
		t.Fatalf("default one-invoice-per-SO policy should not scope invoice lines to shipment details")
	}
	if out.BillToCode != "BILL-001" || out.SoldToCode != "SOLD-001" || out.ShipToCode != "SHIP-001" {
		t.Fatalf("expected party role snapshots copied, got bill=%q sold=%q ship=%q", out.BillToCode, out.SoldToCode, out.ShipToCode)
	}
	if string(out.BillingAddress) != string(billingAddress) || string(out.ShippingAddress) != string(shippingAddress) {
		t.Fatalf("expected address snapshots copied, got billing=%s shipping=%s", out.BillingAddress, out.ShippingAddress)
	}
}

func TestGenerateARInvoiceRetryReturnsSingleInvoice(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	repo := &fakeBillingRepo{
		order:          shippedOrder(tenantID, orderID, "SO-003"),
		notFoundActive: true,
		notFoundByKey:  true,
		nextNumber:     "ARINV-2026-000003",
	}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	first, err := uc.GenerateARInvoice(context.Background(), GenerateARInvoiceInput{TenantID: tenantID, OrderRef: "SO-003"})
	if err != nil {
		t.Fatalf("first GenerateARInvoice returned error: %v", err)
	}
	if first == nil {
		t.Fatal("expected first invoice")
	}

	repo.notFoundActive = false
	repo.notFoundByKey = false
	second, err := uc.GenerateARInvoice(context.Background(), GenerateARInvoiceInput{TenantID: tenantID, OrderRef: "SO-003"})
	if err != nil {
		t.Fatalf("second GenerateARInvoice returned error: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("expected retry to return first invoice, got %s want %s", second.ID, first.ID)
	}
	if repo.saveCount != 1 {
		t.Fatalf("expected exactly 1 saved invoice, got %d", repo.saveCount)
	}
}

func TestGenerateARInvoiceAllowsRegenerationAfterCancelledInvoice(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	cancelled := &domain.ARInvoice{
		ID:            uuid.New(),
		TenantID:      tenantID,
		InvoiceNo:     "ARINV-2026-CANCELLED",
		SalesOrderID:  orderID,
		OrderNo:       "SO-REGEN",
		InvoiceStatus: domain.ARInvoiceStatusCancelled,
	}
	repo := &fakeBillingRepo{
		order:         shippedOrder(tenantID, orderID, "SO-REGEN"),
		activeInvoice: cancelled,
		nextNumber:    "ARINV-2026-REGEN",
	}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	out, err := uc.GenerateARInvoice(context.Background(), GenerateARInvoiceInput{TenantID: tenantID, OrderRef: "SO-REGEN"})
	if err != nil {
		t.Fatalf("GenerateARInvoice returned error: %v", err)
	}
	if out == nil || out.ID == cancelled.ID {
		t.Fatalf("expected a new invoice after cancellation, got %#v", out)
	}
	if repo.saveCount != 1 {
		t.Fatalf("expected one new invoice save, got %d", repo.saveCount)
	}
}

func TestGenerateARInvoiceUniqueViolationReturnsExistingInvoice(t *testing.T) {
	tenantID := uuid.New()
	orderID := uuid.New()
	existing := &domain.ARInvoice{
		ID:            uuid.New(),
		TenantID:      tenantID,
		InvoiceNo:     "ARINV-2026-000004",
		SalesOrderID:  orderID,
		OrderNo:       "SO-004",
		InvoiceStatus: domain.ARInvoiceStatusGenerated,
	}
	repo := &fakeBillingRepo{
		order:          shippedOrder(tenantID, orderID, "SO-004"),
		activeInvoice:  existing,
		notFoundActive: true,
		notFoundByKey:  true,
		saveErr:        errors.New(`ERROR: duplicate key value violates unique constraint "ux_oms_ar_invoice_one_active_order" (SQLSTATE 23505)`),
	}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	out, err := uc.GenerateARInvoice(context.Background(), GenerateARInvoiceInput{TenantID: tenantID, OrderRef: "SO-004"})
	if err != nil {
		t.Fatalf("GenerateARInvoice returned error: %v", err)
	}
	if out.ID != existing.ID {
		t.Fatalf("expected existing invoice after unique violation, got %s want %s", out.ID, existing.ID)
	}
	if repo.saveCount != 1 {
		t.Fatalf("expected one save attempt, got %d", repo.saveCount)
	}
}

func TestHandleShipmentDispatchedDoesNotAutoGenerateInvoice(t *testing.T) {
	repo := &fakeBillingRepo{}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	err := uc.HandleShipmentDispatched(context.Background(), &intdomain.IntegrationOutbox{
		TenantID:    uuid.New(),
		AggregateID: uuid.New(),
	})
	if err != nil {
		t.Fatalf("HandleShipmentDispatched returned error: %v", err)
	}
	if repo.saveCount != 0 {
		t.Fatalf("shipment event must not auto-generate invoices, save count %d", repo.saveCount)
	}
}

func TestApproveARInvoicePreservesProductLines(t *testing.T) {
	tenantID := uuid.New()
	invoiceID := uuid.New()
	lineID := uuid.New()
	repo := &fakeBillingRepo{
		activeInvoice: &domain.ARInvoice{
			ID:            invoiceID,
			TenantID:      tenantID,
			InvoiceNo:     "ARINV-2026-000005",
			SalesOrderID:  uuid.New(),
			OrderNo:       "SO-005",
			InvoiceStatus: domain.ARInvoiceStatusGenerated,
			Lines: []domain.ARInvoiceLine{{
				ID:          lineID,
				TenantID:    tenantID,
				ARInvoiceID: invoiceID,
				LineNo:      1,
				ProductCode: "SKU-005",
				Description: "Preserved Product",
				UOM:         "BOX",
				InvoicedQty: 2,
			}},
		},
	}
	uc := NewBillingUseCase(fakeUOW{}, repo, zap.NewNop())

	out, err := uc.ApproveARInvoice(context.Background(), tenantID, "ARINV-2026-000005", nil)
	if err != nil {
		t.Fatalf("ApproveARInvoice returned error: %v", err)
	}
	if out.InvoiceStatus != domain.ARInvoiceStatusApproved {
		t.Fatalf("expected invoice approved, got %s", out.InvoiceStatus)
	}
	if len(out.Lines) != 1 {
		t.Fatalf("expected approved invoice to keep lines, got %d", len(out.Lines))
	}
	line := out.Lines[0]
	if line.ProductCode != "SKU-005" || line.Description != "Preserved Product" || line.UOM != "BOX" {
		t.Fatalf("expected line snapshot preserved after approve, got %#v", line)
	}
	if repo.updatedInvoice == nil || len(repo.updatedInvoice.Lines) != 1 {
		t.Fatalf("expected repository update to receive invoice with lines preserved")
	}
}

type fakeUOW struct{}

func (fakeUOW) Do(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeBillingRepo struct {
	order          *domain.SalesOrder
	activeInvoice  *domain.ARInvoice
	savedInvoice   *domain.ARInvoice
	updatedInvoice *domain.ARInvoice
	nextNumber     string
	notFoundActive bool
	notFoundByKey  bool
	saveErr        error
	saveCount      int
}

func (r *fakeBillingRepo) NextDocumentNumber(context.Context, uuid.UUID, string, string, time.Time) (string, error) {
	if r.nextNumber != "" {
		return r.nextNumber, nil
	}
	return "ARINV-TEST-000001", nil
}

func (r *fakeBillingRepo) FindSalesOrderForInvoice(context.Context, uuid.UUID, string) (*domain.SalesOrder, error) {
	if r.order == nil {
		return nil, apperr.ErrNotFound("sales order")
	}
	return r.order, nil
}

func (r *fakeBillingRepo) FindSalesOrderForShipment(context.Context, uuid.UUID, uuid.UUID) (*domain.SalesOrder, error) {
	if r.order == nil {
		return nil, apperr.ErrNotFound("sales order")
	}
	return r.order, nil
}

func (r *fakeBillingRepo) FindShipmentForInvoice(context.Context, uuid.UUID, uuid.UUID) (*wmsdomain.WmsShipment, error) {
	return &wmsdomain.WmsShipment{ID: uuid.New(), ShipmentNo: "SHP-001"}, nil
}

func (r *fakeBillingRepo) FindShipmentInvoiceLineSources(context.Context, uuid.UUID, uuid.UUID) ([]repository.ShipmentInvoiceLineSource, error) {
	return nil, nil
}

func (r *fakeBillingRepo) FindExistingARInvoiceByIdempotency(context.Context, uuid.UUID, string) (*domain.ARInvoice, error) {
	if r.notFoundByKey {
		return nil, apperr.ErrNotFound("ar invoice")
	}
	if r.activeInvoice != nil {
		if r.activeInvoice.InvoiceStatus == domain.ARInvoiceStatusCancelled {
			return nil, apperr.ErrNotFound("ar invoice")
		}
		return r.activeInvoice, nil
	}
	return nil, apperr.ErrNotFound("ar invoice")
}

func (r *fakeBillingRepo) FindActiveARInvoiceForSalesOrder(context.Context, uuid.UUID, uuid.UUID) (*domain.ARInvoice, error) {
	if r.notFoundActive || r.activeInvoice == nil {
		r.notFoundActive = false
		return nil, apperr.ErrNotFound("ar invoice")
	}
	if r.activeInvoice.InvoiceStatus == domain.ARInvoiceStatusCancelled {
		return nil, apperr.ErrNotFound("ar invoice")
	}
	return r.activeInvoice, nil
}

func (r *fakeBillingRepo) SaveARInvoice(_ context.Context, invoice *domain.ARInvoice) error {
	r.saveCount++
	if r.saveErr != nil {
		return r.saveErr
	}
	r.savedInvoice = invoice
	r.activeInvoice = invoice
	r.notFoundActive = false
	r.notFoundByKey = false
	return nil
}

func (r *fakeBillingRepo) ListARInvoices(context.Context, uuid.UUID, int, int, *domain.ARInvoiceStatus) ([]*domain.ARInvoice, int64, error) {
	return nil, 0, nil
}

func (r *fakeBillingRepo) FindARInvoiceByRef(context.Context, uuid.UUID, string) (*domain.ARInvoice, error) {
	return r.activeInvoice, nil
}

func (r *fakeBillingRepo) UpdateARInvoice(_ context.Context, invoice *domain.ARInvoice) error {
	r.updatedInvoice = invoice
	r.activeInvoice = invoice
	return nil
}
func (r *fakeBillingRepo) UpdateARInvoiceLine(context.Context, *domain.ARInvoiceLine) error {
	return nil
}
func (r *fakeBillingRepo) UpdateSalesOrderBillingStatus(context.Context, uuid.UUID, uuid.UUID, domain.InvoiceStatus, domain.PaymentStatus) error {
	return nil
}
func (r *fakeBillingRepo) FindPurchaseOrderForBill(context.Context, uuid.UUID, string) (*domain.PurchaseOrder, error) {
	return nil, apperr.ErrNotFound("purchase order")
}
func (r *fakeBillingRepo) FindInboundForBill(context.Context, uuid.UUID, string) (*wmsdomain.InboundHeader, error) {
	return nil, apperr.ErrNotFound("inbound")
}
func (r *fakeBillingRepo) SaveVendorBill(context.Context, *domain.VendorBill) error { return nil }
func (r *fakeBillingRepo) ListVendorBills(context.Context, uuid.UUID, int, int, *domain.VendorBillStatus) ([]*domain.VendorBill, int64, error) {
	return nil, 0, nil
}
func (r *fakeBillingRepo) FindVendorBillByRef(context.Context, uuid.UUID, string) (*domain.VendorBill, error) {
	return nil, apperr.ErrNotFound("vendor bill")
}
func (r *fakeBillingRepo) UpdateVendorBill(context.Context, *domain.VendorBill) error { return nil }
func (r *fakeBillingRepo) ReplaceMatchingResults(context.Context, uuid.UUID, uuid.UUID, []domain.InvoiceMatchingResult) error {
	return nil
}
func (r *fakeBillingRepo) SaveInvoiceEvent(context.Context, *domain.InvoiceEvent) error { return nil }
func (r *fakeBillingRepo) ListInvoiceEvents(context.Context, uuid.UUID, uuid.UUID, int) ([]domain.InvoiceEvent, error) {
	return nil, nil
}
func (r *fakeBillingRepo) SaveInvoiceApproval(context.Context, *domain.InvoiceApproval) error {
	return nil
}
func (r *fakeBillingRepo) CreateTaxRule(context.Context, *domain.TaxRule) error { return nil }
func (r *fakeBillingRepo) UpdateTaxRule(context.Context, *domain.TaxRule) error { return nil }
func (r *fakeBillingRepo) ListTaxRules(context.Context, uuid.UUID) ([]*domain.TaxRule, error) {
	return nil, nil
}
func (r *fakeBillingRepo) FindTaxRule(context.Context, uuid.UUID, uuid.UUID) (*domain.TaxRule, error) {
	return nil, apperr.ErrNotFound("tax rule")
}
func (r *fakeBillingRepo) FindApplicableTaxRules(context.Context, uuid.UUID, string, string, string, string, time.Time) ([]domain.TaxRule, error) {
	return nil, nil
}
func (r *fakeBillingRepo) CreateDiscountRule(context.Context, *domain.DiscountRule) error { return nil }
func (r *fakeBillingRepo) UpdateDiscountRule(context.Context, *domain.DiscountRule) error { return nil }
func (r *fakeBillingRepo) ListDiscountRules(context.Context, uuid.UUID) ([]*domain.DiscountRule, error) {
	return nil, nil
}
func (r *fakeBillingRepo) FindDiscountRule(context.Context, uuid.UUID, uuid.UUID) (*domain.DiscountRule, error) {
	return nil, apperr.ErrNotFound("discount rule")
}
func (r *fakeBillingRepo) FindApplicableDiscountRules(context.Context, uuid.UUID, string, string, string, string, float64, float64, time.Time) ([]domain.DiscountRule, error) {
	return nil, nil
}
func (r *fakeBillingRepo) FindExistingARCreditMemoByIdempotency(context.Context, uuid.UUID, string) (*domain.ARCreditMemo, error) {
	return nil, apperr.ErrNotFound("ar credit memo")
}
func (r *fakeBillingRepo) SaveARCreditMemo(context.Context, *domain.ARCreditMemo) error   { return nil }
func (r *fakeBillingRepo) UpdateARCreditMemo(context.Context, *domain.ARCreditMemo) error { return nil }
func (r *fakeBillingRepo) FindARCreditMemoByRef(context.Context, uuid.UUID, string) (*domain.ARCreditMemo, error) {
	return nil, apperr.ErrNotFound("ar credit memo")
}

var _ repository.BillingRepository = (*fakeBillingRepo)(nil)

func shippedOrder(tenantID, orderID uuid.UUID, orderNo string) *domain.SalesOrder {
	lineID := uuid.New()
	productID := uuid.New()
	snapshot, _ := json.Marshal(map[string]any{"sku_code": "SKU-TEST", "sku_name": "Test Product", "uom": "PCS"})
	return &domain.SalesOrder{
		ID:           orderID,
		TenantID:     tenantID,
		OrderNo:      orderNo,
		CustomerID:   uuid.New(),
		CustomerCode: "CUST-TEST",
		OrderStatus:  domain.OrderStatusShipped,
		Details: []domain.SalesOrderDetail{{
			ID:              lineID,
			TenantID:        tenantID,
			SalesOrderID:    orderID,
			LineNo:          1,
			ProductID:       productID,
			ProductSnapshot: snapshot,
			OrderedQty:      1,
			ShippedQty:      1,
			UnitPrice:       100,
		}},
	}
}
