package adapter

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

type GenericREST struct {
	cfg    ConnectionConfig
	client *http.Client
}

func NewGenericREST(cfg ConnectionConfig) *GenericREST {
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &GenericREST{cfg: cfg, client: &http.Client{Timeout: timeout}}
}

func (a *GenericREST) TestConnection(ctx context.Context) (*ConnectionResult, error) {
	start := time.Now()
	endpoint := a.endpoint("health")
	if endpoint == "" {
		endpoint = strings.TrimRight(a.cfg.BaseURL, "/")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	a.authorize(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return &ConnectionResult{Status: "FAILED", Message: "Generic REST ERP is unreachable: " + err.Error(), ERPType: domain.ERPTypeGenericREST, Endpoint: endpoint, Permissions: "not-tested", LatencyMS: time.Since(start).Milliseconds()}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return &ConnectionResult{Status: "FAILED", Message: fmt.Sprintf("Generic REST ERP returned HTTP %d", resp.StatusCode), ERPType: domain.ERPTypeGenericREST, Endpoint: endpoint, Permissions: "not-tested", LatencyMS: time.Since(start).Milliseconds()}, errors.New("generic REST connection failed")
	}
	return &ConnectionResult{Status: "CONNECTED", Message: "Generic REST ERP endpoint is reachable", ERPType: domain.ERPTypeGenericREST, Endpoint: endpoint, Permissions: "configured-endpoints", LatencyMS: time.Since(start).Milliseconds()}, nil
}

func (a *GenericREST) PullPurchaseOrders(ctx context.Context) ([]PurchaseOrder, error) {
	rows, err := a.getRows(ctx, "purchase_orders")
	if err != nil {
		return nil, err
	}
	out := make([]PurchaseOrder, 0, len(rows))
	for _, row := range rows {
		out = append(out, a.mapPurchaseOrder(row))
	}
	return out, nil
}

func (a *GenericREST) PullDeliveryOrders(ctx context.Context) ([]DeliveryOrder, error) {
	rows, err := a.getRows(ctx, "delivery_orders")
	if err != nil {
		return nil, err
	}
	out := make([]DeliveryOrder, 0, len(rows))
	for _, row := range rows {
		out = append(out, a.mapDeliveryOrder(row))
	}
	return out, nil
}

func (a *GenericREST) PushGoodsReceipt(ctx context.Context, receipt GoodsReceipt) (*PushResult, error) {
	var out PushResult
	if err := a.post(ctx, "goods_receipts", receipt, &out); err != nil {
		return nil, err
	}
	if out.ExternalDocNo == "" {
		out.ExternalDocNo = receipt.ExternalDocNo
	}
	out.ERPType = domain.ERPTypeGenericREST
	return &out, nil
}

func (a *GenericREST) PushProofOfDelivery(ctx context.Context, pod ProofOfDelivery) (*PushResult, error) {
	var out PushResult
	if err := a.post(ctx, "proof_of_delivery", pod, &out); err != nil {
		return nil, err
	}
	if out.ExternalDocNo == "" {
		out.ExternalDocNo = pod.ExternalDocNo
	}
	out.ERPType = domain.ERPTypeGenericREST
	return &out, nil
}

func (a *GenericREST) PullMasterData(ctx context.Context) (*MasterData, error) {
	var out MasterData
	for endpoint, target := range map[string]*[]map[string]any{"items": &out.Items, "customers": &out.Customers, "suppliers": &out.Suppliers, "warehouses": &out.Warehouses} {
		if a.endpoint(endpoint) == "" {
			continue
		}
		if err := a.get(ctx, endpoint, target); err != nil {
			return nil, err
		}
	}
	return &out, nil
}

func (a *GenericREST) MapExternalDocument(ctx context.Context, objectType string, payload json.RawMessage) (*MappedDocument, error) {
	if !json.Valid(payload) {
		return nil, errors.New("invalid JSON payload")
	}
	return &MappedDocument{ObjectType: objectType, Payload: payload}, nil
}

func (a *GenericREST) get(ctx context.Context, key string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint(key), nil)
	if err != nil {
		return err
	}
	a.authorize(req)
	return a.do(req, target)
}

func (a *GenericREST) getRows(ctx context.Context, key string) ([]map[string]any, error) {
	var raw any
	if err := a.get(ctx, key, &raw); err != nil {
		return nil, err
	}
	return rowsFromPayload(raw), nil
}

func (a *GenericREST) post(ctx context.Context, key string, payload any, target any) error {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint(key), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	a.authorize(req)
	return a.do(req, target)
}

func (a *GenericREST) endpoint(key string) string {
	if ep := a.cfg.EndpointMapping[key]; ep != "" {
		if strings.HasPrefix(ep, "http://") || strings.HasPrefix(ep, "https://") {
			return ep
		}
		return strings.TrimRight(a.cfg.BaseURL, "/") + "/" + strings.TrimLeft(ep, "/")
	}
	if a.cfg.BaseURL == "" {
		return ""
	}
	return strings.TrimRight(a.cfg.BaseURL, "/") + "/" + strings.ReplaceAll(key, "_", "-")
}

