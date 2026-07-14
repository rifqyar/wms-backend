package adapter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestGenericRESTPurchaseOrderFixtureMapsPaginationNullsAndLines(t *testing.T) {
	updatedAt := time.Date(2026, 7, 15, 9, 30, 0, 0, time.UTC)
	var capturedQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		if got := r.Header.Get("Authorization"); got != "Bearer secret-token" {
			t.Fatalf("expected bearer auth header, got %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"id":         "1001",
					"po_number":  "PO-GEN-1001",
					"supplier":   nil,
					"updated_at": updatedAt.Format(time.RFC3339),
					"status":     "released",
					"due_date":   "2026-07-20",
					"lines": []map[string]any{
						{"lineNum": 7, "baseLine": 6, "itemCode": "SKU-1", "whsCode": "WH-JKT-01", "openQty": "12.5", "uomCode": "PCS"},
					},
				},
			},
			"next_cursor":        "page-2",
			"continuation_token": "token-2",
			"has_more":           true,
		})
	}))
	defer server.Close()

	client := NewGenericREST(ConnectionConfig{
		ERPType:            domain.ERPTypeGenericREST,
		BaseURL:            server.URL,
		AuthenticationMode: domain.AuthModeBearer,
		PasswordSecret:     "secret-token",
		EndpointMapping:    map[string]string{"purchase_orders": "/purchase-orders"},
		FieldMapping:       map[string]map[string]string{"purchase_orders": {}},
	})

	since := time.Date(2026, 7, 15, 8, 0, 0, 0, time.UTC)
	result, err := client.PullPurchaseOrdersDelta(context.Background(), PullOptions{
		Since:             &since,
		BatchSize:         50,
		Cursor:            "page-1",
		ContinuationToken: "token-1",
	})
	if err != nil {
		t.Fatalf("PullPurchaseOrdersDelta failed: %v", err)
	}
	if capturedQuery == "" || !containsAll(capturedQuery, "updated_since=", "limit=50", "cursor=page-1", "continuation_token=token-1") {
		t.Fatalf("delta query did not include checkpoint pagination parameters: %q", capturedQuery)
	}
	if result.NextCursor != "page-2" || result.ContinuationToken != "token-2" || !result.HasMore {
		t.Fatalf("pagination metadata not preserved: %#v", result)
	}
	if result.HighWaterMark == nil || !result.HighWaterMark.Equal(updatedAt) {
		t.Fatalf("high-water mark mismatch: %v", result.HighWaterMark)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("expected one document, got %d", len(result.Documents))
	}
	doc := result.Documents[0]
	if doc.SupplierCode != "" {
		t.Fatalf("expected null supplier to stay empty, got %q", doc.SupplierCode)
	}
	line := doc.Lines[0]
	if line.LineNo != 8 || line.ExternalLineNo != 7 || line.BaseLine != 6 || line.UOM != "PCS" || line.Quantity != 12.5 {
		t.Fatalf("line mapping lost contract fields: %#v", line)
	}
}

