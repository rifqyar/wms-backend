package usecase

import (
	"testing"

	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
)

func TestERPAlertForErrorOperationalTypes(t *testing.T) {
	tests := []struct {
		errorType string
		wantType  projection_domain.AlertType
		wantOK    bool
	}{
		{errorType: "ERP_CONNECTION_FAILED", wantType: projection_domain.AlertTypeERPConnectionDown, wantOK: true},
		{errorType: "ERP_AUTH_FAILED", wantType: projection_domain.AlertTypeERPAuthFailed, wantOK: true},
		{errorType: "ERP_UNKNOWN_RESULT", wantType: projection_domain.AlertTypeERPUnknownResult, wantOK: true},
		{errorType: "ERP_CHECKPOINT_ADVANCE_FAILED", wantType: projection_domain.AlertTypeERPSyncFailed, wantOK: true},
		{errorType: "NOT_AN_ERP_ALERT", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.errorType, func(t *testing.T) {
			gotType, _, gotOK := erpAlertForError(tt.errorType)
			if gotOK != tt.wantOK {
				t.Fatalf("erpAlertForError(%q) ok = %v, want %v", tt.errorType, gotOK, tt.wantOK)
			}
			if gotType != tt.wantType {
				t.Fatalf("erpAlertForError(%q) type = %q, want %q", tt.errorType, gotType, tt.wantType)
			}
		})
	}
}
