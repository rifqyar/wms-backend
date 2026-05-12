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
	indofoodTenant := tenants["INDOFOOD"].ID
	unileverTenant := tenants["UNILEVER"].ID
	kalbeTenant := tenants["KALBE"].ID
	ggrmTenant := tenants["GGRM"].ID

	var frozenCustomer master_domain.Customer
	db.Where("tenant_id = ?", frozenTenant).First(&frozenCustomer)
	var frozenSupplier master_domain.Supplier
	db.Where("tenant_id = ?", frozenTenant).First(&frozenSupplier)

	var steelCustomer master_domain.Customer
	db.Where("tenant_id = ?", steelTenant).First(&steelCustomer)
	var steelSupplier master_domain.Supplier
	db.Where("tenant_id = ?", steelTenant).First(&steelSupplier)

	var indofoodCustomer master_domain.Customer
	db.Where("tenant_id = ?", indofoodTenant).First(&indofoodCustomer)
	var indofoodSupplier master_domain.Supplier
	db.Where("tenant_id = ?", indofoodTenant).First(&indofoodSupplier)

	var unileverCustomer master_domain.Customer
	db.Where("tenant_id = ?", unileverTenant).First(&unileverCustomer)
	var unileverSupplier master_domain.Supplier
	db.Where("tenant_id = ?", unileverTenant).First(&unileverSupplier)

	var kalbeCustomer master_domain.Customer
	db.Where("tenant_id = ?", kalbeTenant).First(&kalbeCustomer)
	var kalbeSupplier master_domain.Supplier
	db.Where("tenant_id = ?", kalbeTenant).First(&kalbeSupplier)

	var ggrmCustomer master_domain.Customer
	db.Where("tenant_id = ?", ggrmTenant).First(&ggrmCustomer)
	var ggrmSupplier master_domain.Supplier
	db.Where("tenant_id = ?", ggrmTenant).First(&ggrmSupplier)

	// --- 1. Frozen Food ---
	createPO(db, frozenTenant, "PO-FROZEN-0001", frozenSupplier.ID, products["CHICKEN"].ID, 2000)
	createSO(db, frozenTenant, "SO-FROZEN-0001", frozenCustomer.ID, products["BEEF"].ID, 50)
	createSO(db, frozenTenant, "SO-FROZEN-0002", frozenCustomer.ID, products["CHICKEN"].ID, 100)

	// --- 2. Steel Yard ---
	createPO(db, steelTenant, "PO-STEEL-0001", steelSupplier.ID, products["STEEL_BEAM"].ID, 100)
	createSO(db, steelTenant, "SO-STEEL-0001", steelCustomer.ID, products["STEEL_BEAM"].ID, 10)

	// --- 3. Indofood ---
	createPO(db, indofoodTenant, "PO-INDO-0001", indofoodSupplier.ID, products["INDOMIE"].ID, 10000)
	createSO(db, indofoodTenant, "SO-INDO-0001", indofoodCustomer.ID, products["INDOMIE"].ID, 500)
	createSO(db, indofoodTenant, "SO-INDO-0002", indofoodCustomer.ID, products["INDOMIE"].ID, 1000)

	// --- 4. Unilever ---
	createPO(db, unileverTenant, "PO-UNI-0001", unileverSupplier.ID, products["LUX_SOAP"].ID, 5000)
	createSO(db, unileverTenant, "SO-UNI-0001", unileverCustomer.ID, products["LUX_SOAP"].ID, 200)

	// --- 5. Kalbe ---
	createPO(db, kalbeTenant, "PO-KLB-0001", kalbeSupplier.ID, products["PARACETAMOL"].ID, 20000)
	createSO(db, kalbeTenant, "SO-KLB-0001", kalbeCustomer.ID, products["PARACETAMOL"].ID, 1500)

	// --- 6. Gudang Garam ---
	createPO(db, ggrmTenant, "PO-GGRM-0001", ggrmSupplier.ID, products["GGRM_SURYA"].ID, 8000)
	createSO(db, ggrmTenant, "SO-GGRM-0001", ggrmCustomer.ID, products["GGRM_SURYA"].ID, 600)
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
