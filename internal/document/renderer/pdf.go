package renderer

import (
	"bytes"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rifqyar/wms-backend/internal/document/domain"
)

const (
	pageWidth    = 595.0
	pageHeight   = 842.0
	marginLeft   = 36.0
	marginRight  = 36.0
	marginTop    = 36.0
	marginBottom = 42.0
)

type PDFRenderer struct{}

func NewPDFRenderer() *PDFRenderer {
	return &PDFRenderer{}
}

func (r *PDFRenderer) Render(data domain.DocumentData, templateBody string) ([]byte, error) {
	if data.DocumentType == domain.TypeSalesInvoice {
		return buildInvoicePDF(data), nil
	}
	return buildOperationalPDF(data), nil
}

func renderLines(data domain.DocumentData, templateBody string) []string {
	if strings.TrimSpace(templateBody) == "" {
		templateBody = defaultTemplate()
	}
	rendered := templateBody
	replacements := map[string]string{
		"{{title}}":        data.Title,
		"{{document_no}}":  data.DocumentNo,
		"{{reference_no}}": data.ReferenceNo,
		"{{party}}":        strings.TrimSpace(data.PartyCode + " " + data.PartyName),
		"{{currency}}":     data.CurrencyCode,
		"{{total_amount}}": fmt.Sprintf("%.2f", data.TotalAmount),
	}
	for key, value := range replacements {
		rendered = strings.ReplaceAll(rendered, key, value)
	}
	out := strings.Split(rendered, "\n")
	if data.CurrencyCode != "" {
		out = append(out, fmt.Sprintf("Total: %s %.2f", data.CurrencyCode, data.TotalAmount))
	}
	keys := make([]string, 0, len(data.Header))
	for key := range data.Header {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out = append(out, fmt.Sprintf("%s: %v", key, data.Header[key]))
	}
	out = append(out, "", "Lines:")
	for _, line := range data.Lines {
		out = append(out, fmt.Sprintf("%03d  %s  %s  Qty %.4f  Unit %.2f  Total %.2f",
			line.LineNo, line.ProductCode, line.Description, line.Quantity, line.UnitPrice, line.LineTotal))
	}
	if len(data.Lines) == 0 {
		out = append(out, "No lines available")
	}
	return out
}

func defaultTemplate() string {
	return "{{title}}\nDocument No: {{document_no}}\nReference: {{reference_no}}\nParty: {{party}}"
}

type pdfPage struct {
	buf bytes.Buffer
}

