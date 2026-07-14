package repository

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestJobIdempotencyKeyIncludesBusinessContext(t *testing.T) {
	tenantID := uuid.New()
	refID := uuid.New()
	job := &domain.Job{
		TenantID:      tenantID,
		ERPType:       domain.ERPTypeSAPB1,
		ObjectType:    "ERP_GR_POST_FAILED",
		Operation:     "retry_error",
		ReferenceType: "erp_error_log",
		ReferenceID:   &refID,
	}

	key := jobIdempotencyKey(job)
	for _, part := range []string{tenantID.String(), "SAP_B1", "ERP_GR_POST_FAILED", "retry_error", "erp_error_log", refID.String()} {
		if !strings.Contains(key, part) {
			t.Fatalf("idempotency key %q missing %q", key, part)
		}
	}
}

func TestDLQReasonOnlySetForDLQ(t *testing.T) {
	if got := dlqReason(domain.JobStatusRetry, "temporary"); got != "" {
		t.Fatalf("expected retry reason to stay empty, got %q", got)
	}
	if got := dlqReason(domain.JobStatusDLQ, "poison"); got != "poison" {
		t.Fatalf("expected DLQ reason, got %q", got)
	}
}

func TestUnknownResultFailureIsTerminal(t *testing.T) {
	if !isUnknownResultFailure("UNKNOWN_RESULT: ERP may have accepted the posting") {
		t.Fatal("expected UNKNOWN_RESULT to be terminal")
	}
	if isUnknownResultFailure("ERP_GR_POST_FAILED: validation rejected") {
		t.Fatal("expected ordinary validation failure to remain retryable")
	}
}
