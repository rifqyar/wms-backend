package usecase

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

type uatScenarioFile struct {
	Version     string        `json:"version"`
	AdapterType string        `json:"adapter_type"`
	P2P         []uatScenario `json:"p2p"`
	O2C         []uatScenario `json:"o2c"`
	Security    []uatScenario `json:"security"`
}

type uatScenario struct {
	ID                           string   `json:"id"`
	Name                         string   `json:"name"`
	ExternalDocNo                string   `json:"external_doc_no"`
	ExpectedStatus               string   `json:"expected_status"`
	ExpectedReconciliationStatus string   `json:"expected_reconciliation_status"`
	ExpectedConflictType         string   `json:"expected_conflict_type"`
	Evidence                     []string `json:"evidence"`
}

func TestERPUATScenarioPackCoversMandatoryBatch11Cases(t *testing.T) {
	pack := loadUATScenarioPack(t)

	requiredP2P := []string{
		"Full PO receipt",
		"Partial receipt",
		"Multiple GR against one PO",
		"Batch-controlled item",
		"Serial-controlled item",
		"PO changed before receiving",
		"PO cancelled before receiving",
		"Mapping failure and retry",
		"Duplicate PO pull",
		"ERP timeout during GR push",
	}
	requiredO2C := []string{
		"Full delivery",
		"Partial delivery",
		"Multiple shipments against one DO",
		"Failed delivery",
		"POD with attachment",
		"DO changed before allocation",
		"DO cancelled before picking",
		"Duplicate DO pull",
		"Duplicate POD event",
		"ERP timeout during POD push",
	}
	requiredSecurity := []string{
		"cross-tenant access denied",
		"unauthorized retry denied",
		"unauthorized payload access denied",
		"secrets never exposed",
	}

	assertScenarioNames(t, "P2P", pack.P2P, requiredP2P)
	assertScenarioNames(t, "O2C", pack.O2C, requiredO2C)
	assertScenarioNames(t, "Security", pack.Security, requiredSecurity)
	assertScenarioEvidence(t, pack.P2P)
	assertScenarioEvidence(t, pack.O2C)
	assertScenarioEvidence(t, pack.Security)
}

func TestMockERPUATFixturesBackScenarioExternalDocuments(t *testing.T) {
	pack := loadUATScenarioPack(t)
	mock := adapter.NewMockERP(adapter.ConnectionConfig{ERPType: domain.ERPTypeMock})

	pos, err := mock.PullPurchaseOrders(context.Background())
	if err != nil {
		t.Fatalf("pull mock POs: %v", err)
	}
	dos, err := mock.PullDeliveryOrders(context.Background())
	if err != nil {
		t.Fatalf("pull mock DOs: %v", err)
	}

	poDocs := map[string]adapter.PurchaseOrder{}
	for _, row := range pos {
		poDocs[row.DocNo] = row
	}
	doDocs := map[string]adapter.DeliveryOrder{}
	for _, row := range dos {
		doDocs[row.DocNo] = row
	}

	for _, scenario := range pack.P2P {
		if scenario.ExternalDocNo == "" {
			continue
		}
		doc, ok := poDocs[scenario.ExternalDocNo]
		if !ok {
			t.Fatalf("P2P scenario %s references missing mock PO %s", scenario.ID, scenario.ExternalDocNo)
		}
		if len(doc.Lines) == 0 {
			t.Fatalf("mock PO %s has no lines", doc.DocNo)
		}
		if doc.ExternalUpdatedAt == nil || doc.ExternalStatus == "" {
			t.Fatalf("mock PO %s lacks delta status metadata", doc.DocNo)
		}
	}

	for _, scenario := range pack.O2C {
		if scenario.ExternalDocNo == "" {
			continue
		}
		doc, ok := doDocs[scenario.ExternalDocNo]
		if !ok {
			t.Fatalf("O2C scenario %s references missing mock DO %s", scenario.ID, scenario.ExternalDocNo)
		}
		if len(doc.Lines) == 0 {
			t.Fatalf("mock DO %s has no lines", doc.DocNo)
		}
		if doc.ExternalUpdatedAt == nil || doc.ExternalStatus == "" {
			t.Fatalf("mock DO %s lacks delta status metadata", doc.DocNo)
		}
	}
}

func loadUATScenarioPack(t *testing.T) uatScenarioFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "uat_scenarios.json"))
	if err != nil {
		t.Fatalf("read UAT scenario pack: %v", err)
	}
	var pack uatScenarioFile
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatalf("decode UAT scenario pack: %v", err)
	}
	if pack.Version == "" || pack.AdapterType != string(domain.ERPTypeMock) {
		t.Fatalf("unexpected UAT pack metadata: %#v", pack)
	}
	return pack
}

func assertScenarioNames(t *testing.T, group string, got []uatScenario, required []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, scenario := range got {
		seen[scenario.Name] = true
	}
	for _, name := range required {
		if !seen[name] {
			t.Fatalf("%s UAT scenario pack missing %q", group, name)
		}
	}
}

func assertScenarioEvidence(t *testing.T, scenarios []uatScenario) {
	t.Helper()
	for _, scenario := range scenarios {
		if scenario.ID == "" || scenario.Name == "" || scenario.ExpectedStatus == "" || len(scenario.Evidence) == 0 {
			t.Fatalf("scenario lacks required evidence fields: %#v", scenario)
		}
	}
}
