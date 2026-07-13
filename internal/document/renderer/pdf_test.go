package renderer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rifqyar/wms-backend/internal/document/domain"
)

func TestSalesInvoicePDFContainsRequiredFields(t *testing.T) {
	data := invoiceDocumentData(3)
	content, err := NewPDFRenderer().Render(data, "")
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if !bytes.HasPrefix(content, []byte("%PDF-1.4")) {
		t.Fatalf("expected PDF header, got %q", content[:8])
	}
	writeSamplePDF(t, "ar_invoice_sample.pdf", content)
	text := string(content)
	required := []string{
		"AR Invoice",
		"Invoice No: ARINV-2026-000001",
		"BILL TO",
		"SHIP TO",
		"SALES ORDER",
		"SHIPMENT",
		"SKU-001",
		"Long product name",
		"PCS",
		"Subtotal",
		"Grand Total",
		"Amount in words",
		"Payment Instruction",
		"Notes / Terms",
		"Page 1 of 1",
	}
	for _, value := range required {
		if !strings.Contains(text, value) {
			t.Fatalf("expected PDF content to contain %q", value)
		}
	}
	for _, forbidden := range []string{"undefined", "<nil>", "null"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("PDF content must not contain %q", forbidden)
		}
	}
}

func writeSamplePDF(t *testing.T, name string, content []byte) {
	t.Helper()
	if os.Getenv("WRITE_SAMPLE_PDF") != "true" {
		return
	}
	dir := filepath.Join("..", "..", "..", "tmp", "pdfs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create sample PDF dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
		t.Fatalf("write sample PDF: %v", err)
	}
}

func TestSalesInvoicePDFSupportsMultipageLines(t *testing.T) {
	content, err := NewPDFRenderer().Render(invoiceDocumentData(55), "")
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	text := string(content)
	if pages := strings.Count(text, "/Type /Page /Parent"); pages < 2 {
		t.Fatalf("expected multipage PDF, got %d page(s)", pages)
	}
	if !strings.Contains(text, "Page 1 of") || !strings.Contains(text, "Page 2 of") {
		t.Fatalf("expected page numbering in multipage invoice")
	}
	if !strings.Contains(text, "SKU-055") {
		t.Fatalf("expected last line item to be present")
	}
}

func TestPackingListPDFUsesEnterpriseOperationalLayout(t *testing.T) {
	content, err := NewPDFRenderer().Render(domain.DocumentData{
		DocumentType: domain.TypePackingList,
		DocumentNo:   "PL-20260713-effc9e56",
		Title:        "Packing List",
		ReferenceNo:  "PK-20260712-95100",
		Header: map[string]any{
			"company_name":     "Warehouse Operations",
			"document_purpose": "Warehouse packing confirmation",
		},
		Lines: []domain.DocumentLine{
			{LineNo: 1, ProductCode: "FRZ-AYAM-UTUH-001", Description: "Ayam Utuh Beku 1kg", UOM: "CTN", Quantity: 80},
			{LineNo: 2, ProductCode: "FRZ-DAGING-SAPI-001", Description: "Daging Sapi Beku 500g", UOM: "CTN", Quantity: 15},
		},
	}, "")
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	text := string(content)
	required := []string{
		"PACKING LIST",
		"Document No: PL-20260713-effc9e56",
		"DOCUMENT CONTROL",
		"TOTAL QUANTITY",
		"FRZ-AYAM-UTUH-001",
		"Operational Notes",
		"Prepared By",
		"Checked By",
		"Received By",
		"Page 1 of 1",
	}
	for _, value := range required {
		if !strings.Contains(text, value) {
			t.Fatalf("expected operational PDF content to contain %q", value)
		}
	}
	for _, forbidden := range []string{"Document No: PL-20260713-effc9e56\nReference:", "Lines:\n001"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("operational PDF should not use legacy simple layout containing %q", forbidden)
		}
	}
	writeSamplePDF(t, "packing_list_enterprise_sample.pdf", content)
}

func invoiceDocumentData(lineCount int) domain.DocumentData {
	lines := make([]domain.DocumentLine, 0, lineCount)
	for i := 1; i <= lineCount; i++ {
		lines = append(lines, domain.DocumentLine{
			LineNo:         i,
			ProductCode:    fmt.Sprintf("SKU-%03d", i),
			Description:    fmt.Sprintf("Long product name with enough words to wrap neatly in the invoice table %03d", i),
			UOM:            "PCS",
			Quantity:       float64(i),
			UnitPrice:      12500,
			DiscountAmount: 500,
			TaxAmount:      1200,
			LineTotal:      float64(i)*12500 - 500 + 1200,
		})
	}
	return domain.DocumentData{
		DocumentType: domain.TypeSalesInvoice,
		DocumentNo:   "ARINV-2026-000001",
		Title:        "AR Invoice",
		ReferenceNo:  "SO-2026-000001",
		PartyCode:    "CUST-001",
		PartyName:    "Acme Customer",
		CurrencyCode: "IDR",
		TotalAmount:  153200,
		Header: map[string]any{
			"company_name":        "WMS Billing",
			"company_tagline":     "Order-to-cash document",
			"invoice_no":          "ARINV-2026-000001",
			"invoice_status":      "APPROVED",
			"bill_to":             "BILL-001",
			"ship_to":             "SHIP-001",
			"bill_to_address":     []string{"Acme Customer", "Jl. Sudirman 1", "Jakarta 10110"},
			"ship_to_address":     []string{"Acme Warehouse", "Kawasan Industri", "Bekasi 17111"},
			"sales_order":         "SO-2026-000001",
			"shipment_no":         "SHP-2026-000001",
			"invoice_date":        "2026-07-11",
			"due_date":            "2026-08-10",
			"payment_terms":       "Net 30",
			"subtotal":            150000.0,
			"discount":            1000.0,
			"tax":                 4200.0,
			"grand_total":         153200.0,
			"paid":                0.0,
			"amount_words":        "IDR one hundred fifty-three thousand two hundred only",
			"payment_instruction": "Please pay according to the agreed payment terms.",
			"notes":               "Thank you for your business.",
			"company_footer":      "Generated by WMS billing system",
		},
		Lines: lines,
	}
}
