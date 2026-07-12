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

	documentdomain "github.com/rifqyar/wms-backend/internal/document/domain"
	"github.com/rifqyar/wms-backend/internal/document/renderer"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	intdomain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/oms/repository"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BillingUseCase struct {
	uow       transaction.UnitOfWork
	repo      repository.BillingRepository
	documents billingDocumentService
	log       *zap.Logger
}

type billingDocumentService interface {
	GenerateSync(context.Context, documentdomain.GenerateDocumentRequest) (documentdomain.GenerateDocumentResult, error)
	Download(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*documentdomain.DownloadFile, error)
}

type BillingPDFExport struct {
	FileName string
	Content  []byte
	MimeType string
}

func NewBillingUseCase(uow transaction.UnitOfWork, repo repository.BillingRepository, log *zap.Logger) *BillingUseCase {
	return &BillingUseCase{uow: uow, repo: repo, log: log}
}

func (uc *BillingUseCase) WithDocumentService(service billingDocumentService) *BillingUseCase {
	uc.documents = service
	return uc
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
	InboundRef        string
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
			order.OrderStatus != domain.OrderStatusPartiallyShipped &&
			order.OrderStatus != domain.OrderStatusPartiallyDelivered &&
			order.OrderStatus != domain.OrderStatusBackordered {
			return apperr.ErrValidation("sales order must be shipped or delivered before invoicing")
		}

		if existing, err := uc.repo.FindActiveARInvoiceForSalesOrder(txCtx, input.TenantID, order.ID); err == nil {
			invoice = existing
			uc.log.Warn("duplicate AR invoice generation attempt blocked",
				zap.String("tenant_id", input.TenantID.String()),
				zap.String("sales_order_id", order.ID.String()),
				zap.String("order_no", order.OrderNo),
				zap.String("invoice_no", existing.InvoiceNo),
			)
			_ = uc.saveInvoiceEvent(txCtx, input.TenantID, "AR", existing.ID, "ARInvoiceDuplicateAttemptBlocked", input.CreatedBy, map[string]any{"invoice_no": existing.InvoiceNo, "order_no": order.OrderNo, "sales_order_id": order.ID})
			return nil
		} else if !isNotFound(err) {
			return err
		}

		idempotencyKey := fmt.Sprintf("AR:%s", order.ID)
		var shipmentNo string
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
					return apperr.ErrValidation("shipment does not belong to the selected sales order")
				}
			}
			shipmentNo = shipment.ShipmentNo
		}
		if existing, err := uc.repo.FindExistingARInvoiceByIdempotency(txCtx, input.TenantID, idempotencyKey); err == nil {
			invoice = existing
			uc.log.Warn("duplicate AR invoice idempotency replay blocked",
				zap.String("tenant_id", input.TenantID.String()),
				zap.String("sales_order_id", order.ID.String()),
				zap.String("order_no", order.OrderNo),
				zap.String("invoice_no", existing.InvoiceNo),
				zap.String("idempotency_key", idempotencyKey),
			)
			_ = uc.saveInvoiceEvent(txCtx, input.TenantID, "AR", existing.ID, "ARInvoiceIdempotencyReplayBlocked", input.CreatedBy, map[string]any{"invoice_no": existing.InvoiceNo, "order_no": order.OrderNo, "idempotency_key": idempotencyKey})
			return nil
		} else if !isNotFound(err) {
			return err
		}

		lines := make([]domain.ARInvoiceLine, 0, len(order.Details))
		var subtotal, discount, tax, total float64
		for _, detail := range order.Details {
			qty := detail.ShippedQty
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
			productCode, description, uom := productSnapshotLabels(detail.ProductSnapshot)
			lines = append(lines, domain.ARInvoiceLine{
				ID: uuid.New(), TenantID: input.TenantID, SalesOrderDetailID: detail.ID,
				LineNo: detail.LineNo, ProductID: detail.ProductID, ProductCode: productCode, Description: description,
				UOM:        uom,
				ShippedQty: qty, InvoicedQty: qty,
				UnitPrice: detail.UnitPrice, DiscountAmount: lineDiscount, TaxAmount: lineTax,
				LineTotal: lineTotal, CalculationBreakdown: breakdown,
			})
			subtotal += base
			discount += lineDiscount
			tax += lineTax
			total += lineTotal
		}
		if len(lines) == 0 {
			return apperr.ErrValidation("no shipped quantities are available for invoicing")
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
			CustomerID: order.CustomerID, CustomerCode: order.CustomerCode, CustomerName: firstNonBlank(order.CustomerCode),
			SoldToCode: order.SoldToCode, ShipToCode: order.ShipToCode,
			BillingAddress:  jsonObjectOrEmpty(order.BillingAddress),
			ShippingAddress: jsonObjectOrEmpty(order.DeliveryAddress),
			InvoiceStatus:   domain.ARInvoiceStatusGenerated,
			CurrencyCode:    "IDR", SubtotalAmount: subtotal, DiscountAmount: discount, TaxAmount: tax, TotalAmount: total,
			CalculationBreakdown: breakdown, IdempotencyKey: idempotencyKey, IssuedAt: &now, CreatedBy: input.CreatedBy,
			Lines: lines,
		}
		if err := uc.repo.SaveARInvoice(txCtx, inv); err != nil {
			if isUniqueViolation(err) {
				existing, findErr := uc.repo.FindActiveARInvoiceForSalesOrder(txCtx, input.TenantID, order.ID)
				if findErr == nil {
					invoice = existing
					uc.log.Info("AR invoice insert lost uniqueness race; returning active invoice",
						zap.String("tenant_id", input.TenantID.String()),
						zap.String("sales_order_id", order.ID.String()),
						zap.String("order_no", order.OrderNo),
						zap.String("invoice_no", existing.InvoiceNo),
					)
					return nil
				}
				if !isNotFound(findErr) {
					return findErr
				}
			}
			return err
		}
		if err := uc.repo.UpdateSalesOrderBillingStatus(txCtx, input.TenantID, order.ID, domain.InvoiceStatusIssued, domain.PaymentStatusPending); err != nil {
			return err
		}
		if err := uc.saveInvoiceApproval(txCtx, input.TenantID, "AR", inv.ID, "PENDING", nil, input.CreatedBy, "AR invoice generated and awaiting finance approval", map[string]any{"invoice_no": inv.InvoiceNo, "order_no": inv.OrderNo}); err != nil {
			uc.log.Warn("failed to save invoice approval", zap.Error(err))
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
	uc.log.Info("shipment dispatched auto-invoice skipped by OMS billing policy",
		zap.String("tenant_id", record.TenantID.String()),
		zap.String("shipment_id", record.AggregateID.String()),
	)
	return nil
}

