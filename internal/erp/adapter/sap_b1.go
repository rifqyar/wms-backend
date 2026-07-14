package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

type SAPB1 struct {
	cfg    ConnectionConfig
	client *http.Client
}

type sapSession struct {
	Cookies []*http.Cookie
}

func NewSAPB1(cfg ConnectionConfig) *SAPB1 {
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &SAPB1{cfg: cfg, client: &http.Client{Timeout: timeout}}
}

func (a *SAPB1) object(name string) string {
	if mapped := a.cfg.ObjectMapping[name]; mapped != "" {
		return mapped
	}
	defaults := map[string]string{
		"purchase_orders":   "PurchaseOrders",
		"delivery_orders":   "DeliveryNotes",
		"items":             "Items",
		"customers":         "BusinessPartners",
		"suppliers":         "BusinessPartners",
		"warehouses":        "Warehouses",
		"goods_receipts":    "PurchaseDeliveryNotes",
		"proof_of_delivery": "DeliveryNotes",
	}
	return defaults[name]
}

func (a *SAPB1) endpoint(name string) string {
	if ep := a.cfg.EndpointMapping[name]; ep != "" {
		return strings.TrimRight(a.cfg.BaseURL, "/") + "/" + strings.TrimLeft(ep, "/")
	}
	return strings.TrimRight(a.cfg.BaseURL, "/") + "/b1s/v1/" + a.object(name)
}

func (a *SAPB1) TestConnection(ctx context.Context) (*ConnectionResult, error) {
	start := time.Now()
	session, endpoint, err := a.login(ctx)
	if err != nil {
		return &ConnectionResult{Status: "FAILED", Message: err.Error(), ERPType: domain.ERPTypeSAPB1, Endpoint: endpoint, Permissions: "not-tested", LatencyMS: time.Since(start).Milliseconds()}, err
	}
	_ = session
	return &ConnectionResult{Status: "CONNECTED", Message: "SAP B1 Service Layer login succeeded", ERPType: domain.ERPTypeSAPB1, Endpoint: endpoint, Permissions: "service-layer-session", LatencyMS: time.Since(start).Milliseconds()}, nil
}

func (a *SAPB1) PullPurchaseOrders(ctx context.Context) ([]PurchaseOrder, error) {
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	var raw sapCollection
	if err := a.get(ctx, session, "purchase_orders", &raw); err != nil {
		return nil, err
	}
	out := make([]PurchaseOrder, 0, len(raw.Value))
	for _, row := range raw.Value {
		out = append(out, sapPurchaseOrder(row))
	}
	return out, nil
}

func (a *SAPB1) PullPurchaseOrdersDelta(ctx context.Context, opts PullOptions) (*PullResult[PurchaseOrder], error) {
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	var raw sapCollection
	if err := a.getDelta(ctx, session, "purchase_orders", opts, &raw); err != nil {
		return nil, err
	}
	out := make([]PurchaseOrder, 0, len(raw.Value))
	for _, row := range raw.Value {
		out = append(out, sapPurchaseOrder(row))
	}
	return &PullResult[PurchaseOrder]{Documents: out, HighWaterMark: sapPOHighWater(out), HasMore: false}, nil
}

func (a *SAPB1) PullDeliveryOrders(ctx context.Context) ([]DeliveryOrder, error) {
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	var raw sapCollection
	if err := a.get(ctx, session, "delivery_orders", &raw); err != nil {
		return nil, err
	}
	out := make([]DeliveryOrder, 0, len(raw.Value))
	for _, row := range raw.Value {
		out = append(out, sapDeliveryOrder(row))
	}
	return out, nil
}

func (a *SAPB1) PullDeliveryOrdersDelta(ctx context.Context, opts PullOptions) (*PullResult[DeliveryOrder], error) {
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	var raw sapCollection
	if err := a.getDelta(ctx, session, "delivery_orders", opts, &raw); err != nil {
		return nil, err
	}
	out := make([]DeliveryOrder, 0, len(raw.Value))
	for _, row := range raw.Value {
		out = append(out, sapDeliveryOrder(row))
	}
	return &PullResult[DeliveryOrder]{Documents: out, HighWaterMark: sapDOHighWater(out), HasMore: false}, nil
}

