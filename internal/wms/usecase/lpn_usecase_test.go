package usecase

import (
	"testing"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

func TestValidateParentChildHierarchy(t *testing.T) {
	pallet, carton, tote, innerPack := domain.HUTypePallet, domain.HUTypeCarton, domain.HUTypeTote, domain.HUTypeInnerPack
	tests := []struct {
		name    string
		parent  domain.HUType
		child   domain.HUType
		allowed bool
	}{
		{"pallet carton", pallet, carton, true},
		{"pallet tote", pallet, tote, true},
		{"carton inner pack", carton, innerPack, true},
		{"tote inner pack", tote, innerPack, true},
		{"carton carton", carton, carton, false},
		{"inner pack carton", innerPack, carton, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parent, child := domain.HandlingUnit{HUType: &test.parent}, domain.HandlingUnit{HUType: &test.child}
			err := validateParentChild(&parent, &child)
			if test.allowed && err != nil {
				t.Fatalf("valid containment rejected: %v", err)
			}
			if !test.allowed && err == nil {
				t.Fatal("invalid containment accepted")
			}
		})
	}
}

func TestRollupKeepsMixedSKUsAndLotsSeparate(t *testing.T) {
	productA, productB := uuid.New(), uuid.New()
	rollups := map[string]LPNContentRollup{}
	addRollup(rollups, productA, "LOT-A", 2)
	addRollup(rollups, productA, "LOT-A", 3)
	addRollup(rollups, productA, "LOT-B", 1)
	addRollup(rollups, productB, "", 4)

	var rows []LPNContentRollup
	for _, row := range rollups {
		rows = append(rows, row)
	}
	if len(rows) != 3 {
		t.Fatalf("expected 3 product/lot rollups, got %d", len(rows))
	}
	if distinctProductCount(rows) != 2 {
		t.Fatalf("expected mixed SKU rollup")
	}
	if rollups[productA.String()+"|LOT-A"].Qty != 5 {
		t.Fatalf("expected consolidated lot quantity")
	}
}
