package main

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/master/domain"
	shared "github.com/rifqyar/wms-backend/internal/shared/domain"
)

func SeedProducts(tenants map[string]*shared.Tenant) map[string]*domain.Product {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS master;")
	db.AutoMigrate(&domain.ProductCategory{}, &domain.CategoryAttribute{}, &domain.Product{}, &domain.Customer{}, &domain.Supplier{}, &domain.Carrier{})

	// --- Suppliers & Customers ---
	createSupplier(db, tenants["FROZEN"].ID, "SUP-FROZEN-01", "Global Cold Catch Ltd")
	createCustomer(db, tenants["FROZEN"].ID, "CUST-FROZEN-01", "HyperMart Indonesia")

	createSupplier(db, tenants["STEEL"].ID, "SUP-STEEL-01", "Krakatau Raw Materials")
	createCustomer(db, tenants["STEEL"].ID, "CUST-STEEL-01", "Construction Corp Asia")

	createSupplier(db, tenants["INDOFOOD"].ID, "SUP-INDOFOOD-01", "Bogasari Flour Mills")
	createCustomer(db, tenants["INDOFOOD"].ID, "CUST-INDOFOOD-01", "Alfamart Distribution Center")

	createSupplier(db, tenants["UNILEVER"].ID, "SUP-UNILEVER-01", "PT Oleochemicals Indonesia")
	createCustomer(db, tenants["UNILEVER"].ID, "CUST-UNILEVER-01", "Indomaret Central")

	createSupplier(db, tenants["KALBE"].ID, "SUP-KALBE-01", "PT Global Pharma Raw")
	createCustomer(db, tenants["KALBE"].ID, "CUST-KALBE-01", "Century Healthcare")

	createSupplier(db, tenants["GGRM"].ID, "SUP-GGRM-01", "PT Tembakau Nusantara")
	createCustomer(db, tenants["GGRM"].ID, "CUST-GGRM-01", "Grosir Madura Distribusi")

	// --- Categories ---
	catFrozen := createCategory(db, tenants["FROZEN"].ID, "CAT-FROZEN", "Frozen Foods")
	catSteel := createCategory(db, tenants["STEEL"].ID, "CAT-STEEL", "Raw Steel")

	catIndofood := createCategory(db, tenants["INDOFOOD"].ID, "CAT-NOODLE", "Instant Noodles")
	catUnilever := createCategory(db, tenants["UNILEVER"].ID, "CAT-CARE", "Personal Care")
	catKalbe := createCategory(db, tenants["KALBE"].ID, "CAT-PHARMA", "Pharmaceuticals")
	catGgrm := createCategory(db, tenants["GGRM"].ID, "CAT-TOBACCO", "Tobacco Products")

	// --- Products ---

	// Frozen Products
	chickenAttrs, _ := json.Marshal(map[string]any{"temperature_celsius": -18, "shelf_life_days": 180})
	chicken := createProduct(db, tenants["FROZEN"].ID, catFrozen.ID, "FROZEN-CHICKEN-001", "Frozen Whole Chicken 1kg", "PCS", 2, 1, chickenAttrs) // Batch tracked, FEFO

	beefAttrs, _ := json.Marshal(map[string]any{"temperature_celsius": -20, "shelf_life_days": 360})
	beef := createProduct(db, tenants["FROZEN"].ID, catFrozen.ID, "FROZEN-BEEF-001", "Frozen Wagyu Beef 500g", "PCS", 2, 1, beefAttrs) // Batch tracked, FEFO

	// Steel Products
	beamAttrs, _ := json.Marshal(map[string]any{"weight_kg": 500, "length_mm": 6000})
	steelBeam := createProduct(db, tenants["STEEL"].ID, catSteel.ID, "STEEL-BEAM-H500", "H-Beam Steel 500x200", "PCS", 3, 2, beamAttrs) // Serial tracked, FIFO

	// Indofood Products
	noodleAttrs, _ := json.Marshal(map[string]any{"flavor": "Soto", "shelf_life_days": 365})
	indofoodNoodle := createProduct(db, tenants["INDOFOOD"].ID, catIndofood.ID, "INDO-MIE-SOTO", "Indomie Rasa Soto", "CTN", 2, 1, noodleAttrs) // Batch tracked, FEFO

	// Unilever Products
	soapAttrs, _ := json.Marshal(map[string]any{"fragrance": "Rose", "volume_ml": 400})
	unileverSoap := createProduct(db, tenants["UNILEVER"].ID, catUnilever.ID, "UNI-SOAP-ROSE", "Lux Body Wash Rose 400ml", "BTL", 2, 1, soapAttrs)

	// Kalbe Products
	medAttrs, _ := json.Marshal(map[string]any{"dosage_mg": 500, "prescription_required": false})
	kalbeMed := createProduct(db, tenants["KALBE"].ID, catKalbe.ID, "KLB-PCT-500", "Paracetamol 500mg", "BOX", 2, 1, medAttrs)

	// Gudang Garam Products
	cigarAttrs, _ := json.Marshal(map[string]any{"tar_mg": 30, "nicotine_mg": 1.8})
	ggrmCigar := createProduct(db, tenants["GGRM"].ID, catGgrm.ID, "GGRM-S-12", "Gudang Garam Surya 12", "SLP", 2, 2, cigarAttrs) // Batch, FIFO

	// Extra dozens of products for each tenant
	for code, tenant := range tenants {
		if code == "PLATFORM" {
			continue
		}

		cat := createCategory(db, tenant.ID, fmt.Sprintf("CAT-GEN-%s", code), "General Merchandise")
		attrs, _ := json.Marshal(map[string]any{"general_attr": "default"})

		for i := 1; i <= 24; i++ {
			sku := fmt.Sprintf("SKU-%s-%03d", code, i)
			name := fmt.Sprintf("%s Generic Product %03d", tenant.TenantName, i)
			createProduct(db, tenant.ID, cat.ID, sku, name, "PCS", 1, 1, attrs) // Standard tracking
		}
	}

	log_.Info("seeded products and related master data for all tenants")

	return map[string]*domain.Product{
		"CHICKEN":     chicken,
		"BEEF":        beef,
		"STEEL_BEAM":  steelBeam,
		"INDOMIE":     indofoodNoodle,
		"LUX_SOAP":    unileverSoap,
		"PARACETAMOL": kalbeMed,
		"GGRM_SURYA":  ggrmCigar,
	}
}