func (a *SAPB1) PushGoodsReceipt(ctx context.Context, receipt GoodsReceipt) (*PushResult, error) {
	if receipt.ExternalDocNo == "" {
		return nil, errors.New("external document number is required")
	}
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	payload := a.goodsReceiptPayload(receipt)
	var response map[string]any
	if err := a.post(ctx, session, "goods_receipts", payload, &response); err != nil {
		return nil, err
	}
	return &PushResult{ExternalDocNo: receipt.ExternalDocNo, Accepted: true, Message: "SAP B1 goods receipt accepted", ERPReference: fmt.Sprint(response["DocEntry"]), ERPType: domain.ERPTypeSAPB1}, nil
}

func (a *SAPB1) PushProofOfDelivery(ctx context.Context, pod ProofOfDelivery) (*PushResult, error) {
	if pod.ExternalDocNo == "" {
		return nil, errors.New("external document number is required")
	}
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	payload := a.proofOfDeliveryPayload(pod)
	var response map[string]any
	if err := a.patch(ctx, session, "proof_of_delivery", pod.ExternalDocNo, payload, &response); err != nil {
		return nil, err
	}
	return &PushResult{ExternalDocNo: pod.ExternalDocNo, Accepted: true, Message: "SAP B1 proof of delivery accepted", ERPReference: a.endpoint("proof_of_delivery"), ERPType: domain.ERPTypeSAPB1}, nil
}

func (a *SAPB1) PullMasterData(ctx context.Context) (*MasterData, error) {
	session, _, err := a.login(ctx)
	if err != nil {
		return nil, err
	}
	out := &MasterData{}
	for endpoint, target := range map[string]*[]map[string]any{"items": &out.Items, "customers": &out.Customers, "suppliers": &out.Suppliers, "warehouses": &out.Warehouses} {
		var raw sapCollection
		if err := a.get(ctx, session, endpoint, &raw); err != nil {
			return nil, err
		}
		*target = raw.Value
	}
	return out, nil
}

func (a *SAPB1) login(ctx context.Context) (*sapSession, string, error) {
	if a.cfg.BaseURL == "" {
		return nil, "", errors.New("SAP B1 base URL is required")
	}
	body, _ := json.Marshal(map[string]string{"CompanyDB": a.cfg.CompanyDatabase, "UserName": a.cfg.Username, "Password": a.cfg.PasswordSecret})
	endpoint := strings.TrimRight(a.cfg.BaseURL, "/") + "/b1s/v1/Login"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, endpoint, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, endpoint, fmt.Errorf("SAP B1 Service Layer is unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, endpoint, fmt.Errorf("SAP B1 login failed with HTTP %d", resp.StatusCode)
	}
	return &sapSession{Cookies: resp.Cookies()}, endpoint, nil
}

func (a *SAPB1) MapExternalDocument(ctx context.Context, objectType string, payload json.RawMessage) (*MappedDocument, error) {
	if !json.Valid(payload) {
		return nil, errors.New("invalid JSON payload")
	}
	return &MappedDocument{ObjectType: a.object(objectType), Payload: payload}, nil
}

type sapCollection struct {
	Value []map[string]any `json:"value"`
}

func (a *SAPB1) get(ctx context.Context, session *sapSession, key string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint(key), nil)
	if err != nil {
		return err
	}
	return a.do(req, session, target)
}

func (a *SAPB1) getDelta(ctx context.Context, session *sapSession, key string, opts PullOptions, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint(key), nil)
	if err != nil {
		return err
	}
	query := req.URL.Query()
	if opts.Since != nil {
		query.Set("$filter", fmt.Sprintf("UpdateDate ge '%s'", opts.Since.Format("2006-01-02")))
	}
	if opts.BatchSize > 0 {
		query.Set("$top", fmt.Sprint(opts.BatchSize))
	}
	req.URL.RawQuery = query.Encode()
	return a.do(req, session, target)
}

