package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestConflictFromDocBuildsStableDedupeKey(t *testing.T) {
	localID := uuid.New()
	lineNo := 7
	doc := domain.ImportedDocument{
		ID:                 uuid.New(),
		TenantID:           uuid.New(),
		AdapterType:        domain.ERPTypeMock,
		ExternalObjectType: "purchase_order",
		ExternalDocNo:      "PO-1001",
		SourceDocumentNo:   "PO-1001",
		TargetDocumentNo:   "IBD-PO-1001",
		LocalObjectType:    "inbound_planning",
		LocalObjectID:      &localID,
		IdempotencyKey:     "mock|po|1001",
		CorrelationID:      "corr-1",
		Status:             "ERPPurchaseOrderImported",
	}

	first := conflictFromDoc(doc, "ERP_PO_QUANTITY_CHANGED_AFTER_RECEIVING_STARTED", &lineNo, "quantity changed", map[string]any{"erp_quantity": 8}, map[string]any{"recommended_action": "manual_review"})
	second := conflictFromDoc(doc, "ERP_PO_QUANTITY_CHANGED_AFTER_RECEIVING_STARTED", &lineNo, "quantity changed", map[string]any{"erp_quantity": 9}, map[string]any{"recommended_action": "manual_review"})

	if first.DedupeKey == "" {
		t.Fatalf("expected dedupe key")
	}
	if first.DedupeKey != second.DedupeKey {
		t.Fatalf("expected stable dedupe key, got %q and %q", first.DedupeKey, second.DedupeKey)
	}
	if first.Status != domain.ConflictStatusOpen {
		t.Fatalf("expected OPEN status, got %s", first.Status)
	}
	if first.ExternalLineNo == nil || *first.ExternalLineNo != lineNo {
		t.Fatalf("expected external line number to be preserved")
	}
}

func TestExternalStatusFromPayloadRecognizesCancelledDocuments(t *testing.T) {
	status := externalStatusFromPayload([]byte(`{"DocNum":"PO-1001","Cancelled":true}`))
	if !isCancelledExternalStatus(status) {
		t.Fatalf("expected cancelled status, got %q", status)
	}

	status = externalStatusFromPayload([]byte(`{"purchase_order":{"status":"closed"}}`))
	if status != "CLOSED" {
		t.Fatalf("expected nested status, got %q", status)
	}
}

func TestStatusCompatibilityProtectsCancelledExecution(t *testing.T) {
	if statusCompatibleWithLocal("CANCELLED", "OPEN") {
		t.Fatalf("cancelled ERP status should not be compatible with open local execution")
	}
	if !statusCompatibleWithLocal("CANCELLED", "CANCELLED") {
		t.Fatalf("cancelled statuses should be compatible")
	}
}

func TestNormalizedExternalLinePrefersExternalLineNo(t *testing.T) {
	line := adapter.DocumentLine{LineNo: 3, ExternalLineNo: 12, BaseLine: 2}
	if got := normalizedExternalLine(line); got != 12 {
		t.Fatalf("expected external line no, got %d", got)
	}
}
