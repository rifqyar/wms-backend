package usecase

import (
	"testing"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

func TestRequiredReplenishmentQtyForMinMaxAndDemand(t *testing.T) {
	policy := domain.ReplenishmentPolicy{ProductID: uuid.New(), TargetBinID: uuid.New(), MinQty: 10, MaxQty: 40}

	qty, _ := requiredReplenishmentQty(ReplenishmentTriggerMinMax, policy, 4, nil)
	if qty != 36 {
		t.Fatalf("min/max qty = %v, want 36", qty)
	}
	qty, _ = requiredReplenishmentQty(ReplenishmentTriggerMinMax, policy, 12, nil)
	if qty != 0 {
		t.Fatalf("qty above minimum = %v, want 0", qty)
	}

	qty, _ = requiredReplenishmentQty(ReplenishmentTriggerDemand, policy, 4, []ReplenishmentDemand{
		{ProductID: policy.ProductID, TargetBinID: policy.TargetBinID, Qty: 20},
	})
	if qty != 16 {
		t.Fatalf("demand shortage qty = %v, want 16", qty)
	}
}

func TestReplenishmentPriorityRaisesWaveAboveThreshold(t *testing.T) {
	minMax := replenishmentPriority(5, ReplenishmentTriggerMinMax, 10, 40)
	wave := replenishmentPriority(5, ReplenishmentTriggerWave, 10, 40)
	if wave <= minMax {
		t.Fatalf("wave priority %v must exceed threshold priority %v", wave, minMax)
	}
}

func TestNormalizeReplenishmentTriggerRejectsUnknownTrigger(t *testing.T) {
	if _, err := normalizeReplenishmentTrigger("ad hoc"); err == nil {
		t.Fatal("unknown trigger should be rejected")
	}
}
