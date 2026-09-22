package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestNextRetryAtUsesCappedExponentialBackoff(t *testing.T) {
	now := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)

	if got := nextRetryAt(now, 1); !got.Equal(now.Add(time.Minute)) {
		t.Fatalf("attempt 1 delay mismatch: %s", got.Sub(now))
	}
	if got := nextRetryAt(now, 4); !got.Equal(now.Add(8 * time.Minute)) {
		t.Fatalf("attempt 4 delay mismatch: %s", got.Sub(now))
	}
	if got := nextRetryAt(now, 10); !got.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("expected capped delay, got %s", got.Sub(now))
	}
}

func TestRetryablePostingStatusAllowsFailedAndRetryOnly(t *testing.T) {
	for _, status := range []string{"ERPGRPostingFailed", "ERPPODPostingRetryRequested", "QUEUED"} {
		if !isRetryablePostingStatus(status) {
			t.Fatalf("expected %s to be retryable", status)
		}
	}
	for _, status := range []string{"ERPGRPosted", "ERPPODPosted", "DUPLICATE", "UNKNOWN_RESULT", "ERPUnknownResult"} {
		if isRetryablePostingStatus(status) {
			t.Fatalf("expected %s to be terminal", status)
		}
	}
}

func TestPostingFailureClassificationQuarantinesUnknownResult(t *testing.T) {
	err := adapter.UnknownResultError("SAP B1 goods_receipts post", context.DeadlineExceeded)
	docStatus, syncStatus, errorType, message := postingFailureClassification(err, "ERPGRPostingFailed", "ERP_GR_POST_FAILED")

	if docStatus != "UNKNOWN_RESULT" || syncStatus != "UNKNOWN_RESULT" || errorType != "ERP_UNKNOWN_RESULT" {
		t.Fatalf("unexpected classification: %s %s %s", docStatus, syncStatus, errorType)
	}
	if !strings.Contains(message, "external lookup") || !strings.Contains(message, "reconciliation") {
		t.Fatalf("expected external lookup and reconciliation guidance, got %q", message)
	}
}

func TestProcessRetryJobRejectsMalformedPostingPayloadsBeforeReplay(t *testing.T) {
	svc := NewService(nil, nil)

	cases := []domain.Job{
		{
			ID:         uuid.New(),
			TenantID:   uuid.New(),
			ERPType:    domain.ERPTypeMock,
			ObjectType: "ERP_GR_POST_FAILED",
			Operation:  "retry_gr",
			Payload:    []byte(`{"external_doc_no":`),
		},
		{
			ID:         uuid.New(),
			TenantID:   uuid.New(),
			ERPType:    domain.ERPTypeMock,
			ObjectType: "ERP_POD_POST_FAILED",
			Operation:  "retry_pod",
			Payload:    []byte(`{"pod_no":`),
		},
	}

	for _, job := range cases {
		err := svc.processRetryJob(context.Background(), job)
		if err == nil {
			t.Fatalf("expected malformed payload to be rejected for %s", job.ObjectType)
		}
		if !strings.Contains(err.Error(), "decode") {
			t.Fatalf("expected decode error for poison payload, got %v", err)
		}
	}
}

func TestProcessRetryJobRejectsUnsupportedOperation(t *testing.T) {
	svc := NewService(nil, nil)
	err := svc.processRetryJob(context.Background(), domain.Job{
		ID:         uuid.New(),
		TenantID:   uuid.New(),
		ERPType:    domain.ERPTypeMock,
		ObjectType: "MASTER_DATA_SYNC",
		Operation:  "retry_unknown",
		Payload:    []byte(`{}`),
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported ERP retry job") {
		t.Fatalf("expected unsupported retry job validation error, got %v", err)
	}
}