func (uc *BillingUseCase) ListARInvoices(ctx context.Context, input ListARInvoicesInput) (*ListARInvoicesOutput, error) {
	rows, total, err := uc.repo.ListARInvoices(ctx, input.TenantID, input.Limit, input.Offset, input.Status)
	return &ListARInvoicesOutput{Rows: rows, Total: total}, err
}

func (uc *BillingUseCase) GetARInvoice(ctx context.Context, tenantID uuid.UUID, ref string) (*domain.ARInvoice, error) {
	return uc.repo.FindARInvoiceByRef(ctx, tenantID, ref)
}

func (uc *BillingUseCase) ListARInvoiceEvents(ctx context.Context, tenantID uuid.UUID, ref string, limit int) ([]domain.InvoiceEvent, error) {
	invoice, err := uc.repo.FindARInvoiceByRef(ctx, tenantID, ref)
	if err != nil {
		return nil, err
	}
	return uc.repo.ListInvoiceEvents(ctx, tenantID, invoice.ID, limit)
}

func (uc *BillingUseCase) ApproveARInvoice(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.ARInvoice, error) {
	invoice, err := uc.updateARStatus(ctx, tenantID, ref, userID, domain.ARInvoiceStatusApproved, "ARInvoiceApproved", "")
	if err != nil {
		return nil, err
	}
	if uc.documents == nil || invoice.PDFDocumentID != nil {
		return invoice, nil
	}
	return uc.generateApprovedARInvoicePDF(ctx, tenantID, invoice.InvoiceNo, userID, false)
}

func (uc *BillingUseCase) CancelARInvoice(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID, reason string) (*domain.ARInvoice, error) {
	return uc.updateARStatus(ctx, tenantID, ref, userID, domain.ARInvoiceStatusCancelled, "ARInvoiceCancelled", reason)
}

func (uc *BillingUseCase) MarkARInvoicePaid(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.ARInvoice, error) {
	return uc.updateARStatus(ctx, tenantID, ref, userID, domain.ARInvoiceStatusPaid, "ARInvoicePaid", "")
}

func (uc *BillingUseCase) GenerateARInvoicePDF(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.ARInvoice, error) {
	return uc.generateApprovedARInvoicePDF(ctx, tenantID, ref, userID, false)
}

func (uc *BillingUseCase) RegenerateARInvoicePDF(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*domain.ARInvoice, error) {
	return uc.generateApprovedARInvoicePDF(ctx, tenantID, ref, userID, true)
}

func (uc *BillingUseCase) DownloadARInvoicePDF(ctx context.Context, tenantID uuid.UUID, ref string, userID uuid.UUID) (*documentdomain.DownloadFile, error) {
	invoice, err := uc.repo.FindARInvoiceByRef(ctx, tenantID, ref)
	if err != nil {
		return nil, err
	}
	if invoice.PDFDocumentID == nil {
		return nil, apperr.ErrConflict("invoice PDF has not been generated")
	}
	if uc.documents == nil {
		return nil, apperr.ErrConflict("document service is not available")
	}
	return uc.documents.Download(ctx, tenantID, *invoice.PDFDocumentID, userID)
}

