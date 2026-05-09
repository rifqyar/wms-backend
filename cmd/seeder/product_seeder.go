package main

import (
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/master/domain"
	shared "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedProducts generates realistic product categories, products, customers, and suppliers.
func SeedProducts(tenants map[string]*shared.Tenant) map[string]*domain.Product {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS master;")
	db.AutoMigrate(
		&domain.ProductCategory{},
		&domain.CategoryAttribute{},
		&domain.Product{},
		&domain.Customer{},
		&domain.Supplier{},
		&domain.Carrier{},
	)

	// --- Suppliers & Customers ---
	frozenSupp := createSupplier(db, tenants["FROZEN"].ID, "SUP-FROZEN-01", "Global Cold Catch Ltd")
	frozenCust := createCustomer(db, tenants["FROZEN"].ID, "CUST-FROZEN-01", "HyperMart Indonesia")

	steelSupp := createSupplier(db, tenants["STEEL"].ID, "SUP-STEEL-01", "Krakatau Raw Materials")
	steelCust := createCustomer(db, tenants["STEEL"].ID, "CUST-STEEL-01", "Construction Corp Asia")

	_ = frozenSupp
	_ = frozenCust
	_ = steelSupp
	_ = steelCust

	// --- Categories ---
	catFrozen := createCategory(db, tenants["FROZEN"].ID, "CAT-FROZEN-MEAT", "Frozen Meat")
	catSteel := createCategory(db, tenants["STEEL"].ID, "CAT-STEEL-BEAM", "Steel Beams")

	// --- Products ---

	// Frozen Products
	chickenAttrs, _ := json.Marshal(map[string]any{"temperature_celsius": -18, "shelf_life_days": 180})
	chicken := createProduct(db, tenants["FROZEN"].ID, catFrozen.ID, "FROZEN-CHICKEN-001", "Frozen Whole Chicken 1kg", "PCS", 2, 1, chickenAttrs) // Batch tracked, FEFO

	beefAttrs, _ := json.Marshal(map[string]any{"temperature_celsius": -20, "shelf_life_days": 360})
	beef := createProduct(db, tenants["FROZEN"].ID, catFrozen.ID, "FROZEN-BEEF-001", "Frozen Wagyu Beef 500g", "PCS", 2, 1, beefAttrs) // Batch tracked, FEFO

	// Steel Products
	beamAttrs, _ := json.Marshal(map[string]any{"weight_kg": 500, "length_mm": 6000})
	steelBeam := createProduct(db, tenants["STEEL"].ID, catSteel.ID, "STEEL-BEAM-H500", "H-Beam Steel 500x200", "PCS", 3, 2, beamAttrs) // Serial tracked, FIFO

	log_.Info("seeded 3 products and related master data")

	return map[string]*domain.Product{
		"CHICKEN":    chicken,
		"BEEF":       beef,
		"STEEL_BEAM": steelBeam,
	}
}

func createSupplier(db interface{ Save(value interface{}) *gorm.DB }, tenantID uuid.UUID, code, name string) *domain.Supplier {
	dbTx := dbManager.Core()
	s := &domain.Supplier{
		ID:           uuid.New(),
		TenantID:     tenantID,
		SupplierCode: code,
		SupplierName: name,
		IsActive:     true,
	}
	dbTx.Save(s)
	return s
}

func createCustomer(db interface{ Save(value interface{}) *gorm.DB }, tenantID uuid.UUID, code, name string) *domain.Customer {
	dbTx := dbManager.Core()
	c := &domain.Customer{
		ID:           uuid.New(),
		TenantID:     tenantID,
		CustomerCode: code,
		CustomerName: name,
		IsActive:     true,
	}
	dbTx.Save(c)
	return c
}

func createCategory(db interface{ Save(value interface{}) *gorm.DB }, tenantID uuid.UUID, code, name string) *domain.ProductCategory {
	dbTx := dbManager.Core()
	c := &domain.ProductCategory{
		ID:           uuid.New(),
		TenantID:     tenantID,
		CategoryCode: code,
		CategoryName: name,
	}
	dbTx.Save(c)
	return c
}

func createProduct(db interface{ Save(value interface{}) *gorm.DB }, tenantID, catID uuid.UUID, sku, name, uom string, trackType, invStrategy int16, attrs []byte) *domain.Product {
	dbTx := dbManager.Core()
	p := &domain.Product{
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
	dbTx.Save(p)
	return p
}
