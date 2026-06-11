package renderer

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/rifqyar/wms-backend/internal/document/domain"
)

type PDFRenderer struct{}

func NewPDFRenderer() *PDFRenderer {
	return &PDFRenderer{}
}

func (r *PDFRenderer) Render(data domain.DocumentData, templateBody string) ([]byte, error) {
	lines := renderLines(data, templateBody)
	return buildSimplePDF(lines), nil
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

func buildSimplePDF(lines []string) []byte {
	var content bytes.Buffer
	content.WriteString("BT\n/F1 10 Tf\n50 790 Td\n14 TL\n")
	for _, line := range lines {
		content.WriteString("(")
		content.WriteString(escapePDFText(truncate(line, 110)))
		content.WriteString(") Tj\nT*\n")
	}
	content.WriteString("ET\n")

	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>"),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", content.Len(), content.String()),
	}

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