func (a *SAPB1) post(ctx context.Context, session *sapSession, key string, payload any, target any) error {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint(key), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := a.do(req, session, target); err != nil {
		if IsPotentialUnknownPostingError(err) {
			return UnknownResultError("SAP B1 "+key+" post", err)
		}
		return err
	}
	return nil
}

func (a *SAPB1) patch(ctx context.Context, session *sapSession, key, docNo string, payload any, target any) error {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, fmt.Sprintf("%s('%s')", a.endpoint(key), strings.ReplaceAll(docNo, "'", "''")), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := a.do(req, session, target); err != nil {
		if IsPotentialUnknownPostingError(err) {
			return UnknownResultError("SAP B1 "+key+" patch", err)
		}
		return err
	}
	return nil
}

func (a *SAPB1) do(req *http.Request, session *sapSession, target any) error {
	for _, cookie := range session.Cookies {
		req.AddCookie(cookie)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("SAP B1 Service Layer returned HTTP %d: %s", resp.StatusCode, string(body))
	}
	if len(body) == 0 || target == nil {
		return nil
	}
	return json.Unmarshal(body, target)
}

func sapPurchaseOrder(row map[string]any) PurchaseOrder {
	updated := sapUpdatedAt(row)
	return PurchaseOrder{
		DocEntry:          fmt.Sprint(row["DocEntry"]),
		DocNo:             fmt.Sprint(row["DocNum"]),
		SupplierCode:      fmt.Sprint(row["CardCode"]),
		ExternalUpdatedAt: updated,
		ExternalStatus:    fmt.Sprint(firstSapAny(row["DocumentStatus"], row["DocStatus"])),
		ExpectedDate:      sapDate(row["DocDueDate"]),
		Lines:             sapLines(row["DocumentLines"]),
		Raw:               row,
	}
}

func sapDeliveryOrder(row map[string]any) DeliveryOrder {
	updated := sapUpdatedAt(row)
	return DeliveryOrder{
		DocEntry:          fmt.Sprint(row["DocEntry"]),
		DocNo:             fmt.Sprint(row["DocNum"]),
		CustomerCode:      fmt.Sprint(row["CardCode"]),
		ExternalUpdatedAt: updated,
		ExternalStatus:    fmt.Sprint(firstSapAny(row["DocumentStatus"], row["DocStatus"])),
		DeliveryDate:      sapDate(row["DocDueDate"]),
		Lines:             sapLines(row["DocumentLines"]),
		Raw:               row,
	}
}

func sapLines(raw any) []DocumentLine {
	items, _ := raw.([]any)
	lines := make([]DocumentLine, 0, len(items))
	for index, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		externalLineNo := index
		if _, ok := row["LineNum"]; ok {
			externalLineNo = int(sapNumber(row["LineNum"]))
		} else if _, ok := row["BaseLine"]; ok {
			externalLineNo = int(sapNumber(row["BaseLine"]))
		}
		lines = append(lines, DocumentLine{
			LineNo:         externalLineNo + 1,
			ExternalLineNo: externalLineNo,
			BaseLine:       int(sapNumber(row["BaseLine"])),
			ItemCode:       fmt.Sprint(row["ItemCode"]),
			WarehouseCode:  fmt.Sprint(row["WarehouseCode"]),
			Quantity:       sapNumber(row["Quantity"]),
			UOM:            fmt.Sprint(row["UoMCode"]),
		})
	}
	return lines
}

func sapDate(raw any) time.Time {
	value := fmt.Sprint(raw)
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed
		}
	}
	return time.Now().UTC()
}

func sapUpdatedAt(row map[string]any) *time.Time {
	dateValue := fmt.Sprint(firstSapAny(row["UpdateDate"], row["UpdateDateTime"], row["UpdateTime"]))
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, dateValue); err == nil {
			return &parsed
		}
	}
	return nil
}

func firstSapAny(values ...any) any {
	for _, value := range values {
		if fmt.Sprint(value) != "" && fmt.Sprint(value) != "<nil>" {
			return value
		}
	}
	return ""
}

func sapNumber(raw any) float64 {
	switch v := raw.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	default:
		var out float64
		_, _ = fmt.Sscan(fmt.Sprint(v), &out)
		return out
	}
}

