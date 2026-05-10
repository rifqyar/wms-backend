package main

import (
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/gorm"

	form_domain "github.com/rifqyar/wms-backend/internal/forms/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

func SeedForms(tenants map[string]*shared_domain.Tenant) {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS forms;")
	db.AutoMigrate(
		&form_domain.Form{},
		&form_domain.FormVersion{},
		&form_domain.FormField{},
		&form_domain.TransactionExtension{},
	)

	for code, t := range tenants {
		if code == "PLATFORM" {
			continue // No forms for platform usually
		}

		// Create a standard Inbound QC Form
		formID := createForm(db, t.ID, "QC-INB", "Inbound Quality Control Checklist", "INBOUND")

		// Setup fields
		versionID := createFormVersion(db, t.ID, formID, 1, `{"title": "Inbound QC Checklist", "description": "Standard QC for received goods"}`)

		createFormField(db, t.ID, versionID, "qc_passed", "QC Passed?", 1 /* boolean/checkbox */, `{"required": true}`, nil, 1)
		createFormField(db, t.ID, versionID, "temperature", "Temperature (C)", 2 /* number */, `{"min": -30, "max": 40}`, nil, 2)
		createFormField(db, t.ID, versionID, "notes", "Inspector Notes", 3 /* text */, `{}`, nil, 3)

		// Example of dynamic tenant specific forms
		if code == "INDOFOOD" || code == "UNILEVER" || code == "KALBE" || code == "FROZEN" {
			// Food safety form
			fsFormID := createForm(db, t.ID, "FOOD-SAFTY", "Food Safety Compliance", "INBOUND")
			fsVersionID := createFormVersion(db, t.ID, fsFormID, 1, `{"title": "Food Safety", "description": "FDA / BPOM compliance checklist"}`)
			createFormField(db, t.ID, fsVersionID, "expiry_checked", "Expiry Date Checked", 1, `{"required": true}`, nil, 1)
			createFormField(db, t.ID, fsVersionID, "packaging_intact", "Packaging Intact", 1, `{"required": true}`, nil, 2)
			createFormField(db, t.ID, fsVersionID, "hygiene_score", "Hygiene Score (1-10)", 2, `{"min": 1, "max": 10}`, nil, 3)
		}
	}

	log_.Info("seeded forms safely")
}

func createForm(db *gorm.DB, tenantID uuid.UUID, code, name, module string) uuid.UUID {
	var f form_domain.Form
	if err := db.Where("tenant_id = ? AND form_code = ?", tenantID, code).First(&f).Error; err != nil {
		f = form_domain.Form{
			ID:             uuid.New(),
			TenantID:       tenantID,
			FormCode:       code,
			FormName:       name,
			ModuleCode:     module,
			CurrentVersion: 1,
			IsActive:       true,
		}
		db.Create(&f)
	}
	return f.ID
}

func createFormVersion(db *gorm.DB, tenantID, formID uuid.UUID, version int, schemaStr string) uuid.UUID {
	var fv form_domain.FormVersion
	if err := db.Where("tenant_id = ? AND form_id = ? AND version_no = ?", tenantID, formID, version).First(&fv).Error; err != nil {
		fv = form_domain.FormVersion{
			ID:         uuid.New(),
			TenantID:   tenantID,
			FormID:     formID,
			VersionNo:  version,
			SchemaJSON: []byte(schemaStr),
		}
		db.Create(&fv)
	}
	return fv.ID
}

func createFormField(db *gorm.DB, tenantID, versionID uuid.UUID, name, label string, fType int16, rules string, options []string, order int) {
	var ff form_domain.FormField
	if err := db.Where("tenant_id = ? AND form_version_id = ? AND field_name = ?", tenantID, versionID, name).First(&ff).Error; err != nil {

		optBytes, _ := json.Marshal(options)
		if len(options) == 0 {
			optBytes = nil
		}

		ff = form_domain.FormField{
			ID:              uuid.New(),
			TenantID:        tenantID,
			FormVersionID:   versionID,
			FieldName:       name,
			FieldLabel:      label,
			FieldType:       fType,
			ValidationRules: []byte(rules),
			FieldOptions:    optBytes,
			SortOrder:       order,
		}
		db.Create(&ff)
	}
}
