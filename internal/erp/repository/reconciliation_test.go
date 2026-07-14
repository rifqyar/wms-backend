package repository

import (
	"testing"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestPurchaseOrderLinesFromPayloadSupportsWrappedMappingFailures(t *testing.T) {
	raw := mustRepoJSON(map[string]any{
		"purchase_order": adapter.PurchaseOrder{
			DocNo: "PO-1001",
			Lines: []adapter.DocumentLine{
				{LineNo: 0, ItemCode: "SKU-1", Quantity: 12},
			},
		},
		"error": "FAILED_MAPPING",
	}, map[string]any{})

	lines := purchaseOrderLinesFromPayload(raw)
	if len(lines) != 1 {
		t.Fatalf("expected one line, got %d", len(lines))
	}
	if lines[0].LineNo != 1 || lines[0].ExternalLineNo != 1 || lines[0].Quantity != 12 {
		t.Fatalf("line was not normalized: %#v", lines[0])
	}
}

func TestGoodsReceiptPostedQuantitySupportsRequestResponseEnvelope(t *testing.T) {
	raw := mustRepoJSON(map[string]any{
		"request": adapter.GoodsReceipt{
			ReceiptNo: "GR-1",
			Lines: []adapter.DocumentLine{
				{LineNo: 1, Quantity: 4},
				{LineNo: 2, Quantity: 6.5},
			},
		},
		"response": map[string]any{"accepted": true},
	}, map[string]any{})

	if got := goodsReceiptPostedQuantity(raw); got != 10.5 {
		t.Fatalf("expected posted quantity 10.5, got %v", got)
	}
}

func TestReconciliationItemMarksMappingContext(t *testing.T) {
	localID := uuid.New()
	doc := domain.ImportedDocument{
		ID:                 uuid.New(),
		TenantID:           uuid.New(),
		AdapterType:        domain.ERPTypeMock,
		ExternalObjectType: "delivery_order",
		ExternalDocNo:      "DO-1",
		SourceDocumentNo:   "DO-1",
		TargetDocumentNo:   "OBD-1",
		Direction:          "inbound",
		LocalObjectType:    "outbound_request",
		LocalObjectID:      &localID,
		Status:             "AvolexOutboundCreatedFromERPDO",
	}

	item := reconciliationItem(uuid.New(), doc, "ERP_DO_VS_AVOLEX_OUTBOUND", domain.ReconciliationStatusMatched, "ok")
	if item.ExternalDocNo != "DO-1" || item.TargetDocumentNo != "OBD-1" || item.LocalObjectID == nil || *item.LocalObjectID != localID {
		t.Fatalf("reconciliation item lost mapping context: %#v", item)
	}
	if item.Severity != "INFO" {
		t.Fatalf("expected matched severity INFO, got %q", item.Severity)
	}
}