func sapPOHighWater(rows []PurchaseOrder) *time.Time {
	var max *time.Time
	for _, row := range rows {
		if row.ExternalUpdatedAt != nil && (max == nil || row.ExternalUpdatedAt.After(*max)) {
			value := *row.ExternalUpdatedAt
			max = &value
		}
	}
	return max
}

func sapDOHighWater(rows []DeliveryOrder) *time.Time {
	var max *time.Time
	for _, row := range rows {
		if row.ExternalUpdatedAt != nil && (max == nil || row.ExternalUpdatedAt.After(*max)) {
			value := *row.ExternalUpdatedAt
			max = &value
		}
	}
	return max
}

func (a *SAPB1) goodsReceiptPayload(receipt GoodsReceipt) map[string]any {
	lines := make([]map[string]any, 0, len(receipt.Lines))
	for _, line := range receipt.Lines {
		row := map[string]any{"ItemCode": line.ItemCode, "WarehouseCode": line.WarehouseCode, "Quantity": line.Quantity, "UoMCode": line.UOM}
		if receipt.ExternalDocEntry != "" {
			row["BaseEntry"] = receipt.ExternalDocEntry
		}
		if line.BaseLine > 0 {
			row["BaseLine"] = line.BaseLine
		}
		if len(line.BatchNumbers) > 0 {
			batches := make([]map[string]any, 0, len(line.BatchNumbers))
			for _, batchNo := range line.BatchNumbers {
				batches = append(batches, map[string]any{"BatchNumber": batchNo})
			}
			row["BatchNumbers"] = batches
		}
		if len(line.SerialNumbers) > 0 {
			serials := make([]map[string]any, 0, len(line.SerialNumbers))
			for _, serialNo := range line.SerialNumbers {
				serials = append(serials, map[string]any{"InternalSerialNumber": serialNo})
			}
			row["SerialNumbers"] = serials
		}
		lines = append(lines, row)
	}
	payload := map[string]any{"DocDate": receipt.PostingDate.Format("2006-01-02"), "U_AVOLEX_GRNo": receipt.ReceiptNo, "U_AVOLEX_SourceDocNo": receipt.ExternalDocNo, "DocumentLines": lines}
	if receipt.Reference != "" {
		payload["U_AVOLEX_ReceivingRef"] = receipt.Reference
	}
	return payload
}

func (a *SAPB1) proofOfDeliveryPayload(pod ProofOfDelivery) map[string]any {
	lines := make([]map[string]any, 0, len(pod.DeliveredLines))
	for _, line := range pod.DeliveredLines {
		row := map[string]any{
			"LineNum":       line.LineNo,
			"BaseLine":      line.BaseLine,
			"ItemCode":      line.ItemCode,
			"WarehouseCode": line.WarehouseCode,
			"Quantity":      line.Quantity,
			"UoMCode":       line.UOM,
		}
		if len(line.BatchNumbers) > 0 {
			row["BatchNumbers"] = line.BatchNumbers
		}
		if len(line.SerialNumbers) > 0 {
			row["SerialNumbers"] = line.SerialNumbers
		}
		lines = append(lines, row)
	}
	payload := map[string]any{
		"U_AVOLEX_PODNo":       pod.PODNo,
		"U_AVOLEX_PODStatus":   pod.Status,
		"U_AVOLEX_Recipient":   pod.RecipientName,
		"U_AVOLEX_DeliveredAt": pod.DeliveredAt.Format(time.RFC3339),
		"U_AVOLEX_ShipmentNo":  pod.ShipmentNo,
		"U_AVOLEX_Notes":       pod.DeliveryNotes,
		"U_AVOLEX_Attachment":  pod.AttachmentRef,
	}
	if pod.RecipientPhone != "" {
		payload["U_AVOLEX_RecipientPhone"] = pod.RecipientPhone
	}
	if len(pod.Exceptions) > 0 {
		payload["U_AVOLEX_Exceptions"] = strings.Join(pod.Exceptions, "; ")
	}
	if len(lines) > 0 {
		payload["U_AVOLEX_DeliveredLines"] = lines
	}
	return payload
}
