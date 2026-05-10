package main

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/shared/domain"
)

func SeedWarehouses(tenants map[string]*domain.Tenant) map[string]*domain.Warehouse {
	db := dbManager.Core()

	db.AutoMigrate(&domain.Warehouse{}, &domain.BinLocation{})

	result := make(map[string]*domain.Warehouse)

	// Warehouses
	coldWH := createWarehouse(db, tenants["FROZEN"].ID, "WH-COLD-01", "Jakarta Cold Storage", "Asia/Jakarta", 1)
	steelWH := createWarehouse(db, tenants["STEEL"].ID, "WH-STEEL-01", "Cikarang Steel Yard", "Asia/Jakarta", 1)
	indofoodWH := createWarehouse(db, tenants["INDOFOOD"].ID, "WH-INDO-01", "Cibitung Food Hub", "Asia/Jakarta", 1)
	unileverWH := createWarehouse(db, tenants["UNILEVER"].ID, "WH-UNI-01", "Surabaya Distribution Center", "Asia/Jakarta", 1)
	kalbeWH := createWarehouse(db, tenants["KALBE"].ID, "WH-KLB-01", "Cikarang Pharma Hub", "Asia/Jakarta", 1)
	ggrmWH := createWarehouse(db, tenants["GGRM"].ID, "WH-GGRM-01", "Kediri Central Warehouse", "Asia/Jakarta", 1)

	result["FROZEN"] = coldWH
	result["STEEL"] = steelWH
	result["INDOFOOD"] = indofoodWH
	result["UNILEVER"] = unileverWH
	result["KALBE"] = kalbeWH
	result["GGRM"] = ggrmWH

	// Bins for Cold WH
	createBin(db, coldWH.TenantID, coldWH.ID, "RCV-01", "Receiving", 1)
	createBin(db, coldWH.TenantID, coldWH.ID, "A1-R1-L1-P1", "Storage", 2)
	createBin(db, coldWH.TenantID, coldWH.ID, "A1-R1-L1-P2", "Storage", 2)
	createBin(db, coldWH.TenantID, coldWH.ID, "STG-01", "Staging", 3)

	// Bins for Steel WH
	createBin(db, steelWH.TenantID, steelWH.ID, "YARD-RCV", "Receiving", 1)
	createBin(db, steelWH.TenantID, steelWH.ID, "YARD-A1", "Storage", 2)

	// Bins for Indofood WH
	createBin(db, indofoodWH.TenantID, indofoodWH.ID, "RCV-INDO-01", "Receiving", 1)
	createBin(db, indofoodWH.TenantID, indofoodWH.ID, "IND-A1-R1", "Storage", 2)
	createBin(db, indofoodWH.TenantID, indofoodWH.ID, "IND-A1-R2", "Storage", 2)
	createBin(db, indofoodWH.TenantID, indofoodWH.ID, "STG-INDO-01", "Staging", 3)

	// Bins for Unilever WH
	createBin(db, unileverWH.TenantID, unileverWH.ID, "RCV-UNI-01", "Receiving", 1)
	createBin(db, unileverWH.TenantID, unileverWH.ID, "UNI-B1-R1", "Storage", 2)
	createBin(db, unileverWH.TenantID, unileverWH.ID, "STG-UNI-01", "Staging", 3)

	// Bins for Kalbe WH (Requires cold storage types perhaps, but we use standard here)
	createBin(db, kalbeWH.TenantID, kalbeWH.ID, "RCV-KLB-01", "Receiving", 1)
	createBin(db, kalbeWH.TenantID, kalbeWH.ID, "KLB-C1-R1", "Storage", 2)
	createBin(db, kalbeWH.TenantID, kalbeWH.ID, "STG-KLB-01", "Staging", 3)

	// Bins for Gudang Garam WH
	createBin(db, ggrmWH.TenantID, ggrmWH.ID, "RCV-GGRM-01", "Receiving", 1)
	createBin(db, ggrmWH.TenantID, ggrmWH.ID, "GGRM-D1-R1", "Storage", 2)
	createBin(db, ggrmWH.TenantID, ggrmWH.ID, "STG-GGRM-01", "Staging", 3)

	// Extra Warehouses and Bins (Auto-generated 5 warehouses per tenant, 10 bins per warehouse)
	for code, tenant := range tenants {
		if code == "PLATFORM" {
			continue
		}

		for i := 1; i <= 5; i++ {
			whCode := fmt.Sprintf("WH-%s-EXT-%02d", code, i)
			whName := fmt.Sprintf("%s Distribution Center %02d", tenant.TenantName, i)
			extraWH := createWarehouse(db, tenant.ID, whCode, whName, "Asia/Jakarta", 1)

			// 1 Receiving, 1 Staging, 10 Storage
			createBin(db, extraWH.TenantID, extraWH.ID, fmt.Sprintf("RCV-%s-%02d", code, i), "Receiving", 1)
			createBin(db, extraWH.TenantID, extraWH.ID, fmt.Sprintf("STG-%s-%02d", code, i), "Staging", 3)
			
			for b := 1; b <= 10; b++ {
				createBin(db, extraWH.TenantID, extraWH.ID, fmt.Sprintf("STR-%s-%02d-B%02d", code, i, b), "Storage", 2)
			}
		}
	}

	log_.Info("seeded warehouses and bins safely")
	return result
}

func createWarehouse(db *gorm.DB, tenantID uuid.UUID, code, name, tz string, whType int16) *domain.Warehouse {
	var wh domain.Warehouse
	if err := db.Where("warehouse_code = ? AND tenant_id = ?", code, tenantID).First(&wh).Error; err != nil {
		wh = domain.Warehouse{
			ID:            uuid.New(),
			TenantID:      tenantID,
			WarehouseCode: code,
			WarehouseName: name,
			Timezone:      tz,
			WarehouseType: whType,
			IsActive:      true,
		}
		db.Create(&wh)
	}
	return &wh
}

func createBin(db *gorm.DB, tenantID, whID uuid.UUID, code, name string, binType int16) *domain.BinLocation {
	var bin domain.BinLocation
	if err := db.Where("bin_code = ? AND warehouse_id = ?", code, whID).First(&bin).Error; err != nil {
		bin = domain.BinLocation{
			ID:          uuid.New(),
			TenantID:    tenantID,
			WarehouseID: whID,
			BinCode:     code,
			BinType:     binType,
			IsPickable:  binType == 2,
			IsActive:    true,
		}
		db.Create(&bin)
	}
	return &bin
}
