package usecase

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type insomniaExport struct {
	Resources []insomniaResource `json:"resources"`
}

type insomniaResource struct {
	ID     string `json:"_id"`
	Type   string `json:"_type"`
	Name   string `json:"name"`
	Method string `json:"method"`
	URL    string `json:"url"`
}

func TestERPUATInsomniaCollectionCoversMandatoryOperations(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "insomnia_erp_uat_collection.json"))
	if err != nil {
		t.Fatalf("read ERP UAT insomnia collection: %v", err)
	}
	var collection insomniaExport
	if err := json.Unmarshal(raw, &collection); err != nil {
		t.Fatalf("decode ERP UAT insomnia collection: %v", err)
	}

	required := []string{
		"Enable Mock ERP Feature Flag",
		"Integration Health",
		"Test Mock ERP Connection",
		"P2P 01-09 Pull Mock Purchase Orders",
		"P2P Evidence - Imported PO Traceability",
		"P2P 10 Manual GR Push Timeout/Unknown Result Harness",
		"O2C 01-08 Pull Mock Delivery Orders",
		"O2C Evidence - Imported DO Traceability",
		"O2C 05/09/10 Manual POD Push Attachment/Duplicate/Timeout Harness",
		"Run Bulk Reconciliation",
		"List Reconciliation Results",
		"Detect ERP Conflicts",
		"List Retry Queue / DLQ",
		"Replay DLQ Job",
		"Authorized Payload Access",
		"Security - Cross-Tenant Access Denied",
		"Security - Unauthorized Retry Denied",
	}

	requests := map[string]insomniaResource{}
	for _, resource := range collection.Resources {
		if resource.Type == "request" {
			requests[resource.Name] = resource
		}
	}
	for _, name := range required {
		resource, ok := requests[name]
		if !ok {
			t.Fatalf("ERP UAT Insomnia collection missing request %q", name)
		}
		if resource.Method == "" || resource.URL == "" {
			t.Fatalf("ERP UAT request %q lacks method or URL: %#v", name, resource)
		}
	}
}
