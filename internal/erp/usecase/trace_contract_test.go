package usecase

import (
	"testing"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
)

func TestTraceFromGoodsReceiptPayload(t *testing.T) {
	warehouseID := uuid.New()
	trace := traceFromPayload(adapter.GoodsReceipt{
		ExternalDocNo:  "PO-2026-001",
		ReceiptNo:      "RCV-2026-001",
		WarehouseID:    warehouseID.String(),
		CorrelationID:  "receiving-correlation",
		IdempotencyKey: "gr-key",
		Reference:      "receiving-id",
	})

	if trace.WarehouseID == nil || *trace.WarehouseID != warehouseID {
		t.Fatalf("expected warehouse id trace, got %#v", trace.WarehouseID)
	}
	if trace.ObjectType != "goods_receipt" || trace.ExternalDocNo != "PO-2026-001" || trace.LocalDocNo != "RCV-2026-001" {
		t.Fatalf("unexpected goods receipt trace: %#v", trace)
	}
	if trace.CorrelationID != "receiving-correlation" || trace.IdempotencyKey != "gr-key" {
		t.Fatalf("missing correlation/idempotency trace: %#v", trace)
	}
}

func TestTraceFromPODPayloadFallsBackToShipmentReference(t *testing.T) {
	trace := traceFromPayload(adapter.ProofOfDelivery{
		ExternalDocNo:     "DO-2026-001",
		ShipmentNo:        "SHP-2026-001",
		AvolexShipmentRef: "shipment-id",
	})

	if trace.ObjectType != "proof_of_delivery" {
		t.Fatalf("unexpected object type %q", trace.ObjectType)
	}
	if trace.ExternalDocNo != "DO-2026-001" || trace.LocalDocNo != "SHP-2026-001" {
		t.Fatalf("unexpected POD document references: %#v", trace)
	}
	if trace.CorrelationID != "shipment-id" {
		t.Fatalf("expected shipment reference fallback correlation, got %q", trace.CorrelationID)
	}
}