func (p *pdfPage) text(x, y, size float64, font, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	fmt.Fprintf(&p.buf, "BT /%s %.2f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, escapePDFText(value))
}

func (p *pdfPage) rightText(xRight, y, size float64, font, value string) {
	width := estimateTextWidth(value, size)
	p.text(xRight-width, y, size, font, value)
}

func (p *pdfPage) line(x1, y1, x2, y2 float64) {
	fmt.Fprintf(&p.buf, "%.2f %.2f m %.2f %.2f l S\n", x1, y1, x2, y2)
}

func (p *pdfPage) rect(x, y, w, h float64) {
	fmt.Fprintf(&p.buf, "%.2f %.2f %.2f %.2f re S\n", x, y, w, h)
}

func (p *pdfPage) fillRect(x, y, w, h float64, gray float64) {
	fmt.Fprintf(&p.buf, "%.2f g %.2f %.2f %.2f %.2f re f 0 g\n", gray, x, y, w, h)
}

func buildOperationalPDF(data domain.DocumentData) []byte {
	builder := &operationalPDFBuilder{data: data}
	builder.addPage()
	builder.drawFirstPageHeader()
	builder.drawTableHeader()
	for _, line := range data.Lines {
		builder.drawLineItem(line)
	}
	if len(data.Lines) == 0 {
		builder.drawEmptyLine()
	}
	builder.drawSummaryAndSignatures()
	builder.drawPageFooters()
	return buildPDFObjects(builder.pages)
}

type operationalPDFBuilder struct {
	data  domain.DocumentData
	pages []*pdfPage
	page  *pdfPage
	y     float64
}

func (b *operationalPDFBuilder) addPage() {
	page := &pdfPage{}
	b.pages = append(b.pages, page)
	b.page = page
	b.y = pageHeight - marginTop
	if len(b.pages) > 1 {
		b.drawContinuationHeader()
		b.drawTableHeader()
	}
}

func (b *operationalPDFBuilder) drawFirstPageHeader() {
	p := b.page
	p.fillRect(marginLeft, b.y-52, pageWidth-marginLeft-marginRight, 54, 0.88)
	p.text(marginLeft+14, b.y-18, 15, "F2", stringValue(b.data.Header, "company_name", "WMS / OMS"))
	p.text(marginLeft+14, b.y-35, 8, "F1", stringValue(b.data.Header, "company_tagline", "Enterprise warehouse execution document"))
	p.rightText(pageWidth-marginRight-12, b.y-18, 18, "F2", strings.ToUpper(firstNonBlank(b.data.Title, documentTypeLabel(b.data.DocumentType))))
	p.rightText(pageWidth-marginRight-12, b.y-36, 8, "F1", "Document No: "+firstNonBlank(b.data.DocumentNo, "-"))
	b.y -= 74

	cardW := (pageWidth - marginLeft - marginRight - 24) / 3
	b.drawInfoCard(marginLeft, b.y, cardW, "Reference", firstNonBlank(b.data.ReferenceNo, "-"))
	b.drawInfoCard(marginLeft+cardW+12, b.y, cardW, "Party", firstNonBlank(strings.TrimSpace(b.data.PartyCode+" "+b.data.PartyName), "-"))
	b.drawInfoCard(marginLeft+(cardW+12)*2, b.y, cardW, "Generated", time.Now().UTC().Format("2006-01-02 15:04 UTC"))
	b.y -= 58

	meta := b.operationalMetaRows()
	if len(meta) > 0 {
		p.fillRect(marginLeft, b.y-18, pageWidth-marginLeft-marginRight, 22, 0.95)
		p.text(marginLeft+8, b.y-11, 7, "F2", "DOCUMENT CONTROL")
		b.y -= 30
		colW := (pageWidth - marginLeft - marginRight) / 3
		for i, row := range meta {
			x := marginLeft + float64(i%3)*colW
			y := b.y - float64(i/3)*28
			b.drawMeta(x, y, row.label, row.value)
		}
		b.y -= math.Ceil(float64(len(meta))/3)*28 + 10
	}
}

func (b *operationalPDFBuilder) drawContinuationHeader() {
	b.page.text(marginLeft, b.y, 13, "F2", firstNonBlank(b.data.Title, documentTypeLabel(b.data.DocumentType)))
	b.page.text(marginLeft, b.y-15, 8, "F1", "Document No: "+firstNonBlank(b.data.DocumentNo, "-"))
	b.page.rightText(pageWidth-marginRight, b.y, 9, "F1", "Continued")
	b.y -= 32
}

func (b *operationalPDFBuilder) drawInfoCard(x, y, w float64, label, value string) {
	b.page.rect(x, y-42, w, 42)
	b.page.text(x+8, y-13, 7, "F1", strings.ToUpper(label))
	b.page.text(x+8, y-29, 9, "F2", truncate(firstNonBlank(value, "-"), 34))
}

func (b *operationalPDFBuilder) drawMeta(x, y float64, label, value string) {
	b.page.text(x, y, 7, "F1", strings.ToUpper(label))
	b.page.text(x, y-13, 8, "F2", truncate(firstNonBlank(value, "-"), 30))
}

func (b *operationalPDFBuilder) operationalMetaRows() []struct{ label, value string } {
	totalQty := 0.0
	for _, line := range b.data.Lines {
		totalQty += line.Quantity
	}
	rows := []struct{ label, value string }{
		{"Document Type", documentTypeLabel(b.data.DocumentType)},
		{"Line Count", strconv.Itoa(len(b.data.Lines))},
		{"Total Quantity", formatQty(totalQty)},
	}
	if purpose := stringValue(b.data.Header, "document_purpose", ""); purpose != "" {
		rows = append(rows, struct{ label, value string }{"Purpose", purpose})
	}
	if driver := stringValue(b.data.Header, "driver", ""); driver != "" && driver != "-" {
		rows = append(rows, struct{ label, value string }{"Driver", driver})
	}
	if vehicle := stringValue(b.data.Header, "vehicle", ""); vehicle != "" && vehicle != "-" {
		rows = append(rows, struct{ label, value string }{"Vehicle", vehicle})
	}
	if b.data.CurrencyCode != "" || b.data.TotalAmount != 0 {
		rows = append(rows, struct{ label, value string }{"Document Total", formatMoney(b.data.CurrencyCode, b.data.TotalAmount)})
	}
	return rows
}

func (b *operationalPDFBuilder) drawTableHeader() {
	if b.y < 150 {
		b.addPage()
		return
	}
	p := b.page
	p.fillRect(marginLeft, b.y-18, pageWidth-marginLeft-marginRight, 20, 0.9)
	p.text(marginLeft+4, b.y-12, 7, "F2", "#")
	p.text(marginLeft+28, b.y-12, 7, "F2", "SKU")
	p.text(marginLeft+118, b.y-12, 7, "F2", "DESCRIPTION")
	p.rightText(marginLeft+378, b.y-12, 7, "F2", "QTY")
	p.text(marginLeft+386, b.y-12, 7, "F2", "UOM")
	if b.showMoneyColumns() {
		p.rightText(marginLeft+458, b.y-12, 7, "F2", "UNIT")
		p.rightText(pageWidth-marginRight-4, b.y-12, 7, "F2", "TOTAL")
	} else {
		p.text(marginLeft+458, b.y-12, 7, "F2", "CHECK")
	}
	b.y -= 24
}

func (b *operationalPDFBuilder) drawLineItem(line domain.DocumentLine) {
	descLines := wrapText(firstNonBlank(line.Description, line.ProductCode, "-"), 42)
	if len(descLines) == 0 {
		descLines = []string{"-"}
	}
	rowHeight := math.Max(24, float64(len(descLines))*10+12)
	if b.y-rowHeight < marginBottom+130 {
		b.addPage()
	}
	p := b.page
	top := b.y
	p.text(marginLeft+4, top-10, 7, "F1", strconv.Itoa(line.LineNo))
	p.text(marginLeft+28, top-10, 7, "F1", truncate(firstNonBlank(line.ProductCode, "-"), 22))
	for i, part := range descLines {
		p.text(marginLeft+118, top-10-float64(i*10), 7, "F1", part)
	}
	p.rightText(marginLeft+378, top-10, 7, "F2", formatQty(line.Quantity))
	p.text(marginLeft+386, top-10, 7, "F1", firstNonBlank(line.UOM, "-"))
	if b.showMoneyColumns() {
		p.rightText(marginLeft+458, top-10, 7, "F1", formatMoney("", line.UnitPrice))
		p.rightText(pageWidth-marginRight-4, top-10, 7, "F2", formatMoney("", line.LineTotal))
	} else {
		p.rect(marginLeft+462, top-17, 10, 10)
	}
	p.line(marginLeft, top-rowHeight+3, pageWidth-marginRight, top-rowHeight+3)
	b.y -= rowHeight
}

func (b *operationalPDFBuilder) drawEmptyLine() {
	if b.y-30 < marginBottom+130 {
		b.addPage()
	}
	b.page.text(marginLeft+4, b.y-12, 8, "F1", "No product lines are available for this document.")
	b.page.line(marginLeft, b.y-24, pageWidth-marginRight, b.y-24)
	b.y -= 32
}

func (b *operationalPDFBuilder) drawSummaryAndSignatures() {
	required := 150.0
	if b.y-required < marginBottom {
		b.addPage()
	}
	b.y -= 14
	b.page.text(marginLeft, b.y, 8, "F2", "Operational Notes")
	notes := firstNonBlank(stringValue(b.data.Header, "notes", ""), "This document is generated from approved WMS/OMS execution data. Verify physical goods against the line table before handover.")
	for _, line := range wrapText(notes, 92) {
		b.y -= 12
		b.page.text(marginLeft, b.y, 8, "F1", line)
	}
	b.y -= 28
	boxW := 150.0
	gap := (pageWidth - marginLeft - marginRight - boxW*3) / 2
	b.drawSignatureBox(marginLeft, b.y, boxW, "Prepared By")
	b.drawSignatureBox(marginLeft+boxW+gap, b.y, boxW, "Checked By")
	b.drawSignatureBox(marginLeft+(boxW+gap)*2, b.y, boxW, "Received By")
	b.y -= 78
}

func (b *operationalPDFBuilder) drawSignatureBox(x, y, w float64, title string) {
	b.page.text(x, y, 8, "F2", title)
	b.page.line(x, y-48, x+w, y-48)
	b.page.text(x, y-62, 7, "F1", "Name / Date")
}

func (b *operationalPDFBuilder) drawPageFooters() {
	total := len(b.pages)
	for i, page := range b.pages {
		page.line(marginLeft, 32, pageWidth-marginRight, 32)
		page.text(marginLeft, 20, 7, "F1", stringValue(b.data.Header, "company_footer", "Generated by WMS/OMS Document Center"))
		page.rightText(pageWidth-marginRight, 20, 7, "F1", fmt.Sprintf("Page %d of %d", i+1, total))
	}
}

func (b *operationalPDFBuilder) showMoneyColumns() bool {
	if b.data.DocumentType == domain.TypePurchaseNote {
		return true
	}
	if b.data.CurrencyCode != "" || b.data.TotalAmount != 0 {
		return true
	}
	for _, line := range b.data.Lines {
		if line.UnitPrice != 0 || line.LineTotal != 0 || line.TaxAmount != 0 || line.DiscountAmount != 0 {
			return true
		}
	}
	return false
}

func buildInvoicePDF(data domain.DocumentData) []byte {
	builder := &invoicePDFBuilder{data: data}
	builder.addPage()
	builder.drawFirstPageHeader()
	builder.drawTableHeader()

	for _, line := range data.Lines {
		builder.drawLineItem(line)
	}
	if len(data.Lines) == 0 {
		builder.drawEmptyLine()
	}
	builder.drawTotals()
	builder.drawTerms()
	builder.drawPageFooters()
	return buildPDFObjects(builder.pages)
}

type invoicePDFBuilder struct {
	data  domain.DocumentData
	pages []*pdfPage
	page  *pdfPage
	y     float64
}

func (b *invoicePDFBuilder) addPage() {
	page := &pdfPage{}
	b.pages = append(b.pages, page)
	b.page = page
	b.y = pageHeight - marginTop
	if len(b.pages) > 1 {
		b.drawContinuationHeader()
		b.drawTableHeader()
	}
}

func (b *invoicePDFBuilder) drawFirstPageHeader() {
	p := b.page
	p.fillRect(marginLeft, b.y-44, 96, 44, 0.92)
	p.text(marginLeft+10, b.y-20, 15, "F2", stringValue(b.data.Header, "company_name", "Company"))
	p.text(marginLeft+10, b.y-36, 8, "F1", stringValue(b.data.Header, "company_tagline", "Warehouse Management System"))

	title := firstNonBlank(b.data.Title, "AR Invoice")
	p.rightText(pageWidth-marginRight, b.y-14, 20, "F2", title)
	p.rightText(pageWidth-marginRight, b.y-32, 9, "F1", "Invoice No: "+firstNonBlank(stringValue(b.data.Header, "invoice_no", ""), b.data.DocumentNo, "-"))
	p.rightText(pageWidth-marginRight, b.y-46, 9, "F1", "Status: "+stringValue(b.data.Header, "invoice_status", "-"))
	b.y -= 66

	p.line(marginLeft, b.y, pageWidth-marginRight, b.y)
	b.y -= 24

	leftW := 250.0
	rightX := marginLeft + leftW + 26
	p.text(marginLeft, b.y, 9, "F2", "BILL TO")
	p.text(rightX, b.y, 9, "F2", "SHIP TO")
	b.y -= 14

	b.drawAddressBlock(marginLeft, b.y, leftW, firstNonBlank(b.data.PartyName, b.data.PartyCode, "-"), stringSliceValue(b.data.Header, "bill_to_address"))
	b.drawAddressBlock(rightX, b.y, leftW, stringValue(b.data.Header, "ship_to", "-"), stringSliceValue(b.data.Header, "ship_to_address"))
	b.y -= 82

	metaY := b.y
	col1 := marginLeft
	col2 := marginLeft + 175
	col3 := marginLeft + 350
	b.drawMeta(col1, metaY, "Invoice Date", stringValue(b.data.Header, "invoice_date", "-"))
	b.drawMeta(col2, metaY, "Due Date", stringValue(b.data.Header, "due_date", "-"))
	b.drawMeta(col3, metaY, "Currency", firstNonBlank(b.data.CurrencyCode, "-"))
	b.drawMeta(col1, metaY-30, "Sales Order", stringValue(b.data.Header, "sales_order", "-"))
	b.drawMeta(col2, metaY-30, "Shipment", stringValue(b.data.Header, "shipment_no", "-"))
	b.drawMeta(col3, metaY-30, "Payment Terms", stringValue(b.data.Header, "payment_terms", "-"))
	b.y -= 76
}

func (b *invoicePDFBuilder) drawContinuationHeader() {
	p := b.page
	p.text(marginLeft, b.y, 13, "F2", firstNonBlank(b.data.Title, "AR Invoice"))
	p.text(marginLeft, b.y-15, 8, "F1", "Invoice No: "+firstNonBlank(stringValue(b.data.Header, "invoice_no", ""), b.data.DocumentNo, "-"))
	p.rightText(pageWidth-marginRight, b.y, 9, "F1", "Continued")
	b.y -= 32
}

func (b *invoicePDFBuilder) drawAddressBlock(x, y, width float64, title string, lines []string) {
	p := b.page
	p.text(x, y, 9, "F2", title)
	lineY := y - 13
	if len(lines) == 0 {
		lines = []string{"-"}
	}
	for _, line := range lines {
		for _, wrapped := range wrapText(line, 52) {
			p.text(x, lineY, 8, "F1", wrapped)
			lineY -= 11
			if lineY < y-58 {
				return
			}
		}
	}
}

func (b *invoicePDFBuilder) drawMeta(x, y float64, label, value string) {
	b.page.text(x, y, 7, "F1", strings.ToUpper(label))
	b.page.text(x, y-13, 9, "F2", firstNonBlank(value, "-"))
}

func (b *invoicePDFBuilder) drawTableHeader() {
	p := b.page
	if b.y < 150 {
		b.addPage()
		return
	}
	p.fillRect(marginLeft, b.y-18, pageWidth-marginLeft-marginRight, 20, 0.9)
	p.text(marginLeft+4, b.y-12, 7, "F2", "#")
	p.text(marginLeft+28, b.y-12, 7, "F2", "SKU")
	p.text(marginLeft+105, b.y-12, 7, "F2", "PRODUCT")
	p.rightText(marginLeft+300, b.y-12, 7, "F2", "QTY")
	p.text(marginLeft+307, b.y-12, 7, "F2", "UOM")
	p.rightText(marginLeft+380, b.y-12, 7, "F2", "UNIT")
	p.rightText(marginLeft+430, b.y-12, 7, "F2", "DISC")
	p.rightText(marginLeft+465, b.y-12, 7, "F2", "TAX")
	p.rightText(pageWidth-marginRight-4, b.y-12, 7, "F2", "TOTAL")
	b.y -= 24
}

func (b *invoicePDFBuilder) drawLineItem(line domain.DocumentLine) {
	description := firstNonBlank(line.Description, line.ProductCode, "-")
	descLines := wrapText(description, 34)
	if len(descLines) == 0 {
		descLines = []string{"-"}
	}
	rowHeight := math.Max(22, float64(len(descLines))*10+10)
	if b.y-rowHeight < marginBottom+120 {
		b.addPage()
	}
	p := b.page
	top := b.y
	p.text(marginLeft+4, top-10, 7, "F1", strconv.Itoa(line.LineNo))
	p.text(marginLeft+28, top-10, 7, "F1", truncate(firstNonBlank(line.ProductCode, "-"), 18))
	for i, part := range descLines {
		p.text(marginLeft+105, top-10-float64(i*10), 7, "F1", part)
	}
	p.rightText(marginLeft+300, top-10, 7, "F1", formatQty(line.Quantity))
	p.text(marginLeft+307, top-10, 7, "F1", firstNonBlank(line.UOM, "-"))
	p.rightText(marginLeft+380, top-10, 7, "F1", formatMoney("", line.UnitPrice))
	p.rightText(marginLeft+430, top-10, 7, "F1", formatMoney("", line.DiscountAmount))
	p.rightText(marginLeft+465, top-10, 7, "F1", formatMoney("", line.TaxAmount))
	p.rightText(pageWidth-marginRight-4, top-10, 7, "F2", formatMoney("", line.LineTotal))
	p.line(marginLeft, top-rowHeight+3, pageWidth-marginRight, top-rowHeight+3)
	b.y -= rowHeight
}

func (b *invoicePDFBuilder) drawEmptyLine() {
	if b.y-30 < marginBottom+120 {
		b.addPage()
	}
	b.page.text(marginLeft+4, b.y-12, 8, "F1", "No product lines are attached to this invoice.")
	b.page.line(marginLeft, b.y-24, pageWidth-marginRight, b.y-24)
	b.y -= 32
}

func (b *invoicePDFBuilder) drawTotals() {
	required := 150.0
	if b.y-required < marginBottom {
		b.addPage()
	}
	x := pageWidth - marginRight - 205
	valueRight := pageWidth - marginRight
	b.y -= 12
	b.page.text(marginLeft, b.y, 8, "F2", "Amount in words")
	for _, line := range wrapText(stringValue(b.data.Header, "amount_words", "-"), 70) {
		b.y -= 12
		b.page.text(marginLeft, b.y, 8, "F1", line)
	}

	totalsY := b.y + 12
	rows := []struct {
		label string
		value float64
		bold  bool
	}{
		{"Subtotal", floatValue(b.data.Header, "subtotal"), false},
		{"Discount", floatValue(b.data.Header, "discount"), false},
		{"Tax", floatValue(b.data.Header, "tax"), false},
		{"Grand Total", floatValue(b.data.Header, "grand_total"), true},
		{"Paid", floatValue(b.data.Header, "paid"), false},
	}
	for _, row := range rows {
		font := "F1"
		if row.bold {
			font = "F2"
		}
		b.page.text(x, totalsY, 8, font, row.label)
		b.page.rightText(valueRight, totalsY, 8, font, formatMoney(b.data.CurrencyCode, row.value))
		totalsY -= 14
	}
	b.y = math.Min(b.y-18, totalsY-8)
}

func (b *invoicePDFBuilder) drawTerms() {
	required := 105.0
	if b.y-required < marginBottom {
		b.addPage()
	}
	b.page.text(marginLeft, b.y, 8, "F2", "Payment Instruction")
	for _, line := range wrapText(stringValue(b.data.Header, "payment_instruction", "-"), 92) {
		b.y -= 12
		b.page.text(marginLeft, b.y, 8, "F1", line)
	}
	b.y -= 12
	b.page.text(marginLeft, b.y, 8, "F2", "Notes / Terms")
	terms := firstNonBlank(stringValue(b.data.Header, "notes", ""), stringValue(b.data.Header, "terms", "This invoice is system generated and valid without a physical signature."))
	for _, line := range wrapText(terms, 92) {
		b.y -= 12
		b.page.text(marginLeft, b.y, 8, "F1", line)
	}
}

func (b *invoicePDFBuilder) drawPageFooters() {
	total := len(b.pages)
	for i, page := range b.pages {
		page.line(marginLeft, 32, pageWidth-marginRight, 32)
		page.text(marginLeft, 20, 7, "F1", stringValue(b.data.Header, "company_footer", "Generated by WMS billing system"))
		page.rightText(pageWidth-marginRight, 20, 7, "F1", fmt.Sprintf("Page %d of %d", i+1, total))
	}
}

func buildPDFObjects(pages []*pdfPage) []byte {
	if len(pages) == 0 {
		pages = []*pdfPage{{}}
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
	}
	pageIDs := make([]string, 0, len(pages))
	firstContentID := 3 + len(pages)
	for i := range pages {
		pageID := 3 + i
		contentID := firstContentID + i
		pageIDs = append(pageIDs, fmt.Sprintf("%d 0 R", pageID))
		objects = append(objects, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 %d 0 R /F2 %d 0 R /F3 %d 0 R >> >> /Contents %d 0 R >>", pageWidth, pageHeight, firstContentID+len(pages), firstContentID+len(pages)+1, firstContentID+len(pages)+2, contentID))
	}
	objects[0] = "<< /Type /Catalog /Pages 2 0 R >>"
	pagesObject := fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(pageIDs, " "), len(pages))
	objects = append([]string{objects[0], pagesObject}, objects[1:]...)

	for _, page := range pages {
		content := page.buf.String()
		objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}
	objects = append(objects,
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Oblique >>",
	)

	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n", len(objects)+1)
	pdf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return pdf.Bytes()
}

func buildSimplePDF(lines []string) []byte {
	page := &pdfPage{}
	y := 790.0
	for _, line := range lines {
		page.text(50, y, 10, "F1", truncate(line, 110))
		y -= 14
	}
	return buildPDFObjects([]*pdfPage{page})
}

func wrapText(s string, maxChars int) []string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if s == "" {
		return nil
	}
	words := strings.Fields(s)
	lines := make([]string, 0, 2)
	current := ""
	for _, word := range words {
		for len(word) > maxChars {
			part := word[:maxChars]
			word = word[maxChars:]
			if current != "" {
				lines = append(lines, current)
				current = ""
			}
			lines = append(lines, part)
		}
		if current == "" {
			current = word
			continue
		}
		if len(current)+1+len(word) <= maxChars {
			current += " " + word
		} else {
			lines = append(lines, current)
			current = word
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func estimateTextWidth(s string, size float64) float64 {
	return float64(len([]rune(s))) * size * 0.52
}

func formatQty(value float64) string {
	if math.Abs(value-math.Round(value)) < 0.0001 {
		return fmt.Sprintf("%.0f", value)
	}
	return fmt.Sprintf("%.4f", value)
}

func formatMoney(currency string, value float64) string {
	amount := fmt.Sprintf("%.2f", value)
	if strings.TrimSpace(currency) == "" {
		return amount
	}
	return strings.TrimSpace(currency) + " " + amount
}

func stringValue(header map[string]any, key, fallback string) string {
	if header == nil {
		return fallback
	}
	value, ok := header[key]
	if !ok || value == nil {
		return fallback
	}
	switch v := value.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return fallback
		}
		return strings.TrimSpace(v)
	case fmt.Stringer:
		return strings.TrimSpace(v.String())
	default:
		out := strings.TrimSpace(fmt.Sprint(v))
		if out == "" || out == "<nil>" {
			return fallback
		}
		return out
	}
}

func stringSliceValue(header map[string]any, key string) []string {
	if header == nil {
		return nil
	}
	raw := header[key]
	switch v := raw.(type) {
	case []string:
		return cleanStrings(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprint(item))
		}
		return cleanStrings(out)
	case string:
		return cleanStrings(strings.Split(v, "\n"))
	default:
		return nil
	}
}

func cleanStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && value != "-" && value != "<nil>" {
			out = append(out, value)
		}
	}
	return out
}

func floatValue(header map[string]any, key string) float64 {
	if header == nil {
		return 0
	}
	switch v := header[key].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		parsed, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return parsed
	default:
		return 0
	}
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" && strings.TrimSpace(value) != "-" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func documentTypeLabel(value string) string {
	switch value {
	case domain.TypeDeliveryOrder:
		return "Delivery Order"
	case domain.TypePurchaseNote:
		return "Purchase Note"
	case domain.TypeSalesInvoice:
		return "Sales Invoice"
	case domain.TypePackingList:
		return "Packing List"
	default:
		return strings.TrimSpace(strings.ReplaceAll(value, "_", " "))
	}
}

func escapePDFText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
