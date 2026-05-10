package main

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	oms_domain "github.com/rifqyar/wms-backend/internal/oms/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

func SeedOrders(tenants map[string]*shared_domain.Tenant, warehouses map[string]*shared_domain.Warehouse, products map[string]*master_domain.Product) {
	db := dbManager.Core()

	db.Exec("CREATE SCHEMA IF NOT EXISTS oms;")
	db.Exec("CREATE SCHEMA IF NOT EXISTS wms;")
	db.AutoMigrate(&oms_domain.SalesOrder{}, &oms_domain.SalesOrderDetail{}, &oms_domain.PurchaseOrder{}, &oms_domain.PurchaseOrderDetail{})

	frozenTenant := tenants["FROZEN"].ID
	steelTenant := tenants["STEEL"].ID

	var frozenCustomer master_domain.Customer
	db.Where("tenant_id = ?", frozenTenant).First(&frozenCustomer)
	var frozenSupplier master_domain.Supplier
	db.Where("tenant_id = ?", frozenTenant).First(&frozenSupplier)
	var steelCustomer master_domain.Customer
	db.Where("tenant_id = ?", steelTenant).First(&steelCustomer)

	// --- 1. Frozen Food Purchase Order ---
	createPO(db, frozenTenant, "PO-FROZEN-0001", frozenSupplier.ID, products["CHICKEN"].ID, 2000)

	// --- 2. Frozen Food Sales Order ---
	createSO(db, frozenTenant, "SO-FROZEN-0001", frozenCustomer.ID, products["BEEF"].ID, 50)

	// --- 3. Steel Yard Sales Order ---
	createSO(db, steelTenant, "SO-STEEL-0001", steelCustomer.ID, products["STEEL_BEAM"].ID, 10)
}

func createPO(db *gorm.DB, tenantID uuid.UUID, orderNo string, supplierID, productID uuid.UUID, qty float64) {
	var po oms_domain.PurchaseOrder
	if err := db.Where("tenant_id = ? AND order_no = ?", tenantID, orderNo).First(&po).Error; err != nil {
		expectedArrivalDate := time.Now().AddDate(0, 0, 2).UTC()
		po = oms_domain.PurchaseOrder{
			ID:                  uuid.New(),
			TenantID:            tenantID,
			PONo:                orderNo,
			SupplierID:          supplierID,
			POStatus:            1, // Confirmed
			OrderDate:           time.Now().AddDate(0, 0, -5).UTC(),
			ExpectedArrivalDate: &expectedArrivalDate,
		}
		db.Create(&po)

		detail := oms_domain.PurchaseOrderDetail{
			ID:              uuid.New(),
			TenantID:        tenantID,
			PurchaseOrderID: po.ID,
			LineNo:          1,
			ProductID:       productID,
			OrderedQty:      qty,
		}
		db.Create(&detail)
	}
}

func createSO(db *gorm.DB, tenantID uuid.UUID, orderNo string, customerID, productID uuid.UUID, qty float64) {
	var so oms_domain.SalesOrder
	if err := db.Where("tenant_id = ? AND order_no = ?", tenantID, orderNo).First(&so).Error; err != nil {
		so = oms_domain.SalesOrder{
			ID:          uuid.New(),
			TenantID:    tenantID,
			OrderNo:     orderNo,
			CustomerID:  customerID,
			OrderStatus: 1, // Confirmed
			OrderDate:   time.Now().AddDate(0, 0, -1).UTC(),
		}
		db.Create(&so)

		detail := oms_domain.SalesOrderDetail{
			ID:           uuid.New(),
			TenantID:     tenantID,
			SalesOrderID: so.ID,
			LineNo:       1,
			ProductID:    productID,
			OrderedQty:   qty,
			AllocatedQty: 0,
			UnitPrice:    15.0,
		}
		db.Create(&detail)
	}
}
