package usecase

import (
	"testing"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/forms/domain"
)

func TestValidateDynamicDataRejectsMissingRequiredAndUnknownFields(t *testing.T) {
	form, version := validationFixture(false)

	_, err := validateDynamicData(form, version, []byte(`{"unknown":"x"}`))
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateDynamicDataAcceptsValidPayload(t *testing.T) {
	form, version := validationFixture(false)

	_, err := validateDynamicData(form, version, []byte(`{
		"temperature": {"value": -18.5, "unit": "C"},
		"batch_no": "BATCH-001",
		"storage_condition": "frozen"
	}`))
	if err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}
}

func TestValidateDynamicDataRejectsOutOfRangeTemperature(t *testing.T) {
	form, version := validationFixture(false)

	_, err := validateDynamicData(form, version, []byte(`{
		"temperature": {"value": 10, "unit": "C"},
		"batch_no": "BATCH-001",
		"storage_condition": "frozen"
	}`))
	if err == nil {
		t.Fatal("expected temperature validation error")
	}
}

func validationFixture(allowUnknown bool) (*domain.Form, *domain.FormVersion) {
	formID := uuid.New()
	versionID := uuid.New()
	form := &domain.Form{
		ID:                 formID,
		AllowUnknownFields: allowUnknown,
		ProcessType:        domain.ProcessInboundReceiving,
		IsActive:           true,
	}
	version := &domain.FormVersion{
		ID:       versionID,
		FormID:   formID,
		IsActive: true,
		Fields: []domain.FormField{
			{
				ID:              uuid.New(),
				FormID:          formID,
				FormVersionID:   versionID,
				FieldKey:        "temperature",
				FieldLabel:      "Temperature",
				FieldType:       domain.FieldTypeTemperature,
				IsRequired:      true,
				Unit:            "C",
				ValidationRules: []byte(`{"temperature_range":{"min":-30,"max":-10},"decimal_precision":1}`),
			},
			{
				ID:            uuid.New(),
				FormID:        formID,
				FormVersionID: versionID,
				FieldKey:      "batch_no",
				FieldLabel:    "Batch No",
				FieldType:     domain.FieldTypeText,
				IsRequired:    true,
			},
			{
				ID:            uuid.New(),
				FormID:        formID,
				FormVersionID: versionID,
				FieldKey:      "storage_condition",
				FieldLabel:    "Storage Condition",
				FieldType:     domain.FieldTypeSelect,
				Options:       []byte(`[{"label":"Frozen","value":"frozen"},{"label":"Chilled","value":"chilled"}]`),
			},
		},
	}
	form.ActiveVersion = version
	return form, version
}