func (uc *BillingUseCase) generateApprovedARInvoicePDF(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID, force bool) (*domain.ARInvoice, error) {
	if uc.documents == nil {
		return nil, apperr.ErrConflict("document service is not available")
	}
	invoice, err := uc.repo.FindARInvoiceByRef(ctx, tenantID, ref)
	if err != nil {
		return nil, err
	}
	if invoice.InvoiceStatus != domain.ARInvoiceStatusApproved {
		return nil, apperr.ErrValidation("invoice PDF can only be generated after approval")
	}
	if invoice.PDFDocumentID != nil && !force {
		return invoice, nil
	}
	if userID == nil || *userID == uuid.Nil {
		return nil, apperr.ErrBadRequest("user id is required")
	}

	now := time.Now().UTC()
	invoice.PDFStatus = documentdomain.StatusRunning
	invoice.PDFError = ""
	invoice.UpdatedAt = now
	if err := uc.repo.UpdateARInvoice(ctx, invoice); err != nil {
		return nil, err
	}

	result, err := uc.documents.GenerateSync(ctx, documentdomain.GenerateDocumentRequest{
		TenantID:      tenantID,
		ReferenceID:   invoice.ID,
		ReferenceType: "AR_INVOICE",
		DocumentType:  documentdomain.TypeSalesInvoice,
		GeneratedBy:   *userID,
	})
	if err != nil {
		invoice.PDFStatus = documentdomain.StatusFailed
		invoice.PDFError = err.Error()
		invoice.UpdatedAt = time.Now().UTC()
		_ = uc.repo.UpdateARInvoice(ctx, invoice)
		_ = uc.saveInvoiceEvent(ctx, tenantID, "AR", invoice.ID, "ARInvoicePDFGenerationFailed", userID, map[string]any{"invoice_no": invoice.InvoiceNo, "error": err.Error()})
		return nil, err
	}

	completedAt := time.Now().UTC()
	invoice.PDFDocumentID = &result.DocumentID
	invoice.PDFStatus = documentdomain.StatusCompleted
	invoice.PDFGeneratedAt = &completedAt
	invoice.PDFError = ""
	invoice.UpdatedAt = completedAt
	if err := uc.repo.UpdateARInvoice(ctx, invoice); err != nil {
		return nil, err
	}
	eventType := "ARInvoicePDFGenerated"
	if force {
		eventType = "ARInvoicePDFRegenerated"
	}
	_ = uc.saveInvoiceEvent(ctx, tenantID, "AR", invoice.ID, eventType, userID, map[string]any{"invoice_no": invoice.InvoiceNo, "document_id": result.DocumentID, "document_no": result.DocumentNo})
	return invoice, nil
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
				return apperr.ErrValidation("only draft/generated invoices can be approved")
			}
			if len(inv.Lines) == 0 {
				return apperr.ErrConflict("invoice cannot be approved because it has no product lines")
			}
			inv.ApprovedAt = &now
			inv.ApprovedBy = userID
		case domain.ARInvoiceStatusCancelled:
			if inv.InvoiceStatus == domain.ARInvoiceStatusPaid {
				return apperr.ErrValidation("paid invoices cannot be cancelled")
			}
			if strings.TrimSpace(reason) == "" {
				return apperr.ErrValidation("cancel reason is required")
			}
			inv.CancelledAt = &now
			inv.CancelledBy = userID
			inv.CancelReason = strings.TrimSpace(reason)
		case domain.ARInvoiceStatusPaid:
			if inv.InvoiceStatus != domain.ARInvoiceStatusApproved && inv.InvoiceStatus != domain.ARInvoiceStatusSent && inv.InvoiceStatus != domain.ARInvoiceStatusPartiallyPaid {
				return apperr.ErrValidation("invoice must be approved or sent before payment")
			}
			inv.PaidAt = &now
			inv.PaidAmount = inv.TotalAmount
		}
		inv.InvoiceStatus = status
		inv.UpdatedAt = now
		if err := uc.repo.UpdateARInvoice(txCtx, inv); err != nil {
			return err
		}
		if status == domain.ARInvoiceStatusPaid {
			if err := uc.repo.UpdateSalesOrderBillingStatus(txCtx, tenantID, inv.SalesOrderID, domain.InvoiceStatusPaid, domain.PaymentStatusPaid); err != nil {
				return err
			}
		}
		if approvalStatus := arApprovalStatus(status); approvalStatus != "" {
			_ = uc.saveInvoiceApproval(txCtx, tenantID, "AR", inv.ID, approvalStatus, userID, userID, reason, map[string]any{"invoice_no": inv.InvoiceNo, "invoice_status": inv.InvoiceStatus})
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
		var inbound *wmsInboundSnapshot
		if strings.TrimSpace(input.InboundRef) != "" {
			inboundHeader, err := uc.repo.FindInboundForBill(txCtx, input.TenantID, input.InboundRef)
			if err != nil {
				return err
			}
			if inboundHeader.PurchaseOrderID == nil || *inboundHeader.PurchaseOrderID != po.ID {
				return apperr.ErrBadRequest("inbound receipt does not belong to the selected purchase order")
			}
			if inboundHeader.SupplierID != nil && *inboundHeader.SupplierID != po.SupplierID {
				return apperr.ErrBadRequest("inbound supplier does not match purchase order supplier")
			}
			inbound = snapshotInbound(inboundHeader)
		}
		lines, subtotal, discount, tax, total, err := buildVendorBillLines(input.TenantID, po, inbound, input.Lines)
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
			PurchaseOrderID: po.ID, PONo: po.PONo, InboundHeaderID: inboundID(inbound), InboundNo: inboundNo(inbound),
			SupplierID: po.SupplierID, SupplierCode: po.SupplierCode, BillStatus: domain.VendorBillStatusReceived,
			MatchingStatus: domain.MatchingStatusPending, CurrencyCode: firstNonBlank(input.CurrencyCode, "IDR"),
			SubtotalAmount: subtotal, DiscountAmount: discount, TaxAmount: tax, TotalAmount: total,
			QtyTolerance: input.QtyTolerance, PriceTolerancePct: input.PriceTolerancePct, CalculationBreakdown: breakdown,
			ReceivedAt: &now, CreatedBy: input.CreatedBy, Lines: lines,
		}
		if err := uc.repo.SaveVendorBill(txCtx, vb); err != nil {
			return err
		}
		if err := uc.saveInvoiceApproval(txCtx, input.TenantID, "AP", vb.ID, "PENDING", nil, input.CreatedBy, "Vendor bill received and awaiting matching/approval", map[string]any{"bill_no": vb.BillNo, "po_no": vb.PONo}); err != nil {
			uc.log.Warn("failed to save invoice approval", zap.Error(err))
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

func (uc *BillingUseCase) ExportARInvoicePDF(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*BillingPDFExport, error) {
	invoice, err := uc.repo.FindARInvoiceByRef(ctx, tenantID, ref)
	if err != nil {
		return nil, err
	}
	content, err := renderer.NewPDFRenderer().Render(arInvoiceDocumentData(invoice), "")
	if err != nil {
		return nil, err
	}
	_ = uc.saveInvoiceEvent(ctx, tenantID, "AR", invoice.ID, "ARInvoicePDFExported", userID, map[string]any{"invoice_no": invoice.InvoiceNo})
	return &BillingPDFExport{
		FileName: exportFileName(invoice.InvoiceNo, "ar-invoice"),
		Content:  content,
		MimeType: "application/pdf",
	}, nil
}

func (uc *BillingUseCase) ExportVendorBillPDF(ctx context.Context, tenantID uuid.UUID, ref string, userID *uuid.UUID) (*BillingPDFExport, error) {
	bill, err := uc.repo.FindVendorBillByRef(ctx, tenantID, ref)
	if err != nil {
		return nil, err
	}
	content, err := renderer.NewPDFRenderer().Render(vendorBillDocumentData(bill), "")
	if err != nil {
		return nil, err
	}
	_ = uc.saveInvoiceEvent(ctx, tenantID, "AP", bill.ID, "VendorBillPDFExported", userID, map[string]any{"bill_no": bill.BillNo, "supplier_invoice_no": bill.SupplierInvoiceNo})
	return &BillingPDFExport{
		FileName: exportFileName(bill.BillNo, "vendor-bill"),
		Content:  content,
		MimeType: "application/pdf",
	}, nil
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
			if vb.MatchingStatus != domain.MatchingStatusMatched {
				return apperr.ErrValidation("vendor bill has blocking matching mismatches")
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
				return apperr.ErrValidation("vendor bill must be approved before payment")
			}
			vb.PaidAt = &now
			vb.PaidAmount = vb.TotalAmount
		}
		vb.BillStatus = status
		vb.UpdatedAt = now
		if err := uc.repo.UpdateVendorBill(txCtx, vb); err != nil {
			return err
		}
		if approvalStatus := vendorBillApprovalStatus(status); approvalStatus != "" {
			_ = uc.saveInvoiceApproval(txCtx, tenantID, "AP", vb.ID, approvalStatus, userID, userID, reason, map[string]any{"bill_no": vb.BillNo, "bill_status": vb.BillStatus, "matching_status": vb.MatchingStatus})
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
	type preparedLine struct {
		input        CalculationLineInput
		base         float64
		lineDiscount float64
		taxableBase  float64
		breakdown    map[string]any
	}

	asOf := time.Now().UTC()
	var subtotal, lineDiscountTotal, taxableBeforeHeader float64
	prepared := make([]preparedLine, 0, len(input.Lines))
	for _, line := range input.Lines {
		base := line.Qty * line.UnitPrice
		discountRules, err := uc.repo.FindApplicableDiscountRules(ctx, input.TenantID, input.CustomerCode, line.ProductCode, line.CategoryCode, input.PromoCode, line.Qty, base, asOf)
		if err != nil {
			return nil, err
		}
		ruleDiscount, discountApplications := applyDiscounts(base, discountRules, false)
		lineDiscount := clampDiscount(line.LineDiscount+ruleDiscount, base)
		taxableBase := base - lineDiscount
		subtotal += base
		lineDiscountTotal += lineDiscount
		taxableBeforeHeader += taxableBase
		prepared = append(prepared, preparedLine{
			input:        line,
			base:         base,
			lineDiscount: lineDiscount,
			taxableBase:  taxableBase,
			breakdown: map[string]any{
				"product_code":          line.ProductCode,
				"category_code":         line.CategoryCode,
				"qty":                   line.Qty,
				"unit_price":            line.UnitPrice,
				"base_amount":           base,
				"manual_line_discount":  line.LineDiscount,
				"rule_discount_amount":  ruleDiscount,
				"discount_amount":       lineDiscount,
				"discount_applications": discountApplications,
				"taxable_before_header": taxableBase,
			},
		})
	}

	headerRules, err := uc.repo.FindApplicableDiscountRules(ctx, input.TenantID, input.CustomerCode, "", "", input.PromoCode, 0, subtotal, asOf)
	if err != nil {
		return nil, err
	}
	headerRuleDiscount, headerApplications := applyDiscounts(subtotal, headerRules, true)
	headerDiscount := clampDiscount(input.HeaderDiscount+headerRuleDiscount, taxableBeforeHeader)

	var discount, tax float64
	lineBreakdowns := make([]map[string]any, 0, len(prepared))
	for idx, line := range prepared {
		headerAllocation := 0.0
		if taxableBeforeHeader > 0 {
			headerAllocation = headerDiscount * line.taxableBase / taxableBeforeHeader
			if idx == len(prepared)-1 {
				headerAllocation = headerDiscount - sumHeaderAllocations(lineBreakdowns)
			}
		}
		taxable := line.taxableBase - headerAllocation
		if taxable < 0 {
			taxable = 0
		}
		taxRules, err := uc.repo.FindApplicableTaxRules(ctx, input.TenantID, input.CustomerCode, line.input.ProductCode, line.input.CategoryCode, input.WarehouseCode, asOf)
		if err != nil {
			return nil, err
		}
		lineTax, taxApplication := applyTax(taxable, taxRules)
		lineTotalDiscount := line.lineDiscount + headerAllocation
		discount += lineTotalDiscount
		tax += lineTax
		line.breakdown["allocated_header_discount"] = headerAllocation
		line.breakdown["taxable_amount"] = taxable
		line.breakdown["tax_amount"] = lineTax
		line.breakdown["line_total"] = line.base - lineTotalDiscount + lineTax
		line.breakdown["tax_application"] = taxApplication
		lineBreakdowns = append(lineBreakdowns, line.breakdown)
	}
	total := subtotal - discount + tax
	return &CalculationResult{
		SubtotalAmount: subtotal, DiscountAmount: discount, TaxAmount: tax, TotalAmount: total,
		CalculationBreakdown: map[string]any{
			"calculated_at":                asOf.Format(time.RFC3339),
			"lines":                        lineBreakdowns,
			"manual_header_discount":       input.HeaderDiscount,
			"header_rule_discount":         headerRuleDiscount,
			"header_discount_amount":       headerDiscount,
			"header_discount_applications": headerApplications,
			"line_discount_amount":         lineDiscountTotal,
			"taxable_amount_before_header": taxableBeforeHeader,
			"taxable_amount_after_header":  taxableBeforeHeader - headerDiscount,
		},
	}, nil
}

func (uc *BillingUseCase) saveInvoiceEvent(ctx context.Context, tenantID uuid.UUID, invoiceType string, invoiceID uuid.UUID, eventType string, userID *uuid.UUID, payload map[string]any) error {
	raw, _ := json.Marshal(payload)
	if err := uc.repo.SaveInvoiceEvent(ctx, &domain.InvoiceEvent{
		ID: uuid.New(), TenantID: tenantID, InvoiceType: invoiceType, InvoiceID: invoiceID, EventType: eventType, EventPayload: raw, CreatedBy: userID,
	}); err != nil {
		return err
	}
	tx := transaction.GetTx(ctx, nil)
	if tx == nil {
		return nil
	}
	return tx.Create(&intdomain.IntegrationOutbox{
		ID: uuid.New(), TenantID: tenantID, AggregateType: invoiceType + "Invoice", AggregateID: invoiceID, EventType: eventType, EventPayload: raw,
	}).Error
}

func (uc *BillingUseCase) saveInvoiceApproval(ctx context.Context, tenantID uuid.UUID, invoiceType string, invoiceID uuid.UUID, status string, approverID, createdBy *uuid.UUID, reason string, payload map[string]any) error {
	raw, _ := json.Marshal(payload)
	var decidedAt *time.Time
	if status != "PENDING" {
		now := time.Now().UTC()
		decidedAt = &now
	}
	return uc.repo.SaveInvoiceApproval(ctx, &domain.InvoiceApproval{
		ID:              uuid.New(),
		TenantID:        tenantID,
		InvoiceType:     invoiceType,
		InvoiceID:       invoiceID,
		ApprovalStatus:  status,
		ApprovalLevel:   1,
		ApproverID:      approverID,
		DecisionReason:  strings.TrimSpace(reason),
		DecisionPayload: raw,
		DecidedAt:       decidedAt,
		CreatedBy:       createdBy,
	})
}

type wmsInboundSnapshot struct {
	ID                uuid.UUID
	InboundNo         string
	ReceivedByLine    map[int]float64
	ReceivedByProduct map[uuid.UUID]float64
}

func snapshotInbound(inbound *wmsdomain.InboundHeader) *wmsInboundSnapshot {
	if inbound == nil {
		return nil
	}
	snapshot := &wmsInboundSnapshot{
		ID:                inbound.ID,
		InboundNo:         inbound.InboundNo,
		ReceivedByLine:    make(map[int]float64, len(inbound.Details)),
		ReceivedByProduct: make(map[uuid.UUID]float64, len(inbound.Details)),
	}
	for _, detail := range inbound.Details {
		snapshot.ReceivedByLine[detail.LineNo] += detail.ReceivedQty
		snapshot.ReceivedByProduct[detail.ProductID] += detail.ReceivedQty
	}
	return snapshot
}

func inboundID(inbound *wmsInboundSnapshot) *uuid.UUID {
	if inbound == nil {
		return nil
	}
	id := inbound.ID
	return &id
}

func inboundNo(inbound *wmsInboundSnapshot) string {
	if inbound == nil {
		return ""
	}
	return inbound.InboundNo
}

func buildVendorBillLines(tenantID uuid.UUID, po *domain.PurchaseOrder, inbound *wmsInboundSnapshot, input []CreateVendorBillLineInput) ([]domain.VendorBillLine, float64, float64, float64, float64, error) {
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
		receivedQty := poLine.ReceivedQty
		receiptSource := "purchase_order_received_snapshot"
		if inbound != nil {
			receivedQty = inbound.ReceivedByLine[req.POLineNo]
			if receivedQty == 0 {
				receivedQty = inbound.ReceivedByProduct[poLine.ProductID]
			}
			receiptSource = "inbound_receipt_snapshot"
		}
		breakdown, _ = json.Marshal(map[string]any{
			"source":         "supplier_invoice_entry",
			"receipt_source": receiptSource,
			"po_line_no":     req.POLineNo,
			"base_amount":    base,
			"po_qty":         poLine.OrderedQty,
			"received_qty":   receivedQty,
		})
		lines = append(lines, domain.VendorBillLine{
			ID: uuid.New(), TenantID: tenantID, PurchaseOrderDetailID: poDetailID, LineNo: i + 1,
			ProductID: poLine.ProductID, ProductCode: firstNonBlank(req.ProductCode), POQty: poLine.OrderedQty, ReceivedQty: receivedQty,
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

func arApprovalStatus(status domain.ARInvoiceStatus) string {
	switch status {
	case domain.ARInvoiceStatusApproved:
		return "APPROVED"
	case domain.ARInvoiceStatusCancelled:
		return "REJECTED"
	default:
		return ""
	}
}

func vendorBillApprovalStatus(status domain.VendorBillStatus) string {
	switch status {
	case domain.VendorBillStatusApproved:
		return "APPROVED"
	case domain.VendorBillStatusRejected:
		return "REJECTED"
	default:
		return ""
	}
}

func applyDiscounts(base float64, rules []domain.DiscountRule, headerOnly bool) (float64, []map[string]any) {
	var total float64
	applications := make([]map[string]any, 0, len(rules))
	for _, rule := range rules {
		if headerOnly != isHeaderDiscount(rule) {
			continue
		}
		amount := rule.Amount
		if rule.Rate > 0 {
			amount += base * rule.Rate / 100
		}
		if amount <= 0 {
			continue
		}
		total += amount
		applications = append(applications, map[string]any{
			"rule_code":      rule.RuleCode,
			"rule_name":      rule.RuleName,
			"discount_type":  rule.DiscountType,
			"discount_scope": rule.DiscountScope,
			"rate":           rule.Rate,
			"amount":         amount,
			"priority":       rule.Priority,
		})
	}
	if total > base {
		return base, applications
	}
	return total, applications
}

func applyTax(amount float64, rules []domain.TaxRule) (float64, map[string]any) {
	if len(rules) == 0 {
		return amount * 0.11, map[string]any{"rule_code": "DEFAULT_PPN_11", "tax_type": "VAT", "rate": 11, "is_tax_exempt": false}
	}
	rule := rules[0]
	if rule.IsTaxExempt {
		return 0, taxApplication(rule, 0)
	}
	return amount * rule.Rate / 100, taxApplication(rule, amount*rule.Rate/100)
}

func taxApplication(rule domain.TaxRule, amount float64) map[string]any {
	return map[string]any{
		"rule_code":     rule.RuleCode,
		"rule_name":     rule.RuleName,
		"tax_type":      rule.TaxType,
		"rate":          rule.Rate,
		"is_tax_exempt": rule.IsTaxExempt,
		"amount":        amount,
		"priority":      rule.Priority,
	}
}

func isHeaderDiscount(rule domain.DiscountRule) bool {
	return strings.EqualFold(rule.DiscountScope, "HEADER")
}

func clampDiscount(discount, base float64) float64 {
	if discount < 0 {
		return 0
	}
	if discount > base {
		return base
	}
	return discount
}

func sumHeaderAllocations(lines []map[string]any) float64 {
	var sum float64
	for _, line := range lines {
		if value, ok := line["allocated_header_discount"].(float64); ok {
			sum += value
		}
	}
	return sum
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

func productSnapshotLabels(snapshot []byte) (string, string, string) {
	if len(snapshot) == 0 {
		return "", "", ""
	}
	var data map[string]any
	if err := json.Unmarshal(snapshot, &data); err != nil {
		return "", "", ""
	}
	return firstNonBlank(stringField(data, "sku_code"), stringField(data, "product_code")),
		firstNonBlank(stringField(data, "sku_name"), stringField(data, "product_name"), stringField(data, "description")),
		firstNonBlank(stringField(data, "uom"), stringField(data, "unit_of_measure"))
}

func stringField(data map[string]any, key string) string {
	value, ok := data[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "SQLSTATE 23505") ||
		strings.Contains(message, "duplicate key value violates unique constraint") ||
		strings.Contains(message, "ux_oms_ar_invoice_one_active_order") ||
		strings.Contains(message, "ar_invoices_tenant_id_idempotency_key_key")
}

func jsonObjectOrEmpty(raw []byte) []byte {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "" {
		return []byte(`{}`)
	}
	if !json.Valid(raw) {
		return []byte(`{}`)
	}
	return raw
}

type EditARInvoiceInput struct {
	TenantID     uuid.UUID
	Ref          string
	DueAt        *time.Time
	PaymentTerms *string
	Notes        *string
	Lines        []EditARInvoiceLineInput
	UserID       *uuid.UUID
}

type EditARInvoiceLineInput struct {
	ID             uuid.UUID
	InvoicedQty    float64
	UnitPrice      float64
	DiscountAmount float64
	TaxAmount      float64
}

func (uc *BillingUseCase) EditARInvoice(ctx context.Context, input EditARInvoiceInput) (*domain.ARInvoice, error) {
	var invoice *domain.ARInvoice
	err := uc.uow.Do(ctx, func(txCtx context.Context) error {
		inv, err := uc.repo.FindARInvoiceByRef(txCtx, input.TenantID, input.Ref)
		if err != nil {
			return err
		}
		if inv.InvoiceStatus != domain.ARInvoiceStatusGenerated && inv.InvoiceStatus != domain.ARInvoiceStatusDraft {
			return apperr.ErrValidation("only draft/generated invoices can be edited")
		}
		lineByID := make(map[uuid.UUID]*domain.ARInvoiceLine, len(inv.Lines))
		for i := range inv.Lines {
			lineByID[inv.Lines[i].ID] = &inv.Lines[i]
		}

		for _, edited := range input.Lines {
			line, ok := lineByID[edited.ID]
			if !ok {
				return apperr.ErrValidation("invoice line does not belong to invoice")
			}
			if edited.InvoicedQty < 0 || edited.UnitPrice < 0 || edited.DiscountAmount < 0 || edited.TaxAmount < 0 {
				return apperr.ErrValidation("invoice line amounts cannot be negative")
			}
			line.InvoicedQty = edited.InvoicedQty
			line.UnitPrice = edited.UnitPrice
			line.DiscountAmount = edited.DiscountAmount
			line.TaxAmount = edited.TaxAmount
			line.LineTotal = edited.InvoicedQty*edited.UnitPrice - edited.DiscountAmount + edited.TaxAmount
			if line.LineTotal < 0 {
				return apperr.ErrValidation("invoice line total cannot be negative")
			}
			if err := uc.repo.UpdateARInvoiceLine(txCtx, line); err != nil {
				return err
			}
		}

		var subtotal, discount, tax float64
		for _, line := range inv.Lines {
			subtotal += line.InvoicedQty * line.UnitPrice
			discount += line.DiscountAmount
			tax += line.TaxAmount
		}
		inv.SubtotalAmount = subtotal
		inv.DiscountAmount = discount
		inv.TaxAmount = tax
		inv.TotalAmount = subtotal - discount + tax
		if input.DueAt != nil {
			inv.DueAt = input.DueAt
		}
		if input.PaymentTerms != nil {
			inv.PaymentTerms = strings.TrimSpace(*input.PaymentTerms)
		}
		if input.Notes != nil {
			inv.Notes = strings.TrimSpace(*input.Notes)
		}
		inv.UpdatedAt = time.Now().UTC()
		if err := uc.repo.UpdateARInvoice(txCtx, inv); err != nil {
			return err
		}
		_ = uc.saveInvoiceEvent(txCtx, input.TenantID, "AR", inv.ID, "ARInvoiceEdited", input.UserID, map[string]any{"invoice_no": inv.InvoiceNo, "discount_amount": inv.DiscountAmount, "tax_amount": inv.TaxAmount, "total_amount": inv.TotalAmount})
		invoice = inv
		return nil
	})
	return invoice, err
}

func arInvoiceDocumentData(invoice *domain.ARInvoice) documentdomain.DocumentData {
	lines := make([]documentdomain.DocumentLine, 0, len(invoice.Lines))
	for _, line := range invoice.Lines {
		lines = append(lines, documentdomain.DocumentLine{
			LineNo:         line.LineNo,
			ProductCode:    line.ProductCode,
			Description:    line.Description,
			UOM:            line.UOM,
			Quantity:       line.InvoicedQty,
			UnitPrice:      line.UnitPrice,
			DiscountAmount: line.DiscountAmount,
			TaxAmount:      line.TaxAmount,
			LineTotal:      line.LineTotal,
		})
	}
	invoiceDate := dateValue(invoice.IssuedAt)
	if invoiceDate == "-" && !invoice.CreatedAt.IsZero() {
		invoiceDate = invoice.CreatedAt.UTC().Format("2006-01-02")
	}
	return documentdomain.DocumentData{
		DocumentType: documentdomain.TypeSalesInvoice,
		DocumentNo:   invoice.InvoiceNo,
		Title:        "AR Invoice",
		ReferenceNo:  invoice.OrderNo,
		PartyCode:    firstNonBlank(invoice.BillToCode, invoice.CustomerCode),
		PartyName:    firstNonBlank(invoice.CustomerName, invoice.CustomerCode),
		CurrencyCode: invoice.CurrencyCode,
		TotalAmount:  invoice.TotalAmount,
		Header: map[string]any{
			"company_name":        "WMS Billing",
			"company_tagline":     "Order-to-cash document",
			"company_footer":      "This AR Invoice is generated from approved OMS billing data.",
			"invoice_no":          invoice.InvoiceNo,
			"invoice_status":      invoice.InvoiceStatus,
			"tenant_id":           invoice.TenantID,
			"customer_code":       invoice.CustomerCode,
			"customer_name":       firstNonBlank(invoice.CustomerName, invoice.CustomerCode),
			"bill_to":             firstNonBlank(invoice.BillToCode, invoice.CustomerCode),
			"sold_to":             emptyDash(invoice.SoldToCode),
			"ship_to":             firstNonBlank(invoice.ShipToCode, invoice.CustomerCode),
			"bill_to_address":     addressLines(invoice.BillingAddress),
			"ship_to_address":     addressLines(invoice.ShippingAddress),
			"sales_order":         invoice.OrderNo,
			"shipment_no":         emptyDash(invoice.ShipmentNo),
			"invoice_date":        invoiceDate,
			"due_date":            dateValue(invoice.DueAt),
			"subtotal":            invoice.SubtotalAmount,
			"discount":            invoice.DiscountAmount,
			"tax":                 invoice.TaxAmount,
			"grand_total":         invoice.TotalAmount,
			"amount_words":        amountWords(invoice.CurrencyCode, invoice.TotalAmount),
			"payment_terms":       emptyDash(invoice.PaymentTerms),
			"payment_instruction": "Please pay according to the agreed payment terms and include the invoice number as payment reference.",
			"terms":               "Goods and services are billed according to the approved sales order, shipment confirmation, and commercial billing calculation.",
			"due_at":              dateValue(invoice.DueAt),
			"notes":               emptyDash(invoice.Notes),
			"signature":           "Prepared by Finance / Approved signatory",
			"qr_reference":        invoice.InvoiceNo,
			"paid":                invoice.PaidAmount,
			"issued_at":           invoice.IssuedAt,
		},
		Lines: lines,
	}
}

func vendorBillDocumentData(bill *domain.VendorBill) documentdomain.DocumentData {
	lines := make([]documentdomain.DocumentLine, 0, len(bill.Lines))
	for _, line := range bill.Lines {
		lines = append(lines, documentdomain.DocumentLine{
			LineNo:      line.LineNo,
			ProductCode: line.ProductCode,
			Description: line.Description,
			Quantity:    line.InvoiceQty,
			UnitPrice:   line.InvoiceUnitPrice,
			LineTotal:   line.LineTotal,
		})
	}
	return documentdomain.DocumentData{
		DocumentType: "VENDOR_BILL",
		DocumentNo:   bill.BillNo,
		Title:        "AP Vendor Bill",
		ReferenceNo:  bill.SupplierInvoiceNo,
		PartyCode:    bill.SupplierCode,
		CurrencyCode: bill.CurrencyCode,
		TotalAmount:  bill.TotalAmount,
		Header: map[string]any{
			"po_no":           bill.PONo,
			"inbound_no":      emptyDash(bill.InboundNo),
			"bill_status":     bill.BillStatus,
			"matching_status": bill.MatchingStatus,
			"subtotal":        bill.SubtotalAmount,
			"discount":        bill.DiscountAmount,
			"tax":             bill.TaxAmount,
			"paid":            bill.PaidAmount,
			"received_at":     bill.ReceivedAt,
		},
		Lines: lines,
	}
}

func exportFileName(documentNo, fallback string) string {
	name := strings.ToLower(strings.TrimSpace(documentNo))
	if name == "" {
		name = fallback
	}
	replacer := strings.NewReplacer("/", "-", "\\", "-", " ", "-", ":", "-", "_", "-")
	return replacer.Replace(name) + ".pdf"
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func dateValue(value *time.Time) string {
	if value == nil {
		return "-"
	}
	return value.UTC().Format("2006-01-02")
}

func addressLines(raw []byte) []string {
	if len(raw) == 0 || string(raw) == "{}" || string(raw) == "null" {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		text := strings.TrimSpace(string(raw))
		if text == "" || text == "{}" || text == "null" {
			return nil
		}
		return []string{text}
	}
	lines := make([]string, 0, 6)
	switch v := value.(type) {
	case map[string]any:
		for _, key := range []string{"name", "contact_name", "company", "address_line1", "address_line_1", "address1", "address", "street", "address_line2", "address_line_2", "address2", "city", "province", "state", "postal_code", "zip_code", "country", "phone"} {
			if text := strings.TrimSpace(fmt.Sprint(v[key])); text != "" && text != "<nil>" {
				lines = append(lines, text)
			}
		}
	case []any:
		for _, item := range v {
			if text := strings.TrimSpace(fmt.Sprint(item)); text != "" && text != "<nil>" {
				lines = append(lines, text)
			}
		}
	case string:
		for _, line := range strings.Split(v, "\n") {
			if text := strings.TrimSpace(line); text != "" {
				lines = append(lines, text)
			}
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return lines
}

func amountWords(currency string, amount float64) string {
	whole := int64(math.Floor(amount + 0.00001))
	cents := int64(math.Round((amount - float64(whole)) * 100))
	if cents > 0 {
		return fmt.Sprintf("%s %s and %02d/100", strings.TrimSpace(currency), numberWords(whole), cents)
	}
	return fmt.Sprintf("%s %s only", strings.TrimSpace(currency), numberWords(whole))
}

func numberWords(n int64) string {
	if n == 0 {
		return "zero"
	}
	units := []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens := []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	var chunk func(int64) string
	chunk = func(v int64) string {
		parts := []string{}
		if v >= 100 {
			parts = append(parts, units[v/100]+" hundred")
			v %= 100
		}
		if v >= 20 {
			word := tens[v/10]
			if v%10 > 0 {
				word += "-" + units[v%10]
			}
			parts = append(parts, word)
		} else if v > 0 {
			parts = append(parts, units[v])
		}
		return strings.Join(parts, " ")
	}
	scales := []struct {
		value int64
		name  string
	}{
		{1_000_000_000, "billion"},
		{1_000_000, "million"},
		{1_000, "thousand"},
	}
	parts := []string{}
	for _, scale := range scales {
		if n >= scale.value {
			parts = append(parts, chunk(n/scale.value)+" "+scale.name)
			n %= scale.value
		}
	}
	if n > 0 {
		parts = append(parts, chunk(n))
	}
	return strings.Join(parts, " ")
}
