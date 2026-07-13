package usecase

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"math"
	"strings"
	"time"
)

type exportTable struct {
	Title   string
	Headers []string
	Rows    [][]string
}

func renderCSV(table exportTable) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(table.Headers); err != nil {
		return nil, err
	}
	for _, row := range table.Rows {
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func renderXLSX(table exportTable) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml":        contentTypesXML(),
		"_rels/.rels":                relsXML(),
		"xl/workbook.xml":            workbookXML(),
		"xl/_rels/workbook.xml.rels": workbookRelsXML(),
		"xl/worksheets/sheet1.xml":   sheetXML(table),
	}
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderExportPDF(table exportTable) []byte {
	return buildReportPDF(table)
}

func contentTypesXML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`
}

func relsXML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`
}

func workbookXML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="Report" sheetId="1" r:id="rId1"/></sheets>
</workbook>`
}

func workbookRelsXML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`
}

func sheetXML(table exportTable) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	writeSheetRow(&b, 1, table.Headers)
	for i, row := range table.Rows {
		writeSheetRow(&b, i+2, row)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

func writeSheetRow(b *strings.Builder, rowNumber int, values []string) {
	fmt.Fprintf(b, `<row r="%d">`, rowNumber)
	for i, value := range values {
		cell := fmt.Sprintf("%s%d", columnName(i+1), rowNumber)
		fmt.Fprintf(b, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, cell, xmlEscape(value))
	}
	b.WriteString(`</row>`)
}

func columnName(n int) string {
	var out []byte
	for n > 0 {
		n--
		out = append([]byte{byte('A' + n%26)}, out...)
		n /= 26
	}
	return string(out)
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

const (
	reportPageWidth  = 842.0
	reportPageHeight = 595.0
	reportMargin     = 32.0
)

type reportPDFPage struct {
	buf bytes.Buffer
}

func (p *reportPDFPage) text(x, y, size float64, font, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	fmt.Fprintf(&p.buf, "BT /%s %.2f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, escapePDFText(value))
}

func (p *reportPDFPage) rightText(xRight, y, size float64, font, value string) {
	p.text(xRight-float64(len([]rune(value)))*size*0.52, y, size, font, value)
}

func (p *reportPDFPage) line(x1, y1, x2, y2 float64) {
	fmt.Fprintf(&p.buf, "%.2f %.2f m %.2f %.2f l S\n", x1, y1, x2, y2)
}

func (p *reportPDFPage) fillRect(x, y, w, h, gray float64) {
	fmt.Fprintf(&p.buf, "%.2f g %.2f %.2f %.2f %.2f re f 0 g\n", gray, x, y, w, h)
}

func buildReportPDF(table exportTable) []byte {
	pages := make([]*reportPDFPage, 0, 1)
	headers := table.Headers
	if len(headers) == 0 {
		headers = []string{"Report"}
	}
	visibleCols := len(headers)
	if visibleCols > 8 {
		visibleCols = 8
	}
	colW := (reportPageWidth - reportMargin*2) / float64(visibleCols)
	y := 0.0
	var page *reportPDFPage
	addPage := func() {
		page = &reportPDFPage{}
		pages = append(pages, page)
		y = reportPageHeight - reportMargin
		page.fillRect(reportMargin, y-36, reportPageWidth-reportMargin*2, 38, 0.88)
		page.text(reportMargin+12, y-15, 14, "F2", firstNonBlankReport(table.Title, "Enterprise Report"))
		page.text(reportMargin+12, y-30, 7, "F1", "Generated: "+time.Now().UTC().Format("2006-01-02 15:04 UTC"))
		page.rightText(reportPageWidth-reportMargin-12, y-15, 8, "F1", fmt.Sprintf("Rows: %d", len(table.Rows)))
		y -= 58
		page.fillRect(reportMargin, y-16, reportPageWidth-reportMargin*2, 18, 0.92)
		for i := 0; i < visibleCols; i++ {
			page.text(reportMargin+float64(i)*colW+4, y-10, 6.5, "F2", truncate(headers[i], int(math.Max(8, colW/4.2))))
		}
		y -= 22
	}
	addPage()
	for rowIndex, row := range table.Rows {
		if y < reportMargin+42 {
			addPage()
		}
		if rowIndex%2 == 1 {
			page.fillRect(reportMargin, y-11, reportPageWidth-reportMargin*2, 16, 0.97)
		}
		for i := 0; i < visibleCols; i++ {
			value := ""
			if i < len(row) {
				value = row[i]
			}
			page.text(reportMargin+float64(i)*colW+4, y-6, 6.2, "F1", truncate(value, int(math.Max(8, colW/3.7))))
		}
		page.line(reportMargin, y-12, reportPageWidth-reportMargin, y-12)
		y -= 17
	}
	if len(table.Rows) == 0 {
		page.text(reportMargin+4, y-6, 8, "F1", "No rows matched the selected report criteria.")
	}
	for i, p := range pages {
		p.line(reportMargin, 24, reportPageWidth-reportMargin, 24)
		p.text(reportMargin, 12, 7, "F1", "Generated by WMS/OMS Reporting")
		p.rightText(reportPageWidth-reportMargin, 12, 7, "F1", fmt.Sprintf("Page %d of %d", i+1, len(pages)))
	}
	return buildReportPDFObjects(pages)
}

func buildReportPDFObjects(pages []*reportPDFPage) []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
	}
	pageIDs := make([]string, 0, len(pages))
	firstContentID := 3 + len(pages)
	for i := range pages {
		pageID := 3 + i
		contentID := firstContentID + i
		pageIDs = append(pageIDs, fmt.Sprintf("%d 0 R", pageID))
		objects = append(objects, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 %d 0 R /F2 %d 0 R >> >> /Contents %d 0 R >>", reportPageWidth, reportPageHeight, firstContentID+len(pages), firstContentID+len(pages)+1, contentID))
	}
	pagesObject := fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(pageIDs, " "), len(pages))
	objects = append([]string{objects[0], pagesObject}, objects[1:]...)
	for _, page := range pages {
		content := page.buf.String()
		objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}
	objects = append(objects,
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>",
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

func firstNonBlankReport(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func escapePDFText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	return s
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
