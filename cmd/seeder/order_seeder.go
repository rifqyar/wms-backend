package main

import (
	"time"

	"github.com/google/uuid"

	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	oms_domain "github.com/rifqyar/wms-backend/internal/oms/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

// SeedOrders generates OMS orders and WMS documents.
func SeedOrders(
	tenants map[string]*shared_domain.Tenant,
	warehouses map[string]*shared_domain.Warehouse,
	products map[string]*master_domain.Product,
) {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS oms;")
	db.Exec("CREATE SCHEMA IF NOT EXISTS wms;")
	db.AutoMigrate(
		&oms_domain.SalesOrder{},
		&oms_domain.SalesOrderDetail{},
		&oms_domain.PurchaseOrder{},
		&oms_domain.PurchaseOrderDetail{},
	)

	frozenTenant := tenants["FROZEN"].ID
	steelTenant := tenants["STEEL"].ID

	// Customer/Supplier mapping (lookup from master)
	var frozenCustomer master_domain.Customer
	db.Where("tenant_id = ?", frozenTenant).First(&frozenCustomer)

	var frozenSupplier master_domain.Supplier
	db.Where("tenant_id = ?", frozenTenant).First(&frozenSupplier)

	var steelCustomer master_domain.Customer
	db.Where("tenant_id = ?", steelTenant).First(&steelCustomer)

	expectedArrivalDate := time.Now().AddDate(0, 0, 2).UTC()
	expectedArrivalDatePtr := &expectedArrivalDate

	// --- 1. Frozen Food Purchase Order ---
	po1ID := uuid.New()
	po1 := &oms_domain.PurchaseOrder{
		ID:            po1ID,
		TenantID:      frozenTenant,
		PONo:          "PO-FROZEN-0001",
		SupplierID:    frozenSupplier.ID,
		POStatus:            1, // Confirmed
		OrderDate:           time.Now().AddDate(0, 0, -5).UTC(),
		ExpectedArrivalDate: expectedArrivalDatePtr,
	}
	db.Save(po1)

	db.Save(&oms_domain.PurchaseOrderDetail{
		ID:              uuid.New(),
		TenantID:        frozenTenant,
		PurchaseOrderID: po1ID,
		LineNo:          1,
		ProductID:       products["CHICKEN"].ID,
		OrderedQty:      2000,
	})

	// --- 2. Frozen Food Sales Order ---
	so1ID := uuid.New()
	so1 := &oms_domain.SalesOrder{
		ID:            so1ID,
		TenantID:      frozenTenant,
		OrderNo:       "SO-FROZEN-0001",
		CustomerID:    frozenCustomer.ID,
		OrderStatus:   1, // Confirmed
		OrderDate:     time.Now().AddDate(0, 0, -1).UTC(),
	}
	db.Save(so1)

	db.Save(&oms_domain.SalesOrderDetail{
		ID:           uuid.New(),
		TenantID:     frozenTenant,
		SalesOrderID: so1ID,
		LineNo:       1,
		ProductID:    products["BEEF"].ID,
		OrderedQty:   50,
		AllocatedQty: 0,
		UnitPrice:    15.0,
	})

	// --- 3. Steel Yard Sales Order ---
	so2ID := uuid.New()
	so2 := &oms_domain.SalesOrder{
		ID:            so2ID,
		TenantID:      steelTenant,
		OrderNo:       "SO-STEEL-0001",
		CustomerID:    steelCustomer.ID,
		OrderStatus:   0, // Draft
		OrderDate:     time.Now().UTC(),
	}
	db.Save(so2)

	db.Save(&oms_domain.SalesOrderDetail{
		ID:           uuid.New(),
		TenantID:     steelTenant,
		SalesOrderID: so2ID,
		LineNo:       1,
		ProductID:    products["STEEL_BEAM"].ID,
		OrderedQty:   2,
		UnitPrice:    1200.0,
	})

	log_.Info("seeded OMS purchase and sales orders")
}
