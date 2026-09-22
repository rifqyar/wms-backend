package usecase

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestERPBatch12ProductionRunbookDocumentsExist(t *testing.T) {
	docs := map[string][]string{
		"erp_integration_architecture.md":                {"P2P", "O2C", "UNKNOWN_RESULT"},
		"erp_integration_configuration_guide.md":         {"sync_batch_size", "test-connection", "reconciliation"},
		"erp_integration_environment_variables.md":       {"JWT", "ERP connection", "Production"},
		"erp_integration_secret_management.md":           {"encrypted at rest", "Rotation", "payload"},
		"erp_integration_tenant_onboarding.md":           {"feature flag", "checkpoints", "tenant"},
		"erp_integration_sap_b1_connection_checklist.md": {"Service Layer", "TLS", "Duplicate"},
		"erp_integration_mapping_checklist.md":           {"External line", "UOM", "Sign-Off"},
		"erp_integration_uat_checklist.md":               {"Full PO receipt", "Duplicate POD event", "cross-tenant"},
		"erp_integration_cutover_checklist.md":           {"Freeze window", "Initial checkpoint", "Hypercare"},
		"erp_integration_rollback_plan.md":               {"stop ERP schedulers", "preserve warehouse transactions", "resume"},
		"erp_integration_incident_response.md":           {"Severity", "Do not blindly retry", "Recovery"},
		"erp_integration_reconciliation_guide.md":        {"ERP PO vs Avolex inbound", "POST /api/v1/integration/erp/reconciliation/run", "RESOLVED"},
		"erp_integration_retry_replay_guide.md":          {"retry-queue", "Replay", "UNKNOWN_RESULT"},
		"erp_integration_support_troubleshooting.md":     {"Health", "Escalation Bundle", "idempotency"},
	}

	for name, required := range docs {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", name))
			if err != nil {
				t.Fatalf("read runbook document %s: %v", name, err)
			}
			body := string(raw)
			for _, term := range required {
				if !strings.Contains(body, term) {
					t.Fatalf("%s missing required term %q", name, term)
				}
			}
		})
	}
}
