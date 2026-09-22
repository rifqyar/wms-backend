package repository

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestPrepareImportedDocumentAddsTraceabilityContract(t *testing.T) {
	tenantID := uuid.New()
	localID := uuid.New()
	warehouseID := uuid.New()

	doc := &domain.ImportedDocument{
		TenantID:           tenantID,
		WarehouseID:        &warehouseID,
		AdapterType:        domain.ERPTypeSAPB1,
		ExternalObjectType: "purchase_order",
		ExternalDocEntry:   "431",
		ExternalDocNo:      "PO-1001",
		Direction:          "inbound",
		LocalObjectType:    "inbound_planning",
		LocalObjectID:      &localID,
	}

	prepareImportedDocument(doc)

	if doc.ExternalDocNum != "PO-1001" {
		t.Fatalf("expected external doc num to mirror external doc no, got %q", doc.ExternalDocNum)
	}
	if doc.SourceDocumentNo != "PO-1001" {
		t.Fatalf("expected source document reference, got %q", doc.SourceDocumentNo)
	}
	if doc.TargetDocumentNo != localID.String() {
		t.Fatalf("expected target document reference from local object id, got %q", doc.TargetDocumentNo)
	}
	if doc.AvolexEntityType != "inbound_planning" || doc.AvolexEntityID == nil || *doc.AvolexEntityID != localID {
		t.Fatalf("expected Avolex entity linkage to mirror local object linkage")
	}
	if doc.IdempotencyKey == "" || !strings.Contains(doc.IdempotencyKey, "SAP_B1|purchase_order|431|PO-1001|HEADER|inbound_planning|"+localID.String()+"|inbound") {
		t.Fatalf("idempotency key does not include required business context: %q", doc.IdempotencyKey)
	}
	if doc.CorrelationID != doc.IdempotencyKey {
		t.Fatalf("expected correlation id to default to idempotency key")
	}
}

func TestPrepareImportedDocumentPreservesProvidedCorrelationAndTarget(t *testing.T) {
	doc := &domain.ImportedDocument{
		TenantID:           uuid.New(),
		AdapterType:        domain.ERPTypeMock,
		ExternalObjectType: "proof_of_delivery",
		ExternalDocNo:      "POD-9001",
		SourceDocumentNo:   "DO-9001",
		TargetDocumentNo:   "SHIP-9001",
		Direction:          "outbound",
		CorrelationID:      "shipment-correlation",
		IdempotencyKey:     "provided-key",
	}

	prepareImportedDocument(doc)

	if doc.SourceDocumentNo != "DO-9001" || doc.TargetDocumentNo != "SHIP-9001" {
		t.Fatalf("explicit source/target references were not preserved")
	}
	if doc.CorrelationID != "shipment-correlation" {
		t.Fatalf("explicit correlation id was not preserved")
	}
	if doc.IdempotencyKey != "provided-key" {
		t.Fatalf("explicit idempotency key was not preserved")
	}
}
