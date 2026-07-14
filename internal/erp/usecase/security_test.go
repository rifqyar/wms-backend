package usecase

import (
	"strings"
	"testing"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestValidateConnectionSecurityRejectsInsecureProductionConfig(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	err := validateConnectionSecurity(SaveConnectionInput{
		ERPType:    domain.ERPTypeSAPB1,
		BaseURL:    "http://sap.internal",
		SSLEnabled: true,
	})
	if err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatalf("expected production HTTP endpoint rejection, got %v", err)
	}

	err = validateConnectionSecurity(SaveConnectionInput{
		ERPType:    domain.ERPTypeGenericREST,
		BaseURL:    "https://erp.example.com",
		SSLEnabled: false,
	})
	if err == nil || !strings.Contains(err.Error(), "TLS") {
		t.Fatalf("expected production TLS disabled rejection, got %v", err)
	}
}

func TestValidateConnectionSecurityAllowsMockWithoutEndpoint(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	if err := validateConnectionSecurity(SaveConnectionInput{ERPType: domain.ERPTypeMock, MockMode: true}); err != nil {
		t.Fatalf("mock connection should not require external TLS config: %v", err)
	}
}
