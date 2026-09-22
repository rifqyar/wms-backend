package usecase

import (
	"testing"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/adapter"
	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

func TestFilterPurchaseOrdersByUpdatedAtKeepsLateAndUnknownUpdates(t *testing.T) {
	since := time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC)
	before := since.Add(-time.Minute)
	after := since.Add(time.Minute)

	rows := []adapter.PurchaseOrder{
		{DocNo: "OLD", ExternalUpdatedAt: &before},
		{DocNo: "NEW", ExternalUpdatedAt: &after},
		{DocNo: "UNKNOWN"},
	}

	got := filterPurchaseOrdersByUpdatedAt(rows, &since)
	if len(got) != 2 {
		t.Fatalf("expected two rows to remain, got %d", len(got))
	}
	if got[0].DocNo != "NEW" || got[1].DocNo != "UNKNOWN" {
		t.Fatalf("unexpected filtered rows: %#v", got)
	}
}

func TestDeliveryOrderHighWaterUsesMaximumExternalUpdatedAt(t *testing.T) {
	t1 := time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(5 * time.Minute)
	rows := []adapter.DeliveryOrder{
		{DocNo: "A", ExternalUpdatedAt: &t1},
		{DocNo: "B", ExternalUpdatedAt: &t2},
	}

	got := deliveryOrderHighWater(rows)
	if got == nil || !got.Equal(t2) {
		t.Fatalf("expected high water %s, got %#v", t2, got)
	}
}

func TestNormalizeSyncSettingAppliesSafeDefaults(t *testing.T) {
	setting := &domain.SyncSetting{
		ObjectType:             "purchase_order",
		SyncBatchSize:          -1,
		SyncOverlapMinutes:     -5,
		SyncTimeoutSeconds:     0,
		SyncMaxPages:           0,
		CancellationSyncPolicy: "",
	}

	normalizeSyncSetting(setting)

	if setting.SyncBatchSize != 100 || setting.SyncOverlapMinutes != 10 || setting.SyncTimeoutSeconds != 60 || setting.SyncMaxPages != 10 {
		t.Fatalf("unsafe sync defaults were not normalized: %#v", setting)
	}
	if setting.CancellationSyncPolicy != "MARK_CANCELLED" {
		t.Fatalf("expected default cancellation policy, got %q", setting.CancellationSyncPolicy)
	}
}
