package usecase

import (
	"testing"

	"github.com/rifqyar/wms-backend/internal/oms/domain"
)

func TestApplyDiscountsSeparatesHeaderAndLineRules(t *testing.T) {
	rules := []domain.DiscountRule{
		{RuleCode: "LINE10", RuleName: "Line 10", DiscountType: "PERCENT", DiscountScope: "LINE", Rate: 10, Priority: 10},
		{RuleCode: "HDR5", RuleName: "Header 5", DiscountType: "PERCENT", DiscountScope: "HEADER", Rate: 5, Priority: 20},
	}

	lineDiscount, lineApplications := applyDiscounts(1000, rules, false)
	if lineDiscount != 100 {
		t.Fatalf("expected line discount 100, got %v", lineDiscount)
	}
	if len(lineApplications) != 1 || lineApplications[0]["rule_code"] != "LINE10" {
		t.Fatalf("expected only LINE10 application, got %#v", lineApplications)
	}

	headerDiscount, headerApplications := applyDiscounts(1000, rules, true)
	if headerDiscount != 50 {
		t.Fatalf("expected header discount 50, got %v", headerDiscount)
	}
	if len(headerApplications) != 1 || headerApplications[0]["rule_code"] != "HDR5" {
		t.Fatalf("expected only HDR5 application, got %#v", headerApplications)
	}
}

func TestApplyTaxDefaultsAndExemption(t *testing.T) {
	defaultTax, defaultApplication := applyTax(1000, nil)
	if defaultTax != 110 {
		t.Fatalf("expected default PPN 11 tax of 110, got %v", defaultTax)
	}
	if defaultApplication["rule_code"] != "DEFAULT_PPN_11" {
		t.Fatalf("expected DEFAULT_PPN_11 application, got %#v", defaultApplication)
	}

	exemptTax, exemptApplication := applyTax(1000, []domain.TaxRule{{RuleCode: "EXEMPT", IsTaxExempt: true, Rate: 12}})
	if exemptTax != 0 {
		t.Fatalf("expected exempt tax 0, got %v", exemptTax)
	}
	if exemptApplication["is_tax_exempt"] != true {
		t.Fatalf("expected exempt application, got %#v", exemptApplication)
	}
}