func TestSAPB1FixturesMapLineNumbersUOMAndPayloadExtensions(t *testing.T) {
	po := sapPurchaseOrder(map[string]any{
		"DocEntry":       900001,
		"DocNum":         "PO-SAP-1001",
		"CardCode":       "SUP-1",
		"DocumentStatus": "bost_Open",
		"DocDueDate":     "2026-07-20",
		"UpdateDate":     "2026-07-15",
		"DocumentLines": []any{
			map[string]any{"LineNum": float64(0), "ItemCode": "SKU-BATCH", "WarehouseCode": "WH-JKT-01", "Quantity": "5", "UoMCode": "PCS"},
		},
	})
	if po.DocEntry != "900001" || po.DocNo != "PO-SAP-1001" || po.SupplierCode != "SUP-1" {
		t.Fatalf("SAP PO header mapping mismatch: %#v", po)
	}
	if len(po.Lines) != 1 || po.Lines[0].LineNo != 1 || po.Lines[0].ExternalLineNo != 0 || po.Lines[0].UOM != "PCS" {
		t.Fatalf("SAP PO line mapping mismatch: %#v", po.Lines)
	}

	sap := NewSAPB1(ConnectionConfig{ERPType: domain.ERPTypeSAPB1})
	payload := sap.goodsReceiptPayload(GoodsReceipt{
		ExternalDocEntry: "900001",
		ExternalDocNo:    "PO-SAP-1001",
		ReceiptNo:        "GR-1001",
		PostingDate:      time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC),
		Lines: []DocumentLine{{
			BaseLine:      0,
			ItemCode:      "SKU-BATCH",
			WarehouseCode: "WH-JKT-01",
			Quantity:      5,
			UOM:           "PCS",
			BatchNumbers:  []string{"BATCH-1"},
			SerialNumbers: []string{"SER-1"},
		}},
	})
	lines := payload["DocumentLines"].([]map[string]any)
	if lines[0]["UoMCode"] != "PCS" || lines[0]["BaseEntry"] != "900001" {
		t.Fatalf("SAP GR payload lost base/UOM fields: %#v", lines[0])
	}
	if len(lines[0]["BatchNumbers"].([]map[string]any)) != 1 || len(lines[0]["SerialNumbers"].([]map[string]any)) != 1 {
		t.Fatalf("SAP GR payload lost batch/serial fields: %#v", lines[0])
	}

	podPayload := sap.proofOfDeliveryPayload(ProofOfDelivery{
		PODNo:         "POD-1001",
		ShipmentNo:    "SHP-1001",
		RecipientName: "Receiver",
		Status:        "DELIVERED",
		DeliveredAt:   time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC),
		AttachmentRef: "s3://pod/photo.jpg",
		DeliveredLines: []DocumentLine{{
			LineNo:        1,
			BaseLine:      0,
			ItemCode:      "SKU-SERIAL",
			WarehouseCode: "WH-JKT-01",
			Quantity:      1,
			UOM:           "PCS",
			SerialNumbers: []string{"SER-2"},
		}},
	})
	if podPayload["U_AVOLEX_Attachment"] != "s3://pod/photo.jpg" {
		t.Fatalf("SAP POD payload lost attachment reference: %#v", podPayload)
	}
	if len(podPayload["U_AVOLEX_DeliveredLines"].([]map[string]any)) != 1 {
		t.Fatalf("SAP POD payload lost delivered line details: %#v", podPayload)
	}
}

func TestMockERPDeltaHonorsBatchAndHighWaterMark(t *testing.T) {
	mock := NewMockERP(ConnectionConfig{ERPType: domain.ERPTypeMock})

	result, err := mock.PullPurchaseOrdersDelta(context.Background(), PullOptions{BatchSize: 1})
	if err != nil {
		t.Fatalf("PullPurchaseOrdersDelta failed: %v", err)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("expected batch size to limit documents to 1, got %d", len(result.Documents))
	}
	if result.HighWaterMark == nil {
		t.Fatal("expected high-water mark from mock fixture")
	}

	full, err := mock.PullPurchaseOrdersDelta(context.Background(), PullOptions{})
	if err != nil {
		t.Fatalf("full PullPurchaseOrdersDelta failed: %v", err)
	}
	if full.HighWaterMark == nil {
		t.Fatal("expected high-water mark from full mock fixture")
	}
	later := full.HighWaterMark.Add(time.Second)
	empty, err := mock.PullPurchaseOrdersDelta(context.Background(), PullOptions{Since: &later})
	if err != nil {
		t.Fatalf("PullPurchaseOrdersDelta with since failed: %v", err)
	}
	if len(empty.Documents) != 0 || empty.HighWaterMark != nil {
		t.Fatalf("expected no rows past high-water mark, got %#v", empty)
	}
}

func containsAll(value string, needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(value, needle) {
			return false
		}
	}
	return true
}