func createSupplier(db *gorm.DB, tenantID uuid.UUID, code, name string) *domain.Supplier {
	var s domain.Supplier
	if err := db.Where("supplier_code = ? AND tenant_id = ?", code, tenantID).First(&s).Error; err != nil {
		s = domain.Supplier{TenantID: tenantID, SupplierCode: code, SupplierName: name, IsActive: true}
		// Omit ID: master.ms_suppliers.id DEFAULT gen_random_uuid()
		_ = db.Omit("ID").Create(&s).Error
		_ = db.Where("supplier_code = ? AND tenant_id = ?", code, tenantID).First(&s).Error
	}
	return &s
}

func createCustomer(db *gorm.DB, tenantID uuid.UUID, code, name string) *domain.Customer {
	var c domain.Customer
	if err := db.Where("customer_code = ? AND tenant_id = ?", code, tenantID).First(&c).Error; err != nil {
		c = domain.Customer{ID: uuid.New(), TenantID: tenantID, CustomerCode: code, CustomerName: name, IsActive: true}
		db.Create(&c)
	}
	return &c
}

func createCategory(db *gorm.DB, tenantID uuid.UUID, code, name string) *domain.ProductCategory {
	var c domain.ProductCategory
	if err := db.Where("category_code = ? AND tenant_id = ?", code, tenantID).First(&c).Error; err != nil {
		c = domain.ProductCategory{ID: uuid.New(), TenantID: tenantID, CategoryCode: code, CategoryName: name}
		db.Create(&c)
	}
	return &c
}

func createProduct(db *gorm.DB, tenantID, catID uuid.UUID, sku, name, uom string, trackType, invStrategy int16, attrs []byte) *domain.Product {
	var p domain.Product
	if err := db.Where("sku = ? AND tenant_id = ?", sku, tenantID).First(&p).Error; err != nil {
		p = domain.Product{
			ID:                uuid.New(),
			TenantID:          tenantID,
			CategoryID:        catID,
			SKUCode:           sku,
			SKUName:           name,
			UOM:               uom,
			TrackingType:      domain.TrackingType(trackType),
			InventoryStrategy: domain.InventoryStrategy(invStrategy),
			ProductAttributes: attrs,
			IsActive:          true,
		}
		db.Create(&p)
	}
	return &p
}