func (a *GenericREST) authorize(req *http.Request) {
	for k, v := range a.cfg.Headers {
		req.Header.Set(k, v)
	}
	switch a.cfg.AuthenticationMode {
	case domain.AuthModeAPIKey:
		req.Header.Set("X-API-Key", a.cfg.PasswordSecret)
	case domain.AuthModeBearer, domain.AuthModeOAuth2:
		req.Header.Set("Authorization", "Bearer "+a.cfg.PasswordSecret)
	case domain.AuthModeBasic:
		token := base64.StdEncoding.EncodeToString([]byte(a.cfg.Username + ":" + a.cfg.PasswordSecret))
		req.Header.Set("Authorization", "Basic "+token)
	}
}

func (a *GenericREST) do(req *http.Request, target any) error {
	if req.URL.String() == "" {
		return errors.New("endpoint is not configured")
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("generic REST ERP returned HTTP %d: %s", resp.StatusCode, string(body))
	}
	if len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, target)
}

func (a *GenericREST) mapPurchaseOrder(row map[string]any) PurchaseOrder {
	fm := a.cfg.FieldMapping["purchase_orders"]
	return PurchaseOrder{
		DocEntry:     textField(row, fm, "doc_entry", "id", "docEntry"),
		DocNo:        textField(row, fm, "doc_no", "po_number", "number", "docNum"),
		SupplierCode: textField(row, fm, "supplier_code", "vendor_code", "supplier", "cardCode"),
		ExpectedDate: dateField(row, fm, "expected_date", "due_date", "docDueDate"),
		Lines:        linesField(row, fm),
		Raw:          row,
	}
}

func (a *GenericREST) mapDeliveryOrder(row map[string]any) DeliveryOrder {
	fm := a.cfg.FieldMapping["delivery_orders"]
	return DeliveryOrder{
		DocEntry:     textField(row, fm, "doc_entry", "id", "docEntry"),
		DocNo:        textField(row, fm, "doc_no", "do_number", "number", "docNum"),
		CustomerCode: textField(row, fm, "customer_code", "customer", "cardCode"),
		DeliveryDate: dateField(row, fm, "delivery_date", "ship_date", "docDueDate"),
		Lines:        linesField(row, fm),
		Raw:          row,
	}
}

func rowsFromPayload(raw any) []map[string]any {
	switch v := raw.(type) {
	case []any:
		rows := make([]map[string]any, 0, len(v))
		for _, item := range v {
			if row, ok := item.(map[string]any); ok {
				rows = append(rows, row)
			}
		}
		return rows
	case map[string]any:
		for _, key := range []string{"data", "items", "rows", "value", "results"} {
			if nested, ok := v[key].([]any); ok {
				return rowsFromPayload(nested)
			}
		}
		return []map[string]any{v}
	default:
		return []map[string]any{}
	}
}

func textField(row map[string]any, mapping map[string]string, canonical string, fallbacks ...string) string {
	keys := append([]string{canonical, mapping[canonical]}, fallbacks...)
	for _, key := range keys {
		if key == "" {
			continue
		}
		if value, ok := row[key]; ok {
			return fmt.Sprint(value)
		}
	}
	return ""
}

func dateField(row map[string]any, mapping map[string]string, canonical string, fallbacks ...string) time.Time {
	raw := textField(row, mapping, canonical, fallbacks...)
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed
		}
	}
	return time.Now().UTC()
}

func linesField(row map[string]any, mapping map[string]string) []DocumentLine {
	lineKey := mapping["lines"]
	if lineKey == "" {
		lineKey = "lines"
	}
	raw, _ := row[lineKey].([]any)
	if len(raw) == 0 {
		raw, _ = row["document_lines"].([]any)
	}
	lines := make([]DocumentLine, 0, len(raw))
	lineMap := map[string]string{}
	for key, value := range mapping {
		if strings.HasPrefix(key, "line.") {
			lineMap[strings.TrimPrefix(key, "line.")] = value
		}
	}
	for index, item := range raw {
		line, ok := item.(map[string]any)
		if !ok {
			continue
		}
		lines = append(lines, DocumentLine{
			LineNo:        int(numberField(line, lineMap, "line_no", "line", "lineNum")) + indexZero(index, lineMap),
			ItemCode:      textField(line, lineMap, "item_code", "sku", "itemCode"),
			WarehouseCode: textField(line, lineMap, "warehouse_code", "warehouse", "whsCode"),
			Quantity:      numberField(line, lineMap, "qty", "quantity", "openQty"),
			UOM:           textField(line, lineMap, "uom", "unit"),
		})
	}
	return lines
}

func numberField(row map[string]any, mapping map[string]string, canonical string, fallbacks ...string) float64 {
	keys := append([]string{canonical, mapping[canonical]}, fallbacks...)
	for _, key := range keys {
		switch value := row[key].(type) {
		case float64:
			return value
		case int:
			return float64(value)
		case json.Number:
			n, _ := value.Float64()
			return n
		case string:
			var n float64
			if _, err := fmt.Sscan(value, &n); err == nil {
				return n
			}
		}
	}
	return 0
}

func indexZero(index int, mapping map[string]string) int {
	if mapping["line_no"] != "" {
		return 0
	}
	return index + 1
}
