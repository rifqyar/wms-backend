package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	form_domain "github.com/rifqyar/wms-backend/internal/forms/domain"
	iam_domain "github.com/rifqyar/wms-backend/internal/iam/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	inventory_domain "github.com/rifqyar/wms-backend/internal/inventory/domain"
	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	oms_domain "github.com/rifqyar/wms-backend/internal/oms/domain"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	wms_domain "github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/pkg/rbac"
)

const defaultSeedPassword = "Password123!"

type seededData struct {
	Tenants    map[string]*shared_domain.Tenant
	Warehouses map[string]map[string]*shared_domain.Warehouse
	Roles      map[string]map[string]*iam_domain.Role
	Users      map[string]*iam_domain.User
}

func SeedMasterData() (*seededData, error) {
	data := &seededData{
		Tenants:    map[string]*shared_domain.Tenant{},
		Warehouses: map[string]map[string]*shared_domain.Warehouse{},
		Roles:      map[string]map[string]*iam_domain.Role{},
		Users:      map[string]*iam_domain.User{},
	}

	if err := ensureSeedTables(); err != nil {
		return nil, fmt.Errorf("ensure seed tables: %w", err)
	}
	if err := seedReferenceData(); err != nil {
		return nil, fmt.Errorf("seed reference data: %w", err)
	}
	if err := seedTenantsMaster(data); err != nil {
		return nil, fmt.Errorf("seed tenants: %w", err)
	}
	if err := seedWarehouseMaster(data); err != nil {
		return nil, fmt.Errorf("seed warehouses: %w", err)
	}
	if err := seedDockMaster(data); err != nil {
		return nil, fmt.Errorf("seed docks: %w", err)
	}
	if err := seedProductMaster(data); err != nil {
		return nil, fmt.Errorf("seed product master: %w", err)
	}
	if err := seedIntercompanyMaster(data); err != nil {
		return nil, fmt.Errorf("seed intercompany master: %w", err)
	}
	if err := seedIAMMaster(data); err != nil {
		return nil, fmt.Errorf("seed iam master: %w", err)
	}
	if err := seedFormMaster(data); err != nil {
		return nil, fmt.Errorf("seed forms: %w", err)
	}
	if err := seedWorkflowMaster(data); err != nil {
		return nil, fmt.Errorf("seed workflow master: %w", err)
	}
	if err := seedOMSDemoData(data); err != nil {
		return nil, fmt.Errorf("seed oms demo data: %w", err)
	}

	return data, nil
}

func ensureSeedTables() error {
	core := dbManager.Core()
	iam := dbManager.IAM()

	for _, stmt := range []string{
		"CREATE SCHEMA IF NOT EXISTS shared",
		"CREATE SCHEMA IF NOT EXISTS master",
		"CREATE SCHEMA IF NOT EXISTS forms",
		"CREATE SCHEMA IF NOT EXISTS wms",
	} {
		if err := core.Exec(stmt).Error; err != nil {
			return err
		}
	}
	for _, stmt := range []string{
		"CREATE SCHEMA IF NOT EXISTS identity",
		"CREATE SCHEMA IF NOT EXISTS authentication",
		"CREATE SCHEMA IF NOT EXISTS auth",
		"CREATE SCHEMA IF NOT EXISTS organization",
	} {
		if err := iam.Exec(stmt).Error; err != nil {
			return err
		}
	}

	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS shared.shared_tenants (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_code VARCHAR(30) NOT NULL,
			tenant_name VARCHAR(100) NOT NULL,
			tenant_type SMALLINT NOT NULL DEFAULT 1,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_tenants_tenant_code ON shared.shared_tenants(tenant_code)`,
		`CREATE TABLE IF NOT EXISTS shared.shared_warehouses (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			warehouse_code VARCHAR(30) NOT NULL,
			warehouse_name VARCHAR(100) NOT NULL,
			timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
			warehouse_type SMALLINT NOT NULL DEFAULT 1,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_warehouses_tenant_code ON shared.shared_warehouses(tenant_id, warehouse_code)`,
		`CREATE TABLE IF NOT EXISTS shared.shared_bin_locations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			warehouse_id UUID NOT NULL,
			bin_code VARCHAR(50) NOT NULL,
			aisle VARCHAR(20),
			rack VARCHAR(20),
			level_no VARCHAR(20),
			position_no VARCHAR(20),
			bin_type SMALLINT NOT NULL,
			capacity_volume NUMERIC(18,4),
			capacity_weight NUMERIC(18,4),
			is_pickable BOOLEAN DEFAULT TRUE,
			is_active BOOLEAN DEFAULT TRUE,
			pick_sequence INT,
			putaway_priority INT,
			replenishment_priority INT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_bin_locations_tenant_wh_code ON shared.shared_bin_locations(tenant_id, warehouse_id, bin_code)`,
		`CREATE TABLE IF NOT EXISTS shared.shared_uoms (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			uom_code VARCHAR(20) NOT NULL,
			uom_name VARCHAR(50) NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_uoms_code ON shared.shared_uoms(uom_code)`,
		`CREATE TABLE IF NOT EXISTS master.ms_product_categories (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			category_code VARCHAR(50) NOT NULL,
			category_name VARCHAR(100) NOT NULL,
			industry_module_code VARCHAR(50),
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_product_categories_tenant_code ON master.ms_product_categories(tenant_id, category_code)`,
		`CREATE TABLE IF NOT EXISTS master.ms_category_attributes (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			category_id UUID NOT NULL,
			attribute_name VARCHAR(100) NOT NULL,
			field_type SMALLINT NOT NULL,
			is_required BOOLEAN DEFAULT FALSE,
			validation_rules JSONB,
			sort_order INT DEFAULT 0
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_category_attributes_tenant_category_name ON master.ms_category_attributes(tenant_id, category_id, attribute_name)`,
		`CREATE TABLE IF NOT EXISTS master.ms_products (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			category_id UUID NOT NULL,
			sku_code VARCHAR(50) NOT NULL,
			sku_name VARCHAR(200) NOT NULL,
			uom VARCHAR(20) NOT NULL,
			tracking_type SMALLINT NOT NULL DEFAULT 0,
			inventory_strategy SMALLINT NOT NULL DEFAULT 1,
			product_attributes JSONB,
			searchable_data TSVECTOR,
			is_active BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_products_tenant_sku ON master.ms_products(tenant_id, sku_code)`,
		`CREATE TABLE IF NOT EXISTS forms.form_forms (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			form_code VARCHAR(50) NOT NULL,
			form_name VARCHAR(100) NOT NULL,
			module_code VARCHAR(50),
			current_version INT NOT NULL DEFAULT 1,
			is_active BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_form_forms_tenant_code ON forms.form_forms(tenant_id, form_code)`,
		`CREATE TABLE IF NOT EXISTS forms.form_form_versions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			form_id UUID NOT NULL,
			version_no INT NOT NULL,
			schema_json JSONB NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_form_versions_tenant_form_version ON forms.form_form_versions(tenant_id, form_id, version_no)`,
		`CREATE TABLE IF NOT EXISTS forms.form_form_fields (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			form_version_id UUID NOT NULL,
			field_name VARCHAR(50) NOT NULL,
			field_label VARCHAR(100) NOT NULL,
			field_type SMALLINT NOT NULL,
			validation_rules JSONB,
			field_options JSONB,
			sort_order INT DEFAULT 0
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_form_fields_tenant_version_name ON forms.form_form_fields(tenant_id, form_version_id, field_name)`,
		`CREATE TABLE IF NOT EXISTS wms.wms_docks (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID NOT NULL,
			warehouse_id UUID NOT NULL,
			dock_code VARCHAR(50) NOT NULL,
			dock_type SMALLINT,
			is_active BOOLEAN NOT NULL DEFAULT TRUE
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_wms_docks_tenant_wh_code ON wms.wms_docks(tenant_id, warehouse_id, dock_code)`,
		`CREATE TABLE IF NOT EXISTS modules_registry (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			module_code VARCHAR(50) NOT NULL,
			module_name VARCHAR(100) NOT NULL,
			module_type SMALLINT NOT NULL,
			module_config JSONB,
			is_active BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`ALTER TABLE master.ms_suppliers ADD COLUMN IF NOT EXISTS internal_tenant_id UUID`,
		`ALTER TABLE master.ms_customers ADD COLUMN IF NOT EXISTS internal_tenant_id UUID`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_modules_registry_module_code ON modules_registry(module_code)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_field_types_id ON ms_field_types(id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_status_id ON ms_status(id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_status_transaction_id ON ms_status_transaction(id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_order_type_id ON ms_order_type(id)`,
	} {
		if err := core.Exec(stmt).Error; err != nil {
			return err
		}
	}

	for _, stmt := range []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_organization_tenants_tenant_code ON organization.tenants(tenant_code)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_auth_permissions_permission_code ON auth.permissions(permission_code)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_auth_roles_tenant_code ON auth.roles(tenant_id, role_code)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_identity_users_tenant_username ON identity.users(tenant_id, username)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_identity_users_tenant_email ON identity.users(tenant_id, email)`,
		`ALTER TABLE organization.warehouse_access ADD COLUMN IF NOT EXISTS tenant_id UUID`,
		`DROP INDEX IF EXISTS organization.ux_warehouse_access_user_tenant`,
		`CREATE UNIQUE INDEX ux_warehouse_access_user_tenant ON organization.warehouse_access(user_id, tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_warehouse_access_tenant ON organization.warehouse_access(tenant_id)`,
	} {
		if err := iam.Exec(stmt).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedReferenceData() error {
	db := dbManager.Core()

	type ref struct {
		table string
		id    int
		col   string
		value string
	}
	rows := []ref{
		{"ms_field_types", 1, "field_type_name", "boolean"},
		{"ms_field_types", 2, "field_type_name", "number"},
		{"ms_field_types", 3, "field_type_name", "text"},
		{"ms_field_types", 4, "field_type_name", "date"},
		{"ms_status", 1, "name", "active"},
		{"ms_status", 2, "name", "inactive"},
		{"ms_status_transaction", 0, "name", "draft"},
		{"ms_status_transaction", 1, "name", "open"},
		{"ms_status_transaction", 2, "name", "completed"},
		{"ms_status_transaction", 9, "name", "cancelled"},
		{"ms_order_type", 1, "name", "inbound"},
		{"ms_order_type", 2, "name", "outbound"},
	}
	for _, row := range rows {
		if err := db.Exec(
			fmt.Sprintf("INSERT INTO %s (id, %s) VALUES (?, ?) ON CONFLICT (id) DO UPDATE SET %s = EXCLUDED.%s", row.table, row.col, row.col, row.col),
			row.id,
			row.value,
		).Error; err != nil {
			return err
		}
	}

	uoms := []shared_domain.UOM{
		{UOMCode: "PCS", UOMName: "Pcs", IsActive: true},
		{UOMCode: "CTN", UOMName: "Karton", IsActive: true},
		{UOMCode: "BOX", UOMName: "Dus", IsActive: true},
		{UOMCode: "PAL", UOMName: "Pallet", IsActive: true},
		{UOMCode: "KG", UOMName: "Kilogram", IsActive: true},
	}
	for _, uom := range uoms {
		if err := db.Omit("ID").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "uom_code"}},
			DoUpdates: clause.AssignmentColumns([]string{"uom_name", "is_active"}),
		}).Create(&uom).Error; err != nil {
			return err
		}
	}

	modules := []struct {
		code string
		name string
		typ  int
	}{
		{"IAM", "Akses Pengguna", 1},
		{"MASTER", "Data Master", 1},
		{"WMS", "Manajemen Gudang", 1},
		{"OMS", "Manajemen Pesanan", 1},
		{"OUTBOUND", "Operasi Outbound", 1},
		{"INVENTORY", "Persediaan", 1},
		{"FORMS", "Form Dinamis", 1},
		{"BILLING", "Commercial Billing", 1},
	}
	for _, module := range modules {
		if err := db.Exec(`
INSERT INTO modules_registry (module_code, module_name, module_type, is_active)
VALUES (?, ?, ?, true)
ON CONFLICT (module_code) DO UPDATE
SET module_name = EXCLUDED.module_name,
    module_type = EXCLUDED.module_type,
    is_active = EXCLUDED.is_active`,
			module.code, module.name, module.typ,
		).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedTenantsMaster(data *seededData) error {
	core := dbManager.Core()
	iam := dbManager.IAM()

	tenants := []shared_domain.Tenant{
		{TenantCode: "PLATFORM", TenantName: "WMS Nusantara Platform", TenantType: 0, IsActive: true},
		{TenantCode: "FROZEN", TenantName: "PT Segar Beku Nusantara", TenantType: 1, IsActive: true},
		{TenantCode: "STEEL", TenantName: "PT Baja Perkasa Indonesia", TenantType: 1, IsActive: true},
		{TenantCode: "INDOFOOD", TenantName: "PT Indofood Sukses Makmur Tbk", TenantType: 1, IsActive: true},
		{TenantCode: "UNILEVER", TenantName: "PT Unilever Indonesia Tbk", TenantType: 1, IsActive: true},
		{TenantCode: "KALBE", TenantName: "PT Kalbe Farma Tbk", TenantType: 1, IsActive: true},
		{TenantCode: "GGRM", TenantName: "PT Gudang Garam Tbk", TenantType: 1, IsActive: true},
	}

	for _, tenant := range tenants {
		if err := core.Omit("ID").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_code"}},
			DoUpdates: clause.AssignmentColumns([]string{"tenant_name", "tenant_type", "is_active"}),
		}).Create(&tenant).Error; err != nil {
			return err
		}
		if err := core.Where("tenant_code = ?", tenant.TenantCode).First(&tenant).Error; err != nil {
			return err
		}

		orgTenant := iam_domain.OrganizationTenant{
			ID:               tenant.ID,
			TenantCode:       tenant.TenantCode,
			TenantName:       tenant.TenantName,
			TenantStatus:     1,
			SubscriptionPlan: "enterprise",
		}
		if tenant.TenantCode == "PLATFORM" {
			orgTenant.SubscriptionPlan = "platform"
		}
		if err := iam.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_code"}},
			DoUpdates: clause.AssignmentColumns([]string{"tenant_name", "tenant_status", "subscription_plan"}),
		}).Create(&orgTenant).Error; err != nil {
			return err
		}
		if err := iam.Where("tenant_code = ?", tenant.TenantCode).First(&orgTenant).Error; err != nil {
			return err
		}
		tenant.ID = orgTenant.ID

		t := tenant
		data.Tenants[tenant.TenantCode] = &t
	}

	return nil
}

func seedWarehouseMaster(data *seededData) error {
	db := dbManager.Core()

	type warehouseSeed struct {
		tenant string
		code   string
		name   string
		bins   []string
	}
	warehouses := []warehouseSeed{
		{"FROZEN", "WH-FROZEN-JKT", "Gudang Beku Cakung", []string{"RCV-01", "QC-01", "A1-R1-L1", "A1-R1-L2", "RSV-A1-01", "PCK-A1-01", "STG-01", "SHP-01"}},
		{"FROZEN", "WH-FROZEN-SBY", "Gudang Beku Rungkut", []string{"RCV-01", "A1-R1-L1", "STG-01", "SHP-01"}},
		{"STEEL", "WH-STEEL-CKR", "Lapangan Baja Cikarang", []string{"YARD-RCV", "YARD-A1", "YARD-B1", "YARD-SHP"}},
		{"INDOFOOD", "WH-INDO-CBT", "Gudang Distribusi Cibitung", []string{"RCV-01", "QC-01", "IND-A1-R1", "IND-A1-R2", "STG-01", "SHP-01"}},
		{"UNILEVER", "WH-UNI-SBY", "Pusat Distribusi Surabaya", []string{"RCV-01", "UNI-B1-R1", "UNI-B1-R2", "STG-01", "SHP-01"}},
		{"KALBE", "WH-KLB-CKR", "Gudang Farmasi Cikarang", []string{"RCV-01", "QC-01", "KLB-C1-R1", "KLB-C1-R2", "STG-01", "SHP-01"}},
		{"GGRM", "WH-GGRM-KDR", "Gudang Sentral Kediri", []string{"RCV-01", "GGRM-D1-R1", "GGRM-D1-R2", "STG-01", "SHP-01"}},
	}

	for _, seed := range warehouses {
		tenant := data.Tenants[seed.tenant]
		wh := shared_domain.Warehouse{
			TenantID:      tenant.ID,
			WarehouseCode: seed.code,
			WarehouseName: seed.name,
			Timezone:      "Asia/Jakarta",
			WarehouseType: 1,
			IsActive:      true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND warehouse_code = ?", tenant.ID, seed.code).
			Assign(shared_domain.Warehouse{WarehouseName: seed.name, Timezone: "Asia/Jakarta", WarehouseType: 1, IsActive: true}).
			FirstOrCreate(&wh).Error; err != nil {
			return err
		}

		if data.Warehouses[seed.tenant] == nil {
			data.Warehouses[seed.tenant] = map[string]*shared_domain.Warehouse{}
		}
		w := wh
		data.Warehouses[seed.tenant][seed.code] = &w

		for idx, binCode := range seed.bins {
			binType := int16(2)
			if binCode[:3] == "RCV" {
				binType = 1
			}
			if binCode[:2] == "QC" {
				binType = 4
			}
			if binCode[:3] == "STG" {
				binType = 3
			}
			if binCode[:3] == "RSV" {
				binType = 6
			}
			if binCode[:3] == "SHP" || binCode == "YARD-SHP" {
				binType = 5
			}
			pickSequence := idx + 1
			bin := shared_domain.BinLocation{
				TenantID:     tenant.ID,
				WarehouseID:  wh.ID,
				BinCode:      binCode,
				BinType:      binType,
				IsPickable:   binType == 2,
				IsActive:     true,
				PickSequence: &pickSequence,
			}
			if err := db.Omit("ID").Where("tenant_id = ? AND warehouse_id = ? AND bin_code = ?", tenant.ID, wh.ID, binCode).
				Assign(shared_domain.BinLocation{BinType: binType, IsPickable: binType == 2, IsActive: true, PickSequence: &pickSequence}).
				FirstOrCreate(&bin).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func seedDockMaster(data *seededData) error {
	db := dbManager.Core()

	type dockSeed struct {
		code     string
		dockType wms_domain.DockType
	}
	docks := []dockSeed{
		{"RCV-DOCK-01", wms_domain.DockTypeInbound},
		{"RCV-DOCK-02", wms_domain.DockTypeInbound},
		{"SHP-DOCK-01", wms_domain.DockTypeOutbound},
		{"SHP-DOCK-02", wms_domain.DockTypeOutbound},
		{"FLEX-DOCK-01", wms_domain.DockTypeDual},
	}

	for tenantCode, warehouses := range data.Warehouses {
		tenant := data.Tenants[tenantCode]
		if tenant == nil {
			continue
		}
		for _, warehouse := range warehouses {
			for _, seed := range docks {
				dockType := seed.dockType
				dock := wms_domain.Dock{
					TenantID:    tenant.ID,
					WarehouseID: warehouse.ID,
					DockCode:    seed.code,
					DockType:    &dockType,
					IsActive:    true,
				}
				if err := db.Omit("ID").
					Where("tenant_id = ? AND warehouse_id = ? AND dock_code = ?", tenant.ID, warehouse.ID, seed.code).
					Assign(wms_domain.Dock{DockType: &dockType, IsActive: true}).
					FirstOrCreate(&dock).Error; err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func seedProductMaster(data *seededData) error {
	db := dbManager.Core()

	type productSeed struct {
		tenant       string
		categoryCode string
		categoryName string
		sku          string
		name         string
		uom          string
		tracking     int16
		strategy     int16
		attrs        map[string]any
	}
	products := []productSeed{
		{"FROZEN", "CAT-BEKU", "Makanan Beku", "FRZ-AYAM-UTUH-001", "Ayam Utuh Beku 1kg", "PCS", 2, 1, map[string]any{"temperature_celsius": -18, "shelf_life_days": 180}},
		{"FROZEN", "CAT-BEKU", "Makanan Beku", "FRZ-DAGING-SAPI-001", "Daging Sapi Beku 500g", "PCS", 2, 1, map[string]any{"temperature_celsius": -20, "shelf_life_days": 360}},
		{"STEEL", "CAT-BAJA", "Bahan Baja", "BJ-HBEAM-500", "Baja H-Beam 500x200", "PCS", 3, 2, map[string]any{"weight_kg": 500, "length_mm": 6000}},
		{"INDOFOOD", "CAT-MIE", "Mi Instan", "IND-MIE-GORENG", "Indomie Mi Goreng", "CTN", 2, 1, map[string]any{"flavor": "Mi Goreng", "shelf_life_days": 365}},
		{"UNILEVER", "CAT-PERAWATAN", "Perawatan Diri", "UNI-SABUN-LIFEBUOY", "Lifebuoy Sabun Cair 400ml", "BOX", 2, 1, map[string]any{"variant": "Total 10", "volume_ml": 400}},
		{"KALBE", "CAT-FARMASI", "Farmasi", "KLB-PROMAG-BOX", "Promag Tablet Box", "BOX", 2, 1, map[string]any{"dosage_form": "tablet", "bpom_required": true}},
		{"GGRM", "CAT-ROKOK", "Produk Tembakau", "GGRM-SURYA-12", "Gudang Garam Surya 12", "CTN", 2, 2, map[string]any{"tar_mg": 30, "nicotine_mg": 1.8}},
	}

	seenCategories := map[string]uuid.UUID{}
	for _, seed := range products {
		tenant := data.Tenants[seed.tenant]
		catKey := seed.tenant + ":" + seed.categoryCode
		categoryID, ok := seenCategories[catKey]
		if !ok {
			category := master_domain.ProductCategory{
				TenantID:     tenant.ID,
				CategoryCode: seed.categoryCode,
				CategoryName: seed.categoryName,
			}
			if err := db.Omit("ID").Where("tenant_id = ? AND category_code = ?", tenant.ID, seed.categoryCode).
				Assign(master_domain.ProductCategory{CategoryName: seed.categoryName}).
				FirstOrCreate(&category).Error; err != nil {
				return err
			}
			if category.ID == uuid.Nil {
				if err := db.Where("tenant_id = ? AND category_code = ?", tenant.ID, seed.categoryCode).
					First(&category).Error; err != nil {
					return err
				}
			}
			if category.ID == uuid.Nil {
				return fmt.Errorf("product category %s for tenant %s was not created", seed.categoryCode, seed.tenant)
			}
			categoryID = category.ID
			seenCategories[catKey] = categoryID

			if err := seedCategoryAttribute(db, tenant.ID, categoryID, "handling_note", 3, false, 1); err != nil {
				return err
			}
			if err := seedCategoryAttribute(db, tenant.ID, categoryID, "expiry_date_required", 1, false, 2); err != nil {
				return err
			}
		}

		attrs, err := json.Marshal(seed.attrs)
		if err != nil {
			return fmt.Errorf("marshal product attributes for %s: %w", seed.sku, err)
		}
		if err := db.Exec(`
			INSERT INTO master.ms_products (
				tenant_id,
				category_id,
				sku_code,
				sku_name,
				uom,
				tracking_type,
				inventory_strategy,
				product_attributes,
				is_active
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?::jsonb, TRUE)
			ON CONFLICT (tenant_id, sku_code) DO UPDATE SET
				category_id = EXCLUDED.category_id,
				sku_name = EXCLUDED.sku_name,
				uom = EXCLUDED.uom,
				tracking_type = EXCLUDED.tracking_type,
				inventory_strategy = EXCLUDED.inventory_strategy,
				product_attributes = EXCLUDED.product_attributes,
				is_active = TRUE
		`,
			tenant.ID,
			categoryID,
			seed.sku,
			seed.name,
			seed.uom,
			seed.tracking,
			seed.strategy,
			string(attrs),
		).Error; err != nil {
			return fmt.Errorf("upsert product %s: %w", seed.sku, err)
		}
	}

	for code, tenant := range data.Tenants {
		if code == "PLATFORM" {
			continue
		}
		if err := seedPartyMaster(db, tenant.ID, code); err != nil {
			return err
		}
	}

	return nil
}

func seedCategoryAttribute(db *gorm.DB, tenantID, categoryID uuid.UUID, name string, fieldType int16, required bool, sort int) error {
	attr := master_domain.CategoryAttribute{
		TenantID:      tenantID,
		CategoryID:    categoryID,
		AttributeName: name,
		FieldType:     master_domain.FieldType(fieldType),
		IsRequired:    required,
		SortOrder:     sort,
	}
	return db.Omit("ID").Where("tenant_id = ? AND category_id = ? AND attribute_name = ?", tenantID, categoryID, name).
		Assign(master_domain.CategoryAttribute{FieldType: master_domain.FieldType(fieldType), IsRequired: required, SortOrder: sort}).
		FirstOrCreate(&attr).Error
}

func seedPartyMaster(db *gorm.DB, tenantID uuid.UUID, tenantCode string) error {
	parties := []struct {
		kind string
		code string
		name string
	}{
		{"supplier", "SUP-" + tenantCode + "-01", supplierNames(tenantCode)[0]},
		{"supplier", "SUP-" + tenantCode + "-02", supplierNames(tenantCode)[1]},
		{"customer", "CUST-" + tenantCode + "-01", customerNames(tenantCode)[0]},
		{"customer", "CUST-" + tenantCode + "-02", customerNames(tenantCode)[1]},
		{"carrier", "CAR-" + tenantCode + "-01", "PT Siba Surya"},
		{"carrier", "CAR-" + tenantCode + "-02", "PT Citra Van Titipan Kilat"},
	}
	for _, party := range parties {
		switch party.kind {
		case "supplier":
			row := master_domain.Supplier{TenantID: tenantID, SupplierCode: party.code, SupplierName: party.name, IsActive: true}
			if err := db.Omit("ID").Where("tenant_id = ? AND supplier_code = ?", tenantID, party.code).
				Assign(master_domain.Supplier{SupplierName: party.name, IsActive: true}).
				FirstOrCreate(&row).Error; err != nil {
				return err
			}
		case "customer":
			row := master_domain.Customer{TenantID: tenantID, CustomerCode: party.code, CustomerName: party.name, IsActive: true}
			if err := db.Omit("ID").Where("tenant_id = ? AND customer_code = ?", tenantID, party.code).
				Assign(master_domain.Customer{CustomerName: party.name, IsActive: true}).
				FirstOrCreate(&row).Error; err != nil {
				return err
			}
		case "carrier":
			row := master_domain.Carrier{TenantID: tenantID, CarrierCode: party.code, CarrierName: party.name, VehicleType: "truk", IsActive: true}
			if err := db.Omit("ID").Where("tenant_id = ? AND carrier_code = ?", tenantID, party.code).
				Assign(master_domain.Carrier{CarrierName: party.name, VehicleType: "truk", IsActive: true}).
				FirstOrCreate(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedIntercompanyMaster(data *seededData) error {
	db := dbManager.Core()

	type intercompanySeed struct {
		buyer  string
		seller string
		sku    string
		name   string
	}
	seeds := []intercompanySeed{
		{buyer: "FROZEN", seller: "INDOFOOD", sku: "FRZ-AYAM-UTUH-001", name: "Ayam Utuh Beku 1kg"},
		{buyer: "KALBE", seller: "UNILEVER", sku: "KLB-PROMAG-BOX", name: "Promag Tablet Box"},
	}

	for _, seed := range seeds {
		buyer := data.Tenants[seed.buyer]
		seller := data.Tenants[seed.seller]
		if buyer == nil || seller == nil {
			continue
		}

		supplier := master_domain.Supplier{
			TenantID:         buyer.ID,
			SupplierCode:     "INT-" + seed.seller,
			SupplierName:     seller.TenantName,
			InternalTenantID: &seller.ID,
			IsActive:         true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND supplier_code = ?", buyer.ID, supplier.SupplierCode).
			Assign(master_domain.Supplier{SupplierName: supplier.SupplierName, InternalTenantID: &seller.ID, IsActive: true}).
			FirstOrCreate(&supplier).Error; err != nil {
			return err
		}

		customer := master_domain.Customer{
			TenantID:         seller.ID,
			CustomerCode:     "INT-" + seed.buyer,
			CustomerName:     buyer.TenantName,
			InternalTenantID: &buyer.ID,
			IsActive:         true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND customer_code = ?", seller.ID, customer.CustomerCode).
			Assign(master_domain.Customer{CustomerName: customer.CustomerName, InternalTenantID: &buyer.ID, IsActive: true}).
			FirstOrCreate(&customer).Error; err != nil {
			return err
		}

		category := master_domain.ProductCategory{
			TenantID:     seller.ID,
			CategoryCode: "CAT-INTERCO",
			CategoryName: "Intercompany Trading",
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND category_code = ?", seller.ID, category.CategoryCode).
			Assign(master_domain.ProductCategory{CategoryName: category.CategoryName}).
			FirstOrCreate(&category).Error; err != nil {
			return err
		}
		if category.ID == uuid.Nil {
			if err := db.Where("tenant_id = ? AND category_code = ?", seller.ID, category.CategoryCode).
				First(&category).Error; err != nil {
				return err
			}
		}
		if category.ID == uuid.Nil {
			return fmt.Errorf("intercompany product category %s for seller %s was not created", category.CategoryCode, seed.seller)
		}

		product := master_domain.Product{
			TenantID:          seller.ID,
			CategoryID:        category.ID,
			SKUCode:           seed.sku,
			SKUName:           seed.name,
			UOM:               "PCS",
			TrackingType:      master_domain.TrackingType(2),
			InventoryStrategy: master_domain.InventoryStrategy(1),
			IsActive:          true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND sku_code = ?", seller.ID, seed.sku).
			Assign(master_domain.Product{CategoryID: category.ID, SKUName: seed.name, UOM: "PCS", TrackingType: product.TrackingType, InventoryStrategy: product.InventoryStrategy, IsActive: true}).
			FirstOrCreate(&product).Error; err != nil {
			return err
		}
	}

	return nil
}

func supplierNames(tenantCode string) []string {
	names := map[string][]string{
		"FROZEN":   {"PT Japfa Comfeed Indonesia Tbk", "PT Charoen Pokphand Indonesia Tbk"},
		"STEEL":    {"PT Krakatau Steel Tbk", "PT Gunung Raja Paksi Tbk"},
		"INDOFOOD": {"PT Bogasari Flour Mills", "PT Salim Ivomas Pratama Tbk"},
		"UNILEVER": {"PT Unilever Oleochemical Indonesia", "PT Lautan Luas Tbk"},
		"KALBE":    {"PT Kimia Farma Tbk", "PT Dexa Medica"},
		"GGRM":     {"PT Bukit Muria Jaya", "PT Nojorono Tobacco International"},
	}
	if v, ok := names[tenantCode]; ok {
		return v
	}
	return []string{"PT Sumber Makmur Indonesia", "PT Nusantara Mitra Sejati"}
}

func customerNames(tenantCode string) []string {
	names := map[string][]string{
		"FROZEN":   {"PT Sumber Alfaria Trijaya Tbk", "PT Matahari Putra Prima Tbk"},
		"STEEL":    {"PT Wijaya Karya Beton Tbk", "PT Adhi Karya Tbk"},
		"INDOFOOD": {"PT Indomarco Prismatama", "PT Midi Utama Indonesia Tbk"},
		"UNILEVER": {"PT Hero Supermarket Tbk", "PT Trans Retail Indonesia"},
		"KALBE":    {"PT Enseval Putera Megatrading Tbk", "PT Century Franchisindo Utama"},
		"GGRM":     {"PT Sumber Cipta Multiniaga", "PT Surya Madistrindo"},
	}
	if v, ok := names[tenantCode]; ok {
		return v
	}
	return []string{"PT Pelanggan Nusantara", "PT Ritel Indonesia Sejahtera"}
}

func seedIAMMaster(data *seededData) error {
	db := dbManager.IAM()

	permissions, err := seedPermissions(db)
	if err != nil {
		return fmt.Errorf("permissions: %w", err)
	}
	if err := seedRoles(db, data, permissions); err != nil {
		return fmt.Errorf("roles: %w", err)
	}
	if err := seedUsers(db, data); err != nil {
		return fmt.Errorf("users: %w", err)
	}
	return nil
}

func seedPermissions(db *gorm.DB) (map[string]*iam_domain.Permission, error) {
	modules := []string{
		rbac.ModulePlatform,
		rbac.ModuleIAM,
		rbac.ModuleWMS,
		rbac.ModuleOMS,
		rbac.ModuleInventory,
		rbac.ModuleForms,
		rbac.ModuleWorkflow,
		rbac.ModuleRules,
		rbac.ModuleTask,
		rbac.ModuleAuditLog,
		rbac.ModuleReports,
		rbac.ModuleReporting,
		rbac.ModuleDocument,
		rbac.ModuleTMS,
	}
	actions := []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate, rbac.ActionDelete, rbac.ActionApprove, rbac.ActionExecute}

	result := map[string]*iam_domain.Permission{}
	for _, module := range modules {
		for _, action := range actions {
			code := string(rbac.Of(module, action))
			perm := iam_domain.Permission{
				PermissionCode: code,
				PermissionName: fmt.Sprintf("%s %s", actionName(action), moduleName(module)),
				ModuleName:     module,
			}
			if err := db.Omit("ID").Where("permission_code = ?", code).
				Assign(iam_domain.Permission{PermissionName: perm.PermissionName, ModuleName: module}).
				FirstOrCreate(&perm).Error; err != nil {
				return nil, err
			}
			p := perm
			result[code] = &p
		}
	}

	for _, def := range enterprisePermissionDefs() {
		perm := iam_domain.Permission{
			PermissionCode: def.code,
			PermissionName: def.name,
			ModuleName:     def.module,
		}
		if err := db.Omit("ID").Where("permission_code = ?", def.code).
			Assign(iam_domain.Permission{PermissionName: def.name, ModuleName: def.module}).
			FirstOrCreate(&perm).Error; err != nil {
			return nil, err
		}
		p := perm
		result[def.code] = &p
	}

	return result, nil
}

type enterprisePermissionDef struct {
	code   string
	name   string
	module string
}

func enterprisePermissionDefs() []enterprisePermissionDef {
	return []enterprisePermissionDef{
		{string(rbac.PermissionSalesOrderView), "Lihat Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderCreate), "Buat Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderUpdate), "Ubah Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderApprove), "Setujui Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderAllocate), "Alokasi Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderCancel), "Batalkan Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderHold), "Tahan Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionSalesOrderReleaseHold), "Lepas Hold Sales Order", rbac.ScopeSalesOrder},
		{string(rbac.PermissionPurchaseOrderView), "Lihat Purchase Order", rbac.ScopePurchaseOrder},
		{string(rbac.PermissionPurchaseOrderCreate), "Buat Purchase Order", rbac.ScopePurchaseOrder},
		{string(rbac.PermissionPurchaseOrderUpdate), "Ubah Purchase Order", rbac.ScopePurchaseOrder},
		{string(rbac.PermissionPurchaseOrderApprove), "Setujui Purchase Order", rbac.ScopePurchaseOrder},
		{string(rbac.PermissionPurchaseOrderCancel), "Batalkan Purchase Order", rbac.ScopePurchaseOrder},
		{string(rbac.PermissionReturnView), "Lihat Return", rbac.ScopeReturn},
		{string(rbac.PermissionReturnCreate), "Buat Return", rbac.ScopeReturn},
		{string(rbac.PermissionReturnUpdate), "Ubah Return", rbac.ScopeReturn},
		{string(rbac.PermissionReturnApprove), "Setujui Return", rbac.ScopeReturn},
		{string(rbac.PermissionAllocationView), "Lihat Alokasi", rbac.ScopeAllocation},
		{string(rbac.PermissionAllocationExecute), "Proses Alokasi", rbac.ScopeAllocation},
		{string(rbac.PermissionApprovalView), "Lihat Approval", rbac.ScopeApproval},
		{string(rbac.PermissionApprovalExecute), "Proses Approval", rbac.ScopeApproval},
		{string(rbac.PermissionOutboundView), "Lihat Outbound", "outbound"},
		{string(rbac.PermissionOutboundCreate), "Buat Outbound", "outbound"},
		{string(rbac.PermissionOutboundAllocate), "Alokasi Outbound", "outbound"},
		{string(rbac.PermissionOutboundWaveGenerate), "Buat Wave", "outbound"},
		{string(rbac.PermissionOutboundWaveOptimize), "Optimasi Wave", "outbound"},
		{string(rbac.PermissionOutboundWavePlan), "Plan Wave", "outbound"},
		{string(rbac.PermissionOutboundWaveRelease), "Release Wave", "outbound"},
		{string(rbac.PermissionOutboundWaveCancel), "Cancel Wave", "outbound"},
		{string(rbac.PermissionOutboundWaveSupervisorCancel), "Supervisor Cancel Wave", "outbound"},
		{string(rbac.PermissionOutboundShortPick), "Record Short Pick", "outbound"},
		{string(rbac.PermissionOutboundReplenishmentGenerate), "Generate Replenishment", "outbound"},
		{string(rbac.PermissionOutboundPick), "Proses Picking", "outbound"},
		{string(rbac.PermissionOutboundPack), "Proses Packing", "outbound"},
		{string(rbac.PermissionOutboundDispatch), "Proses Dispatch", "outbound"},
		{string(rbac.PermissionOutboundVAS), "Proses VAS", "outbound"},
		{string(rbac.PermissionOutboundVASWaive), "Waive VAS", "outbound"},
		{string(rbac.PermissionOutboundApprove), "Setujui Outbound", "outbound"},
		{string(rbac.PermissionInventoryAdjustCreate), "Buat Penyesuaian Persediaan", rbac.ModuleInventory},
		{string(rbac.PermissionInventoryAdjustApprove), "Setujui Penyesuaian Persediaan", rbac.ModuleInventory},
		{string(rbac.PermissionInventoryHoldCreate), "Buat Hold Persediaan", rbac.ModuleInventory},
		{string(rbac.PermissionInventoryHoldRelease), "Lepas Hold Persediaan", rbac.ModuleInventory},
		{string(rbac.PermissionBillingARInvoiceView), "Lihat AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceEdit), "Ubah AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceTaxEdit), "Ubah Pajak AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceDiscountEdit), "Ubah Diskon AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceGenerate), "Generate AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceApprove), "Setujui AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceCancel), "Batalkan AR Invoice", rbac.ScopeBilling},
		{string(rbac.PermissionBillingARInvoiceMarkPaid), "Tandai AR Invoice Lunas", rbac.ScopeBilling},
		{string(rbac.PermissionBillingAPBillView), "Lihat AP Vendor Bill", rbac.ScopeBilling},
		{string(rbac.PermissionBillingAPBillCreate), "Buat AP Vendor Bill", rbac.ScopeBilling},
		{string(rbac.PermissionBillingAPBillMatch), "Proses 3-Way Matching", rbac.ScopeBilling},
		{string(rbac.PermissionBillingAPBillApprove), "Setujui AP Vendor Bill", rbac.ScopeBilling},
		{string(rbac.PermissionBillingAPBillReject), "Tolak AP Vendor Bill", rbac.ScopeBilling},
		{string(rbac.PermissionBillingAPBillMarkPaid), "Tandai AP Vendor Bill Lunas", rbac.ScopeBilling},
		{string(rbac.PermissionBillingTaxRuleManage), "Kelola Tax Rule", rbac.ScopeBilling},
		{string(rbac.PermissionBillingDiscountRuleManage), "Kelola Discount Rule", rbac.ScopeBilling},
		{string(rbac.PermissionReportingFinancialARAgingView), "Lihat Laporan AR Aging", rbac.ModuleReporting},
		{string(rbac.PermissionReportingFinancialAPAgingView), "Lihat Laporan AP Aging", rbac.ModuleReporting},
		{string(rbac.PermissionReportingOperationalInventoryAgingView), "Lihat Laporan Inventory Aging", rbac.ModuleReporting},
		{string(rbac.PermissionReportingOperationalWorkerProductivityView), "Lihat Laporan Produktivitas Pekerja", rbac.ModuleReporting},
		{string(rbac.PermissionReportingExport), "Ekspor Laporan", rbac.ModuleReporting},
		{string(rbac.PermissionDocumentGenerate), "Generate Dokumen", rbac.ModuleDocument},
		{string(rbac.PermissionDocumentDownload), "Unduh Dokumen", rbac.ModuleDocument},
		{string(rbac.PermissionDocumentTemplateManage), "Kelola Template Dokumen", rbac.ModuleDocument},
		{string(rbac.PermissionControlTowerView), "Lihat Control Tower", rbac.ScopeControlTower},
		{string(rbac.PermissionAlertsView), "Lihat Alert Center", rbac.ScopeAlerts},
		{string(rbac.PermissionAlertsAcknowledge), "Acknowledge Alert", rbac.ScopeAlerts},
		{string(rbac.PermissionAlertsResolve), "Resolve Alert", rbac.ScopeAlerts},
		{string(rbac.PermissionAlertsDismiss), "Dismiss Alert", rbac.ScopeAlerts},
		{string(rbac.PermissionFormsView), "Lihat Dynamic Forms", rbac.ModuleForms},
		{string(rbac.PermissionFormsCreate), "Buat Dynamic Forms", rbac.ModuleForms},
		{string(rbac.PermissionFormsUpdate), "Ubah Dynamic Forms", rbac.ModuleForms},
		{string(rbac.PermissionFormsVersionManage), "Kelola Versi Dynamic Forms", rbac.ModuleForms},
		{string(rbac.PermissionFormsActivate), "Aktifkan Versi Dynamic Forms", rbac.ModuleForms},
		{string(rbac.PermissionFormsSubmit), "Submit Dynamic Forms", rbac.ModuleForms},
		{string(rbac.PermissionYardView), "Lihat Yard", rbac.ScopeYard},
		{string(rbac.PermissionYardManage), "Kelola Yard", rbac.ScopeYard},
		{string(rbac.PermissionYardCheckIn), "Gate Check-In", rbac.ScopeYard},
		{string(rbac.PermissionYardCheckOut), "Gate Check-Out", rbac.ScopeYard},
		{string(rbac.PermissionDockView), "Lihat Dock", rbac.ScopeDock},
		{string(rbac.PermissionDockAssign), "Assign Dock", rbac.ScopeDock},
		{string(rbac.PermissionDockExecute), "Eksekusi Dock", rbac.ScopeDock},
		{string(rbac.PermissionCarrierManage), "Kelola Carrier", rbac.ScopeCarrier},
		{string(rbac.PermissionAppointmentManage), "Kelola Appointment", rbac.ScopeAppointment},
		{string(rbac.PermissionCustomerPortalAccess), "Akses Customer Portal", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerPortalAdmin), "Kelola User Customer Portal", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerDashboardView), "Lihat Dashboard Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerOrderView), "Lihat Order Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerShipmentView), "Lihat Shipment Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerInventoryView), "Lihat Inventory Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerInvoiceView), "Lihat Invoice Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerRMAView), "Lihat RMA Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerRMACreate), "Buat RMA Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerDocumentDownload), "Unduh Dokumen Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerAlertView), "Lihat Alert Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionCustomerAnalyticsView), "Lihat Analytics Customer", rbac.ModuleCustomerPortal},
		{string(rbac.PermissionSupplierPortalAccess), "Akses Supplier Portal", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierPortalAdmin), "Kelola User Supplier Portal", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierDashboardView), "Lihat Dashboard Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierPurchaseOrderView), "Lihat PO Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierASNView), "Lihat ASN Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierASNCreate), "Buat ASN Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierASNUpdate), "Ubah ASN Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierASNSubmit), "Submit ASN Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierReceivingView), "Lihat Receiving Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierReturnView), "Lihat Return Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierDocumentDownload), "Unduh Dokumen Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierPerformanceView), "Lihat Performance Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionSupplierAlertView), "Lihat Alert Supplier", rbac.ModuleSupplierPortal},
		{string(rbac.PermissionIAMTenantManage), "Kelola Tenant", rbac.ModuleIAM},
		{string(rbac.PermissionIAMSubscriptionManage), "Kelola Subscription", rbac.ModuleIAM},
		{string(rbac.PermissionIAMUserManage), "Kelola User", rbac.ModuleIAM},
		{string(rbac.PermissionIAMRoleManage), "Kelola Role & Permission", rbac.ModuleIAM},
		{string(rbac.PermissionIAMWarehouseManage), "Kelola Warehouse", rbac.ModuleIAM},
	}
}

func actionName(action string) string {
	names := map[string]string{
		rbac.ActionRead:    "Lihat",
		rbac.ActionCreate:  "Buat",
		rbac.ActionUpdate:  "Ubah",
		rbac.ActionDelete:  "Hapus",
		rbac.ActionApprove: "Setujui",
		rbac.ActionExecute: "Proses",
	}
	if v, ok := names[action]; ok {
		return v
	}
	return action
}

func moduleName(module string) string {
	names := map[string]string{
		rbac.ModulePlatform:       "Platform",
		rbac.ModuleIAM:            "Pengguna",
		rbac.ModuleWMS:            "Gudang",
		rbac.ModuleOMS:            "Pesanan",
		rbac.ModuleInventory:      "Persediaan",
		rbac.ModuleForms:          "Form",
		rbac.ModuleWorkflow:       "Alur Kerja",
		rbac.ModuleRules:          "Aturan",
		rbac.ModuleTask:           "Tugas",
		rbac.ModuleAuditLog:       "Audit",
		rbac.ModuleReports:        "Laporan",
		rbac.ModuleReporting:      "Reporting",
		rbac.ModuleDocument:       "Dokumen",
		rbac.ModuleTMS:            "Transportasi",
		rbac.ModuleCustomerPortal: "Customer Portal",
		rbac.ModuleSupplierPortal: "Supplier Portal",
	}
	if v, ok := names[module]; ok {
		return v
	}
	return module
}

func seedRoles(db *gorm.DB, data *seededData, permissions map[string]*iam_domain.Permission) error {
	tenantAdminPerms := allPermissionCodes(permissions)
	salesAdminPerms := append(
		permissionSet([]string{rbac.ModuleOMS, rbac.ModuleReports}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate, rbac.ActionApprove, rbac.ActionExecute}),
		salesOrderPermissionSet()...,
	)
	salesAdminPerms = append(salesAdminPerms, returnPermissionSet()...)
	salesAdminPerms = append(salesAdminPerms, allocationPermissionSet()...)
	salesAdminPerms = append(salesAdminPerms, approvalPermissionSet()...)
	salesAdminPerms = append(salesAdminPerms, outboundReadOnlyPermissionSet()...)

	salesUserPerms := append(
		permissionSet([]string{rbac.ModuleOMS}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate}),
		salesOrderWriterPermissionSet()...,
	)

	purchasingAdminPerms := append(
		permissionSet([]string{rbac.ModuleOMS, rbac.ModuleReports}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate, rbac.ActionApprove}),
		purchaseOrderPermissionSet()...,
	)
	purchasingAdminPerms = append(purchasingAdminPerms, []string{
		string(rbac.PermissionSalesOrderView),
		string(rbac.PermissionApprovalView),
		string(rbac.PermissionApprovalExecute),
	}...)
	purchasingAdminPerms = append(purchasingAdminPerms, outboundReadOnlyPermissionSet()...)

	procurementUserPerms := append(
		permissionSet([]string{rbac.ModuleOMS}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate}),
		purchaseOrderWriterPermissionSet()...,
	)

	warehouseManagerPerms := append(
		permissionSet([]string{rbac.ModuleWMS, rbac.ModuleInventory, rbac.ModuleTask, rbac.ModuleReports}, []string{rbac.ActionRead, rbac.ActionUpdate, rbac.ActionApprove, rbac.ActionExecute}),
		warehouseOmsPermissionSet()...,
	)
	warehouseManagerPerms = append(warehouseManagerPerms, outboundPermissionSet()...)
	warehouseManagerPerms = append(warehouseManagerPerms, inventoryAdjustmentPermissionSet()...)
	warehouseManagerPerms = append(warehouseManagerPerms, inventoryHoldPermissionSet()...)
	warehouseManagerPerms = append(warehouseManagerPerms,
		string(rbac.PermissionBillingAPBillView),
		string(rbac.PermissionBillingARInvoiceView),
	)
	warehouseManagerPerms = append(warehouseManagerPerms, operationalReportingPermissionSet()...)
	warehouseManagerPerms = append(warehouseManagerPerms, documentOperatorPermissionSet()...)
	warehouseManagerPerms = append(warehouseManagerPerms, controlTowerOperatorPermissionSet()...)
	warehouseManagerPerms = append(warehouseManagerPerms, yardDockOperatorPermissionSet()...)

	financeAdminPerms := billingAdminPermissionSet()
	financeAdminPerms = append(financeAdminPerms, financialReportingPermissionSet()...)
	financeAdminPerms = append(financeAdminPerms, documentOperatorPermissionSet()...)
	financeAdminPerms = append(financeAdminPerms, alertReadOnlyPermissionSet()...)
	arStaffPerms := arBillingPermissionSet()
	arStaffPerms = append(arStaffPerms,
		string(rbac.PermissionReportingFinancialARAgingView),
		string(rbac.PermissionReportingExport),
	)
	apStaffPerms := apBillingPermissionSet()
	apStaffPerms = append(apStaffPerms,
		string(rbac.PermissionReportingFinancialAPAgingView),
		string(rbac.PermissionReportingExport),
	)
	viewerPerms := append(enterpriseReadOnlyPermissionSet(),
		string(rbac.PermissionBillingARInvoiceView),
		string(rbac.PermissionBillingAPBillView),
	)
	viewerPerms = append(viewerPerms, reportingReadOnlyPermissionSet()...)
	viewerPerms = append(viewerPerms, string(rbac.PermissionDocumentDownload))
	viewerPerms = append(viewerPerms, alertReadOnlyPermissionSet()...)
	viewerPerms = append(viewerPerms, yardDockReadOnlyPermissionSet()...)

	roleDefs := []struct {
		code   string
		name   string
		system bool
		perms  []string
	}{
		{"SUPER_ADMIN", "Super Admin", true, allPermissionCodes(permissions)},
		{"ADMIN_TENANT", "Tenant Admin", true, tenantAdminPerms},
		{"FINANCE_ADMIN", "Finance Admin", true, financeAdminPerms},
		{"AR_STAFF", "AR Staff", true, arStaffPerms},
		{"AP_STAFF", "AP Staff", true, apStaffPerms},
		{"VIEWER", "Viewer", true, viewerPerms},
		{"SALES_ADMIN", "Sales Admin", true, salesAdminPerms},
		{"SALES_USER", "Sales User", true, salesUserPerms},
		{"PROCUREMENT_ADMIN", "Procurement Admin", true, purchasingAdminPerms},
		{"PROCUREMENT_USER", "Procurement User", true, procurementUserPerms},
		{"PURCHASING_ADMIN", "Purchasing Admin", true, purchasingAdminPerms},
		{"CUSTOMER_ADMIN", "Customer Portal Admin", true, customerPortalAdminPermissionSet()},
		{"CUSTOMER_USER", "Customer Portal User", true, customerPortalUserPermissionSet()},
		{"SUPPLIER_ADMIN", "Supplier Portal Admin", true, supplierPortalAdminPermissionSet()},
		{"SUPPLIER_USER", "Supplier Portal User", true, supplierPortalUserPermissionSet()},
		{"WAREHOUSE_MANAGER", "Warehouse Manager", true, warehouseManagerPerms},
		{"MANAGER_TENANT", "Manager Tenant", true, append(append(append(append(append(append(append(append(permissionSet([]string{rbac.ModuleWMS, rbac.ModuleOMS, rbac.ModuleInventory, rbac.ModuleForms, rbac.ModuleReports, rbac.ModuleTask, rbac.ModuleTMS}, []string{rbac.ActionRead, rbac.ActionUpdate, rbac.ActionApprove, rbac.ActionExecute}), enterpriseReadAndApprovalPermissionSet()...), outboundPermissionSet()...), inventoryAdjustmentPermissionSet()...), inventoryHoldPermissionSet()...), reportingOperatorPermissionSet()...), documentOperatorPermissionSet()...), controlTowerOperatorPermissionSet()...), yardDockOperatorPermissionSet()...)},
		{"ADMIN_WAREHOUSE", "Admin Gudang", true, append(append(append(append(append(append(append(append(permissionSet([]string{rbac.ModuleWMS, rbac.ModuleInventory, rbac.ModuleTask, rbac.ModuleForms, rbac.ModuleReports, rbac.ModuleTMS}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate, rbac.ActionDelete, rbac.ActionApprove, rbac.ActionExecute}), outboundPermissionSet()...), inventoryAdjustmentPermissionSet()...), inventoryHoldPermissionSet()...), operationalReportingPermissionSet()...), documentOperatorPermissionSet()...), controlTowerOperatorPermissionSet()...), yardDockOperatorPermissionSet()...), []string{string(rbac.PermissionIAMUserManage)}...)},
		{"MANAGER_WAREHOUSE", "Manager / SPV Gudang", true, warehouseManagerPerms},
		{"OPERATIONAL_WAREHOUSE", "Operasional Gudang", true, append(append(permissionSet([]string{rbac.ModuleWMS, rbac.ModuleInventory, rbac.ModuleTask, rbac.ModuleTMS}, []string{rbac.ActionRead, rbac.ActionExecute}), outboundOperationalPermissionSet()...), yardDockExecutionPermissionSet()...)},
	}

	for tenantCode, tenant := range data.Tenants {
		data.Roles[tenantCode] = map[string]*iam_domain.Role{}
		for _, def := range roleDefs {
			if tenantCode == "PLATFORM" && def.code != "SUPER_ADMIN" {
				continue
			}
			if tenantCode != "PLATFORM" && def.code == "SUPER_ADMIN" {
				continue
			}

			role := iam_domain.Role{
				TenantID:     tenant.ID,
				RoleCode:     def.code,
				RoleName:     def.name,
				IsSystemRole: def.system,
			}
			if err := db.Omit("ID").Where("tenant_id = ? AND role_code = ?", tenant.ID, def.code).
				Assign(iam_domain.Role{RoleName: def.name, IsSystemRole: def.system}).
				FirstOrCreate(&role).Error; err != nil {
				return err
			}
			r := role
			data.Roles[tenantCode][def.code] = &r

			for _, permCode := range def.perms {
				perm, ok := permissions[permCode]
				if !ok {
					continue
				}
				rp := iam_domain.RolePermission{RoleID: role.ID, PermissionID: perm.ID}
				if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rp).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func allPermissionCodes(perms map[string]*iam_domain.Permission) []string {
	codes := make([]string, 0, len(perms))
	for code := range perms {
		codes = append(codes, code)
	}
	return codes
}

func permissionSet(modules, actions []string) []string {
	codes := make([]string, 0, len(modules)*len(actions))
	for _, module := range modules {
		for _, action := range actions {
			codes = append(codes, string(rbac.Of(module, action)))
		}
	}
	return codes
}

func salesOrderPermissionSet() []string {
	return []string{
		string(rbac.PermissionSalesOrderView),
		string(rbac.PermissionSalesOrderCreate),
		string(rbac.PermissionSalesOrderUpdate),
		string(rbac.PermissionSalesOrderApprove),
		string(rbac.PermissionSalesOrderAllocate),
		string(rbac.PermissionSalesOrderCancel),
		string(rbac.PermissionSalesOrderHold),
		string(rbac.PermissionSalesOrderReleaseHold),
	}
}

func salesOrderWriterPermissionSet() []string {
	return []string{
		string(rbac.PermissionSalesOrderView),
		string(rbac.PermissionSalesOrderCreate),
		string(rbac.PermissionSalesOrderUpdate),
	}
}

func purchaseOrderPermissionSet() []string {
	return []string{
		string(rbac.PermissionPurchaseOrderView),
		string(rbac.PermissionPurchaseOrderCreate),
		string(rbac.PermissionPurchaseOrderUpdate),
		string(rbac.PermissionPurchaseOrderApprove),
		string(rbac.PermissionPurchaseOrderCancel),
	}
}

func purchaseOrderWriterPermissionSet() []string {
	return []string{
		string(rbac.PermissionPurchaseOrderView),
		string(rbac.PermissionPurchaseOrderCreate),
		string(rbac.PermissionPurchaseOrderUpdate),
	}
}

func returnPermissionSet() []string {
	return []string{
		string(rbac.PermissionReturnView),
		string(rbac.PermissionReturnCreate),
		string(rbac.PermissionReturnUpdate),
		string(rbac.PermissionReturnApprove),
	}
}

func allocationPermissionSet() []string {
	return []string{
		string(rbac.PermissionAllocationView),
		string(rbac.PermissionAllocationExecute),
		string(rbac.PermissionSalesOrderAllocate),
	}
}

func approvalPermissionSet() []string {
	return []string{
		string(rbac.PermissionApprovalView),
		string(rbac.PermissionApprovalExecute),
	}
}

func billingAdminPermissionSet() []string {
	perms := append(arBillingPermissionSet(), apBillingPermissionSet()...)
	perms = append(perms,
		string(rbac.PermissionBillingTaxRuleManage),
		string(rbac.PermissionBillingDiscountRuleManage),
	)
	return perms
}

func arBillingPermissionSet() []string {
	return []string{
		string(rbac.PermissionSalesOrderView),
		string(rbac.PermissionBillingARInvoiceView),
		string(rbac.PermissionBillingARInvoiceEdit),
		string(rbac.PermissionBillingARInvoiceTaxEdit),
		string(rbac.PermissionBillingARInvoiceDiscountEdit),
		string(rbac.PermissionBillingARInvoiceGenerate),
		string(rbac.PermissionBillingARInvoiceApprove),
		string(rbac.PermissionBillingARInvoiceCancel),
		string(rbac.PermissionBillingARInvoiceMarkPaid),
	}
}

func apBillingPermissionSet() []string {
	return []string{
		string(rbac.PermissionPurchaseOrderView),
		string(rbac.PermissionBillingAPBillView),
		string(rbac.PermissionBillingAPBillCreate),
		string(rbac.PermissionBillingAPBillMatch),
		string(rbac.PermissionBillingAPBillApprove),
		string(rbac.PermissionBillingAPBillReject),
		string(rbac.PermissionBillingAPBillMarkPaid),
	}
}

func financialReportingPermissionSet() []string {
	return []string{
		string(rbac.PermissionReportingFinancialARAgingView),
		string(rbac.PermissionReportingFinancialAPAgingView),
		string(rbac.PermissionReportingExport),
	}
}

func operationalReportingPermissionSet() []string {
	return []string{
		string(rbac.PermissionReportingOperationalInventoryAgingView),
		string(rbac.PermissionReportingOperationalWorkerProductivityView),
		string(rbac.PermissionReportingExport),
	}
}

func reportingReadOnlyPermissionSet() []string {
	return []string{
		string(rbac.PermissionReportingFinancialARAgingView),
		string(rbac.PermissionReportingFinancialAPAgingView),
		string(rbac.PermissionReportingOperationalInventoryAgingView),
		string(rbac.PermissionReportingOperationalWorkerProductivityView),
	}
}

func reportingOperatorPermissionSet() []string {
	perms := reportingReadOnlyPermissionSet()
	perms = append(perms, string(rbac.PermissionReportingExport))
	return perms
}

func documentOperatorPermissionSet() []string {
	return []string{
		string(rbac.PermissionDocumentGenerate),
		string(rbac.PermissionDocumentDownload),
	}
}

func alertReadOnlyPermissionSet() []string {
	return []string{
		string(rbac.PermissionControlTowerView),
		string(rbac.PermissionAlertsView),
	}
}

func controlTowerOperatorPermissionSet() []string {
	return []string{
		string(rbac.PermissionControlTowerView),
		string(rbac.PermissionAlertsView),
		string(rbac.PermissionAlertsAcknowledge),
		string(rbac.PermissionAlertsResolve),
		string(rbac.PermissionAlertsDismiss),
	}
}

func yardDockReadOnlyPermissionSet() []string {
	return []string{
		string(rbac.PermissionYardView),
		string(rbac.PermissionDockView),
	}
}

func yardDockOperatorPermissionSet() []string {
	return []string{
		string(rbac.PermissionYardView),
		string(rbac.PermissionYardManage),
		string(rbac.PermissionYardCheckIn),
		string(rbac.PermissionYardCheckOut),
		string(rbac.PermissionDockView),
		string(rbac.PermissionDockAssign),
		string(rbac.PermissionDockExecute),
		string(rbac.PermissionCarrierManage),
		string(rbac.PermissionAppointmentManage),
	}
}

func yardDockExecutionPermissionSet() []string {
	return []string{
		string(rbac.PermissionYardView),
		string(rbac.PermissionYardCheckIn),
		string(rbac.PermissionYardCheckOut),
		string(rbac.PermissionDockView),
		string(rbac.PermissionDockAssign),
		string(rbac.PermissionDockExecute),
	}
}

func enterpriseReadOnlyPermissionSet() []string {
	return []string{
		string(rbac.PermissionSalesOrderView),
		string(rbac.PermissionPurchaseOrderView),
		string(rbac.PermissionReturnView),
		string(rbac.PermissionAllocationView),
	}
}

func enterpriseReadAndApprovalPermissionSet() []string {
	perms := enterpriseReadOnlyPermissionSet()
	perms = append(perms,
		string(rbac.PermissionSalesOrderApprove),
		string(rbac.PermissionPurchaseOrderApprove),
		string(rbac.PermissionReturnApprove),
		string(rbac.PermissionApprovalView),
		string(rbac.PermissionApprovalExecute),
	)
	return perms
}

func warehouseOmsPermissionSet() []string {
	perms := enterpriseReadOnlyPermissionSet()
	perms = append(perms,
		string(rbac.PermissionAllocationExecute),
		string(rbac.PermissionSalesOrderAllocate),
	)
	return perms
}

func inventoryAdjustmentPermissionSet() []string {
	return []string{
		string(rbac.PermissionInventoryAdjustCreate),
		string(rbac.PermissionInventoryAdjustApprove),
	}
}

func inventoryHoldPermissionSet() []string {
	return []string{
		string(rbac.PermissionInventoryHoldCreate),
		string(rbac.PermissionInventoryHoldRelease),
	}
}

func outboundPermissionSet() []string {
	return []string{
		string(rbac.PermissionOutboundView),
		string(rbac.PermissionOutboundCreate),
		string(rbac.PermissionOutboundAllocate),
		string(rbac.PermissionOutboundWaveGenerate),
		string(rbac.PermissionOutboundWaveOptimize),
		string(rbac.PermissionOutboundWavePlan),
		string(rbac.PermissionOutboundWaveRelease),
		string(rbac.PermissionOutboundWaveCancel),
		string(rbac.PermissionOutboundWaveSupervisorCancel),
		string(rbac.PermissionOutboundShortPick),
		string(rbac.PermissionOutboundReplenishmentGenerate),
		string(rbac.PermissionOutboundPick),
		string(rbac.PermissionOutboundPack),
		string(rbac.PermissionOutboundDispatch),
		string(rbac.PermissionOutboundVAS),
		string(rbac.PermissionOutboundVASWaive),
		string(rbac.PermissionOutboundApprove),
	}
}

func outboundReadOnlyPermissionSet() []string {
	return []string{
		string(rbac.PermissionOutboundView),
	}
}

func outboundOperationalPermissionSet() []string {
	return []string{
		string(rbac.PermissionOutboundView),
		string(rbac.PermissionOutboundPick),
		string(rbac.PermissionOutboundPack),
		string(rbac.PermissionOutboundDispatch),
	}
}

func customerPortalAdminPermissionSet() []string {
	perms := customerPortalUserPermissionSet()
	return append(perms, string(rbac.PermissionCustomerPortalAdmin))
}

func customerPortalUserPermissionSet() []string {
	return []string{
		string(rbac.PermissionCustomerPortalAccess),
		string(rbac.PermissionCustomerDashboardView),
		string(rbac.PermissionCustomerOrderView),
		string(rbac.PermissionCustomerShipmentView),
		string(rbac.PermissionCustomerInventoryView),
		string(rbac.PermissionCustomerInvoiceView),
		string(rbac.PermissionCustomerRMAView),
		string(rbac.PermissionCustomerRMACreate),
		string(rbac.PermissionCustomerDocumentDownload),
		string(rbac.PermissionCustomerAlertView),
		string(rbac.PermissionCustomerAnalyticsView),
	}
}

func supplierPortalAdminPermissionSet() []string {
	perms := supplierPortalUserPermissionSet()
	return append(perms, string(rbac.PermissionSupplierPortalAdmin))
}

func supplierPortalUserPermissionSet() []string {
	return []string{
		string(rbac.PermissionSupplierPortalAccess),
		string(rbac.PermissionSupplierDashboardView),
		string(rbac.PermissionSupplierPurchaseOrderView),
		string(rbac.PermissionSupplierASNView),
		string(rbac.PermissionSupplierASNCreate),
		string(rbac.PermissionSupplierASNUpdate),
		string(rbac.PermissionSupplierASNSubmit),
		string(rbac.PermissionSupplierReceivingView),
		string(rbac.PermissionSupplierReturnView),
		string(rbac.PermissionSupplierDocumentDownload),
		string(rbac.PermissionSupplierPerformanceView),
		string(rbac.PermissionSupplierAlertView),
	}
}

func seedUsers(db *gorm.DB, data *seededData) error {
	hash, err := security.HashPassword(defaultSeedPassword)
	if err != nil {
		return err
	}

	for tenantCode, tenant := range data.Tenants {
		if tenantCode == "PLATFORM" {
			user, err := seedUser(db, tenant.ID, "superadmin", "superadmin@wms.local", "Budi Santoso", hash, true, data.Roles[tenantCode]["SUPER_ADMIN"].ID)
			if err != nil {
				return err
			}
			data.Users["superadmin"] = user
			if err := seedTenantMembership(db, tenant.ID, user.ID); err != nil {
				return err
			}
			continue
		}

		roleUsers := []struct {
			username string
			email    string
			name     string
			roleCode string
			whCode   string
			access   int16
		}{
			{fmt.Sprintf("%s_admin_tenant", tenantCode), fmt.Sprintf("admin.tenant@%s.wms.local", tenantCode), userNames(tenantCode)[0], "ADMIN_TENANT", "", 0},
			{fmt.Sprintf("%s_manager_tenant", tenantCode), fmt.Sprintf("manager.tenant@%s.wms.local", tenantCode), userNames(tenantCode)[1], "MANAGER_TENANT", "", 0},
			{fmt.Sprintf("%s_admin_wh", tenantCode), fmt.Sprintf("admin.wh@%s.wms.local", tenantCode), userNames(tenantCode)[2], "ADMIN_WAREHOUSE", firstWarehouseCode(data, tenantCode), 3},
			{fmt.Sprintf("%s_spv_wh", tenantCode), fmt.Sprintf("spv.wh@%s.wms.local", tenantCode), userNames(tenantCode)[3], "MANAGER_WAREHOUSE", firstWarehouseCode(data, tenantCode), 2},
			{fmt.Sprintf("%s_operator_wh", tenantCode), fmt.Sprintf("operator.wh@%s.wms.local", tenantCode), userNames(tenantCode)[4], "OPERATIONAL_WAREHOUSE", firstWarehouseCode(data, tenantCode), 1},
			{fmt.Sprintf("%s_finance_admin", tenantCode), fmt.Sprintf("finance.admin@%s.wms.local", tenantCode), billingUserNames(tenantCode)[0], "FINANCE_ADMIN", "", 0},
			{fmt.Sprintf("%s_ar_staff", tenantCode), fmt.Sprintf("ar.staff@%s.wms.local", tenantCode), billingUserNames(tenantCode)[1], "AR_STAFF", "", 0},
			{fmt.Sprintf("%s_ap_staff", tenantCode), fmt.Sprintf("ap.staff@%s.wms.local", tenantCode), billingUserNames(tenantCode)[2], "AP_STAFF", "", 0},
			{fmt.Sprintf("%s_sales_admin", tenantCode), fmt.Sprintf("sales.admin@%s.wms.local", tenantCode), orderUserNames(tenantCode)[0], "SALES_ADMIN", firstWarehouseCode(data, tenantCode), 3},
			{fmt.Sprintf("%s_sales_user", tenantCode), fmt.Sprintf("sales.user@%s.wms.local", tenantCode), orderUserNames(tenantCode)[1], "SALES_USER", firstWarehouseCode(data, tenantCode), 1},
			{fmt.Sprintf("%s_procurement_admin", tenantCode), fmt.Sprintf("procurement.admin@%s.wms.local", tenantCode), orderUserNames(tenantCode)[2], "PROCUREMENT_ADMIN", firstWarehouseCode(data, tenantCode), 3},
			{fmt.Sprintf("%s_procurement_user", tenantCode), fmt.Sprintf("procurement.user@%s.wms.local", tenantCode), orderUserNames(tenantCode)[3], "PROCUREMENT_USER", firstWarehouseCode(data, tenantCode), 1},
		}

		for _, row := range roleUsers {
			user, err := seedUser(db, tenant.ID, row.username, row.email, row.name, hash, false, data.Roles[tenantCode][row.roleCode].ID)
			if err != nil {
				return err
			}
			data.Users[row.username] = user
			if err := seedTenantMembership(db, tenant.ID, user.ID); err != nil {
				return err
			}
			if row.whCode != "" {
				warehouse := data.Warehouses[tenantCode][row.whCode]
				if err := seedWarehouseAccess(db, tenant.ID, user.ID, warehouse.ID, row.access); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func userNames(tenantCode string) []string {
	names := map[string][]string{
		"FROZEN":   {"Andi Saputra", "Rina Wulandari", "Dedi Kurniawan", "Siti Rahmawati", "Agus Prasetyo"},
		"STEEL":    {"Hendra Wijaya", "Maya Kartika", "Fajar Nugroho", "Lukman Hakim", "Yusuf Maulana"},
		"INDOFOOD": {"Teguh Pramono", "Dian Puspita", "Arief Hidayat", "Novi Lestari", "Rizky Ramadhan"},
		"UNILEVER": {"Ratna Sari", "Bambang Setiawan", "Yoga Permana", "Fitri Handayani", "Ilham Akbar"},
		"KALBE":    {"Nadia Maharani", "Eko Susanto", "Bayu Laksono", "Wulan Anggraini", "Reza Fahlevi"},
		"GGRM":     {"Slamet Riyadi", "Ayu Wibowo", "Joko Purnomo", "Nanik Herawati", "Bagus Santoso"},
	}
	if v, ok := names[tenantCode]; ok {
		return v
	}
	return []string{"Admin Tenant", "Manager Tenant", "Admin Gudang", "SPV Gudang", "Operator Gudang"}
}

func billingUserNames(tenantCode string) []string {
	names := map[string][]string{
		"FROZEN":   {"Lestari Finance", "Mira AR", "Rafi AP"},
		"STEEL":    {"Satria Finance", "Nanda AR", "Putra AP"},
		"INDOFOOD": {"Melati Finance", "Tari AR", "Rangga AP"},
		"UNILEVER": {"Citra Finance", "Vina AR", "Aditya AP"},
		"KALBE":    {"Damar Finance", "Intan AR", "Galih AP"},
		"GGRM":     {"Surya Finance", "Dewi AR", "Bima AP"},
	}
	if v, ok := names[tenantCode]; ok {
		return v
	}
	return []string{"Finance Admin", "AR Staff", "AP Staff"}
}

func orderUserNames(tenantCode string) []string {
	names := map[string][]string{
		"FROZEN":   {"Nadia Sales Admin", "Dimas Sales User", "Putri Procurement Admin", "Reno Procurement User"},
		"STEEL":    {"Surya Sales Admin", "Adit Sales User", "Mega Procurement Admin", "Tama Procurement User"},
		"INDOFOOD": {"Kirana Sales Admin", "Bimo Sales User", "Salsa Procurement Admin", "Raka Procurement User"},
		"UNILEVER": {"Vera Sales Admin", "Dion Sales User", "Nina Procurement Admin", "Farhan Procurement User"},
		"KALBE":    {"Tasya Sales Admin", "Iqbal Sales User", "Melly Procurement Admin", "Yoga Procurement User"},
		"GGRM":     {"Ratri Sales Admin", "Dika Sales User", "Seno Procurement Admin", "Ira Procurement User"},
	}
	if v, ok := names[tenantCode]; ok {
		return v
	}
	return []string{"Sales Admin", "Sales User", "Procurement Admin", "Procurement User"}
}

func seedUser(db *gorm.DB, tenantID uuid.UUID, username, email, fullName, passwordHash string, isSuper bool, roleID uuid.UUID) (*iam_domain.User, error) {
	user := iam_domain.User{
		TenantID:     tenantID,
		Username:     username,
		Email:        email,
		FullName:     fullName,
		UserStatus:   iam_domain.UserStatusActive,
		IsSuperAdmin: isSuper,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if err := db.Omit("ID").Where("tenant_id = ? AND username = ?", tenantID, username).
		Assign(iam_domain.User{Email: email, FullName: fullName, UserStatus: iam_domain.UserStatusActive, IsSuperAdmin: isSuper, UpdatedAt: time.Now().UTC()}).
		FirstOrCreate(&user).Error; err != nil {
		return nil, err
	}
	if err := db.Where("tenant_id = ? AND username = ?", tenantID, username).First(&user).Error; err != nil {
		return nil, err
	}

	credential := iam_domain.Credential{UserID: user.ID, PasswordHash: passwordHash, PasswordChangedAt: ptrTime(time.Now().UTC())}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"password_hash", "password_changed_at", "failed_login_attempts", "locked_until"}),
	}).Create(&credential).Error; err != nil {
		return nil, err
	}

	profile := iam_domain.UserProfile{UserID: user.ID, Timezone: "Asia/Jakarta", Locale: "en-US"}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"timezone", "locale"}),
	}).Create(&profile).Error; err != nil {
		return nil, err
	}

	userRole := iam_domain.UserRole{UserID: user.ID, RoleID: roleID}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&userRole).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

func seedTenantMembership(db *gorm.DB, tenantID, userID uuid.UUID) error {
	row := iam_domain.TenantUser{TenantID: tenantID, UserID: userID}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
}

func seedWarehouseAccess(db *gorm.DB, tenantID, userID, warehouseID uuid.UUID, accessLevel int16) error {
	var existing iam_domain.WarehouseAccess
	err := db.Where("user_id = ? AND tenant_id = ?", userID, tenantID).First(&existing).Error
	if err == nil {
		return db.Model(&iam_domain.WarehouseAccess{}).
			Where("user_id = ? AND tenant_id = ?", userID, tenantID).
			Updates(map[string]any{
				"warehouse_id": warehouseID,
				"access_level": accessLevel,
			}).Error
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	row := iam_domain.WarehouseAccess{
		UserID:      userID,
		TenantID:    tenantID,
		WarehouseID: warehouseID,
		AccessLevel: accessLevel,
	}
	return db.Create(&row).Error
}

func firstWarehouseCode(data *seededData, tenantCode string) string {
	for code := range data.Warehouses[tenantCode] {
		return code
	}
	return ""
}

func seedOMSDemoData(data *seededData) error {
	db := dbManager.Core()

	frozen := data.Tenants["FROZEN"]
	indofood := data.Tenants["INDOFOOD"]
	if frozen == nil || indofood == nil {
		return nil
	}

	frozenWH := data.Warehouses["FROZEN"]["WH-FROZEN-JKT"]
	indoWH := data.Warehouses["INDOFOOD"]["WH-INDO-CBT"]
	if frozenWH == nil || indoWH == nil {
		return nil
	}

	chicken, err := findProduct(db, frozen.ID, "FRZ-AYAM-UTUH-001")
	if err != nil {
		return err
	}
	beef, err := findProduct(db, frozen.ID, "FRZ-DAGING-SAPI-001")
	if err != nil {
		return err
	}
	indoChicken, err := findProduct(db, indofood.ID, "FRZ-AYAM-UTUH-001")
	if err != nil {
		return err
	}
	frozenCustomer, err := findCustomer(db, frozen.ID, "CUST-FROZEN-01")
	if err != nil {
		return err
	}
	frozenIntercoSupplier, err := findSupplier(db, frozen.ID, "INT-INDOFOOD")
	if err != nil {
		return err
	}
	indoIntercoCustomer, err := findCustomer(db, indofood.ID, "INT-FROZEN")
	if err != nil {
		return err
	}

	if err := seedDemoStock(db, frozen.ID, frozenWH.ID, chicken.ID, "A1-R1-L1", "FRZ-CHKN-B2405", 120, ptrDate(time.Now().UTC().AddDate(0, 4, 0))); err != nil {
		return err
	}
	if err := seedDemoStock(db, frozen.ID, frozenWH.ID, beef.ID, "A1-R1-L2", "FRZ-BEEF-B2405", 15, ptrDate(time.Now().UTC().AddDate(0, 3, 0))); err != nil {
		return err
	}
	if err := seedDemoStock(db, frozen.ID, frozenWH.ID, chicken.ID, "RSV-A1-01", "FRZ-CHKN-RSV", 180, ptrDate(time.Now().UTC().AddDate(0, 4, 0))); err != nil {
		return err
	}
	if err := seedDemoStock(db, frozen.ID, frozenWH.ID, chicken.ID, "PCK-A1-01", "FRZ-CHKN-PCK", 4, ptrDate(time.Now().UTC().AddDate(0, 4, 0))); err != nil {
		return err
	}
	if err := seedDemoReplenishmentPolicy(db, frozen.ID, frozenWH.ID, chicken.ID, "RSV-A1-01", "PCK-A1-01"); err != nil {
		return err
	}
	if err := seedDemoCycleCount(db, frozen.ID, frozenWH.ID, chicken.ID, "PCK-A1-01"); err != nil {
		return err
	}
	if err := seedDemoLaborStandards(db, frozen.ID, frozenWH.ID); err != nil {
		return err
	}
	if err := seedDemoStock(db, indofood.ID, indoWH.ID, indoChicken.ID, "IND-A1-R1", "IND-CHKN-B2405", 250, ptrDate(time.Now().UTC().AddDate(0, 5, 0))); err != nil {
		return err
	}
	if err := seedDemoLPN(db, frozen.ID, frozenWH.ID, chicken.ID, beef.ID); err != nil {
		return err
	}

	allocOrder, err := seedDemoSalesOrder(db, demoSalesOrderSeed{
		tenantID:      frozen.ID,
		warehouseID:   frozenWH.ID,
		orderNo:       "SO-DEMO-FROZEN-ALLOC",
		customer:      frozenCustomer,
		status:        oms_domain.OrderStatusApproved,
		approval:      oms_domain.ApprovalStatusApproved,
		priority:      oms_domain.PriorityHigh,
		slaHours:      24,
		deliveryLabel: "Alfamart DC Cakung",
		lines: []demoSalesLineSeed{
			{product: chicken, qty: 80, price: 42000, status: oms_domain.LineStatusOpen},
			{product: beef, qty: 30, price: 68000, status: oms_domain.LineStatusOpen},
		},
		remarks: "Demo approved order for soft allocation and partial backorder testing",
	})
	if err != nil {
		return err
	}

	holdOrder, err := seedDemoSalesOrder(db, demoSalesOrderSeed{
		tenantID:      frozen.ID,
		warehouseID:   frozenWH.ID,
		orderNo:       "SO-DEMO-FROZEN-HOLD",
		customer:      frozenCustomer,
		status:        oms_domain.OrderStatusOnHold,
		approval:      oms_domain.ApprovalStatusPending,
		priority:      oms_domain.PriorityUrgent,
		slaHours:      12,
		deliveryLabel: "Manual review customer",
		lines: []demoSalesLineSeed{
			{product: chicken, qty: 25, price: 42000, status: oms_domain.LineStatusOnHold},
		},
		remarks: "Demo credit hold order; allocation must be blocked until released",
	})
	if err != nil {
		return err
	}
	if err := seedActiveHold(db, frozen.ID, holdOrder.ID, oms_domain.HoldTypeCredit, oms_domain.OrderStatusSubmitted, "Customer credit limit exceeded in demo scenario"); err != nil {
		return err
	}

	po, err := seedDemoPurchaseOrder(db, demoPurchaseOrderSeed{
		tenantID:    frozen.ID,
		warehouseID: frozenWH.ID,
		poNo:        "PO-DEMO-FROZEN-INTERCO",
		supplier:    frozenIntercoSupplier,
		status:      oms_domain.POStatusApproved,
		approval:    oms_domain.ApprovalStatusApproved,
		lines: []demoPurchaseLineSeed{
			{product: chicken, qty: 60, status: oms_domain.LineStatusOpen},
		},
	})
	if err != nil {
		return err
	}

	intercoOrder, err := seedDemoSalesOrder(db, demoSalesOrderSeed{
		tenantID:           indofood.ID,
		warehouseID:        indoWH.ID,
		orderNo:            "SO-DEMO-INDO-INTERCO",
		customer:           indoIntercoCustomer,
		status:             oms_domain.OrderStatusSubmitted,
		approval:           oms_domain.ApprovalStatusPending,
		priority:           oms_domain.PriorityHigh,
		slaHours:           48,
		deliveryLabel:      "Buyer tenant inbound dock",
		sourceDocumentType: "PURCHASE_ORDER",
		sourceDocumentID:   &po.ID,
		sourceDocumentNo:   po.PONo,
		linkedDocumentType: "PURCHASE_ORDER",
		linkedDocumentID:   &po.ID,
		linkedDocumentNo:   po.PONo,
		intercompany:       true,
		buyingTenantID:     &frozen.ID,
		sellingTenantID:    &indofood.ID,
		lines: []demoSalesLineSeed{
			{product: indoChicken, qty: 60, price: 40500, status: oms_domain.LineStatusOpen},
		},
		remarks: "Demo seller-side intercompany SO linked to buyer PO",
	})
	if err != nil {
		return err
	}
	if err := linkDemoIntercompanyPO(db, frozen.ID, po.ID, intercoOrder.ID, intercoOrder.OrderNo, indofood.ID); err != nil {
		return err
	}
	if err := seedDemoBillingRules(db, data); err != nil {
		return err
	}

	return seedOrderSummary(db, allocOrder)
}

func seedDemoBillingRules(db *gorm.DB, data *seededData) error {
	effectiveFrom := time.Now().UTC().AddDate(0, 0, -1)
	for tenantCode, tenant := range data.Tenants {
		if tenant == nil || tenantCode == "PLATFORM" {
			continue
		}
		taxRules := []oms_domain.TaxRule{
			{
				TenantID:      tenant.ID,
				RuleCode:      "PPN-11",
				RuleName:      "PPN 11%",
				TaxType:       "VAT",
				Rate:          11,
				Priority:      100,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
			{
				TenantID:      tenant.ID,
				RuleCode:      "PPN-12",
				RuleName:      "PPN 12%",
				TaxType:       "VAT",
				Rate:          12,
				Priority:      110,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
			{
				TenantID:      tenant.ID,
				RuleCode:      "TAX-EXEMPT-DEMO",
				RuleName:      "Demo Tax Exempt Customer",
				TaxType:       "VAT",
				Rate:          0,
				IsTaxExempt:   true,
				CustomerCode:  "CUST-TAX-EXEMPT",
				Priority:      10,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
		}
		for _, rule := range taxRules {
			if err := db.Omit("ID").Where("tenant_id = ? AND rule_code = ?", rule.TenantID, rule.RuleCode).
				Assign(oms_domain.TaxRule{
					RuleName:      rule.RuleName,
					TaxType:       rule.TaxType,
					Rate:          rule.Rate,
					IsTaxExempt:   rule.IsTaxExempt,
					CustomerCode:  rule.CustomerCode,
					ProductCode:   rule.ProductCode,
					CategoryCode:  rule.CategoryCode,
					WarehouseCode: rule.WarehouseCode,
					Priority:      rule.Priority,
					EffectiveFrom: rule.EffectiveFrom,
					EffectiveTo:   rule.EffectiveTo,
					IsActive:      rule.IsActive,
				}).
				FirstOrCreate(&rule).Error; err != nil {
				return err
			}
		}

		discountRules := []oms_domain.DiscountRule{
			{
				TenantID:      tenant.ID,
				RuleCode:      "DISC-CUST-2PCT",
				RuleName:      "Customer Demo 2%",
				DiscountType:  "PERCENT",
				DiscountScope: "CUSTOMER",
				Rate:          2,
				CustomerCode:  "CUST-FROZEN-01",
				Priority:      20,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
			{
				TenantID:      tenant.ID,
				RuleCode:      "DISC-LINE-BULK",
				RuleName:      "Line Bulk 3%",
				DiscountType:  "PERCENT",
				DiscountScope: "LINE",
				Rate:          3,
				MinQty:        ptrFloat64(50),
				Priority:      30,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
			{
				TenantID:      tenant.ID,
				RuleCode:      "DISC-PROMO-DEMO",
				RuleName:      "Demo Promo Amount",
				DiscountType:  "AMOUNT",
				DiscountScope: "PROMO",
				Amount:        25000,
				PromoCode:     "PROMO-DEMO",
				Priority:      40,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
			{
				TenantID:      tenant.ID,
				RuleCode:      "DISC-HEADER-1PCT",
				RuleName:      "Header 1%",
				DiscountType:  "PERCENT",
				DiscountScope: "HEADER",
				Rate:          1,
				MinAmount:     ptrFloat64(1000000),
				Priority:      50,
				EffectiveFrom: effectiveFrom,
				IsActive:      true,
			},
		}
		for _, rule := range discountRules {
			if err := db.Omit("ID").Where("tenant_id = ? AND rule_code = ?", rule.TenantID, rule.RuleCode).
				Assign(oms_domain.DiscountRule{
					RuleName:      rule.RuleName,
					DiscountType:  rule.DiscountType,
					DiscountScope: rule.DiscountScope,
					Rate:          rule.Rate,
					Amount:        rule.Amount,
					MinQty:        rule.MinQty,
					MinAmount:     rule.MinAmount,
					CustomerCode:  rule.CustomerCode,
					ProductCode:   rule.ProductCode,
					CategoryCode:  rule.CategoryCode,
					PromoCode:     rule.PromoCode,
					Priority:      rule.Priority,
					EffectiveFrom: rule.EffectiveFrom,
					EffectiveTo:   rule.EffectiveTo,
					IsActive:      rule.IsActive,
				}).
				FirstOrCreate(&rule).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

type demoSalesLineSeed struct {
	product *master_domain.Product
	qty     float64
	price   float64
	status  oms_domain.LineStatus
}

type demoSalesOrderSeed struct {
	tenantID           uuid.UUID
	warehouseID        uuid.UUID
	orderNo            string
	customer           *master_domain.Customer
	status             oms_domain.OrderStatus
	approval           oms_domain.ApprovalStatus
	priority           oms_domain.PriorityLevel
	slaHours           int
	deliveryLabel      string
	sourceDocumentType string
	sourceDocumentID   *uuid.UUID
	sourceDocumentNo   string
	linkedDocumentType string
	linkedDocumentID   *uuid.UUID
	linkedDocumentNo   string
	intercompany       bool
	buyingTenantID     *uuid.UUID
	sellingTenantID    *uuid.UUID
	lines              []demoSalesLineSeed
	remarks            string
}

func seedDemoSalesOrder(db *gorm.DB, seed demoSalesOrderSeed) (*oms_domain.SalesOrder, error) {
	now := time.Now().UTC()
	sla := now.Add(time.Duration(seed.slaHours) * time.Hour)
	requestedShip := now.AddDate(0, 0, 1)
	delivery, _ := json.Marshal(map[string]any{
		"label":       seed.deliveryLabel,
		"country":     "ID",
		"city":        "Jakarta",
		"postal_code": "13910",
	})
	billing, _ := json.Marshal(map[string]any{
		"label":   seed.customer.CustomerName,
		"country": "ID",
	})

	submittedAt := ptrTime(now.Add(-2 * time.Hour))
	var approvedAt *time.Time
	if seed.approval == oms_domain.ApprovalStatusApproved {
		approvedAt = ptrTime(now.Add(-1 * time.Hour))
	}

	var orderIDRaw string
	if err := db.Raw(`
		INSERT INTO oms.oms_sales_orders (
			tenant_id,
			warehouse_id,
			order_no,
			customer_id,
			customer_code,
			order_status,
			order_date,
			requested_ship_date,
			priority_level,
			delivery_address,
			billing_address,
			sla_deadline,
			source_document_type,
			source_document_id,
			source_document_no,
			linked_document_type,
			linked_document_id,
			linked_document_no,
			intercompany,
			buying_tenant_id,
			selling_tenant_id,
			approval_status,
			submitted_at,
			approved_at,
			created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (tenant_id, order_no) DO UPDATE SET
			warehouse_id = EXCLUDED.warehouse_id,
			customer_id = EXCLUDED.customer_id,
			customer_code = EXCLUDED.customer_code,
			order_status = EXCLUDED.order_status,
			requested_ship_date = EXCLUDED.requested_ship_date,
			priority_level = EXCLUDED.priority_level,
			delivery_address = EXCLUDED.delivery_address,
			billing_address = EXCLUDED.billing_address,
			sla_deadline = EXCLUDED.sla_deadline,
			source_document_type = EXCLUDED.source_document_type,
			source_document_id = EXCLUDED.source_document_id,
			source_document_no = EXCLUDED.source_document_no,
			linked_document_type = EXCLUDED.linked_document_type,
			linked_document_id = EXCLUDED.linked_document_id,
			linked_document_no = EXCLUDED.linked_document_no,
			intercompany = EXCLUDED.intercompany,
			buying_tenant_id = EXCLUDED.buying_tenant_id,
			selling_tenant_id = EXCLUDED.selling_tenant_id,
			approval_status = EXCLUDED.approval_status,
			submitted_at = EXCLUDED.submitted_at,
			approved_at = EXCLUDED.approved_at
		RETURNING id
	`,
		seed.tenantID,
		seed.warehouseID,
		seed.orderNo,
		seed.customer.ID,
		seed.customer.CustomerCode,
		seed.status,
		now,
		requestedShip,
		seed.priority,
		string(delivery),
		string(billing),
		sla,
		seed.sourceDocumentType,
		seed.sourceDocumentID,
		seed.sourceDocumentNo,
		seed.linkedDocumentType,
		seed.linkedDocumentID,
		seed.linkedDocumentNo,
		seed.intercompany,
		seed.buyingTenantID,
		seed.sellingTenantID,
		seed.approval,
		submittedAt,
		approvedAt,
		now,
	).Scan(&orderIDRaw).Error; err != nil {
		return nil, fmt.Errorf("upsert sales order %s: %w", seed.orderNo, err)
	}
	orderID, err := uuid.Parse(orderIDRaw)
	if err != nil {
		return nil, fmt.Errorf("parse sales order id for %s: %w", seed.orderNo, err)
	}
	order := oms_domain.SalesOrder{
		ID:       orderID,
		TenantID: seed.tenantID,
		OrderNo:  seed.orderNo,
	}

	for i, line := range seed.lines {
		snapshot, _ := json.Marshal(map[string]any{
			"sku_code": line.product.SKUCode,
			"sku_name": line.product.SKUName,
			"uom":      line.product.UOM,
		})
		lineNo := i + 1
		if err := db.Exec(`
			WITH updated AS (
				UPDATE oms.oms_sales_order_details
				SET product_id = ?,
					ordered_qty = ?,
					allocated_qty = 0,
					shipped_qty = 0,
					backorder_qty = 0,
					line_status = ?,
					product_snapshot = ?::jsonb,
					unit_price = ?
				WHERE tenant_id = ?
					AND sales_order_id = ?
					AND line_no = ?
				RETURNING id
			)
			INSERT INTO oms.oms_sales_order_details (
				tenant_id,
				sales_order_id,
				line_no,
				product_id,
				ordered_qty,
				allocated_qty,
				shipped_qty,
				backorder_qty,
				line_status,
				product_snapshot,
				unit_price
			)
			SELECT ?, ?, ?, ?, ?, 0, 0, 0, ?, ?::jsonb, ?
			WHERE NOT EXISTS (SELECT 1 FROM updated)
		`,
			line.product.ID,
			line.qty,
			line.status,
			string(snapshot),
			line.price,
			seed.tenantID,
			order.ID,
			lineNo,
			seed.tenantID,
			order.ID,
			lineNo,
			line.product.ID,
			line.qty,
			line.status,
			string(snapshot),
			line.price,
		).Error; err != nil {
			return nil, fmt.Errorf("upsert sales order line %s/%d: %w", seed.orderNo, lineNo, err)
		}
	}

	return &order, seedStatusHistory(db, seed.tenantID, order.ID, nil, seed.status, seed.remarks)
}

type demoPurchaseLineSeed struct {
	product *master_domain.Product
	qty     float64
	status  oms_domain.LineStatus
}

type demoPurchaseOrderSeed struct {
	tenantID    uuid.UUID
	warehouseID uuid.UUID
	poNo        string
	supplier    *master_domain.Supplier
	status      oms_domain.POStatus
	approval    oms_domain.ApprovalStatus
	lines       []demoPurchaseLineSeed
}

func seedDemoPurchaseOrder(db *gorm.DB, seed demoPurchaseOrderSeed) (*oms_domain.PurchaseOrder, error) {
	now := time.Now().UTC()
	expected := now.AddDate(0, 0, 3)
	submittedAt := ptrTime(now.Add(-2 * time.Hour))
	approvedAt := ptrTime(now.Add(-1 * time.Hour))
	var po oms_domain.PurchaseOrder
	if err := db.Where("tenant_id = ? AND po_no = ?", seed.tenantID, seed.poNo).
		Attrs(oms_domain.PurchaseOrder{
			ID:        uuid.New(),
			TenantID:  seed.tenantID,
			PONo:      seed.poNo,
			OrderDate: now,
		}).
		Assign(oms_domain.PurchaseOrder{
			WarehouseID:         &seed.warehouseID,
			SupplierID:          seed.supplier.ID,
			SupplierCode:        seed.supplier.SupplierCode,
			POStatus:            seed.status,
			ExpectedArrivalDate: &expected,
			Intercompany:        true,
			BuyingTenantID:      &seed.tenantID,
			SellingTenantID:     seed.supplier.InternalTenantID,
			ApprovalStatus:      seed.approval,
			SubmittedAt:         submittedAt,
			ApprovedAt:          approvedAt,
		}).
		FirstOrCreate(&po).Error; err != nil {
		return nil, err
	}

	for i, line := range seed.lines {
		lineNo := i + 1
		var detail oms_domain.PurchaseOrderDetail
		if err := db.Where("tenant_id = ? AND purchase_order_id = ? AND line_no = ?", seed.tenantID, po.ID, lineNo).
			Attrs(oms_domain.PurchaseOrderDetail{
				ID:              uuid.New(),
				TenantID:        seed.tenantID,
				PurchaseOrderID: po.ID,
				LineNo:          lineNo,
			}).
			Assign(oms_domain.PurchaseOrderDetail{ProductID: line.product.ID, OrderedQty: line.qty, ReceivedQty: 0, LineStatus: line.status}).
			FirstOrCreate(&detail).Error; err != nil {
			return nil, err
		}
	}

	return &po, nil
}

func seedDemoStock(db *gorm.DB, tenantID, warehouseID, productID uuid.UUID, binCode, batchNo string, qty float64, expiry *time.Time) error {
	var bin shared_domain.BinLocation
	if err := db.Where("tenant_id = ? AND warehouse_id = ? AND bin_code = ?", tenantID, warehouseID, binCode).First(&bin).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	if err := db.Exec(`
		INSERT INTO inventory.inv_inventory_balance (
			tenant_id,
			warehouse_id,
			product_id,
			bin_location_id,
			inventory_status,
			batch_no,
			serial_no,
			qty_on_hand,
			qty_allocated,
			qty_available,
			expiry_date,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, '', ?, 0, ?, ?, ?)
		ON CONFLICT (
			tenant_id,
			warehouse_id,
			product_id,
			bin_location_id,
			inventory_status,
			batch_no,
			serial_no
		) DO UPDATE SET
			qty_on_hand = EXCLUDED.qty_on_hand,
			qty_allocated = EXCLUDED.qty_allocated,
			qty_available = EXCLUDED.qty_available,
			expiry_date = EXCLUDED.expiry_date,
			updated_at = EXCLUDED.updated_at
	`,
		tenantID,
		warehouseID,
		productID,
		bin.ID,
		int16(inventory_domain.InventoryStatusAvailable),
		batchNo,
		qty,
		qty,
		expiry,
		now,
	).Error; err != nil {
		return fmt.Errorf("upsert demo stock %s/%s: %w", binCode, batchNo, err)
	}

	summary := projection_domain.StockSummary{
		TenantID:     tenantID,
		WarehouseID:  warehouseID,
		ProductID:    productID,
		QtyOnHand:    qty,
		QtyAvailable: qty,
		QtyAllocated: 0,
		UpdatedAt:    now,
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "product_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"qty_on_hand", "qty_available", "qty_allocated", "updated_at"}),
	}).Create(&summary).Error
}

func seedDemoReplenishmentPolicy(db *gorm.DB, tenantID, warehouseID, productID uuid.UUID, sourceBinCode, targetBinCode string) error {
	var sourceBin, targetBin shared_domain.BinLocation
	if err := db.Where("tenant_id = ? AND warehouse_id = ? AND bin_code = ?", tenantID, warehouseID, sourceBinCode).First(&sourceBin).Error; err != nil {
		return err
	}
	if err := db.Where("tenant_id = ? AND warehouse_id = ? AND bin_code = ?", tenantID, warehouseID, targetBinCode).First(&targetBin).Error; err != nil {
		return err
	}
	policy := wms_domain.ReplenishmentPolicy{
		TenantID: tenantID, WarehouseID: warehouseID, ProductID: productID,
		SourceBinID: sourceBin.ID, TargetBinID: targetBin.ID,
		MinQty: 12, MaxQty: 48, BasePriority: 10, AllowPartial: true, IsActive: true,
	}
	return db.Omit("ID").Where("tenant_id = ? AND warehouse_id = ? AND product_id = ? AND target_bin_id = ?", tenantID, warehouseID, productID, targetBin.ID).
		Assign(wms_domain.ReplenishmentPolicy{SourceBinID: sourceBin.ID, MinQty: 12, MaxQty: 48, BasePriority: 10, AllowPartial: true, IsActive: true, UpdatedAt: time.Now().UTC()}).
		FirstOrCreate(&policy).Error
}

func seedDemoCycleCount(db *gorm.DB, tenantID, warehouseID, productID uuid.UUID, binCode string) error {
	var bin shared_domain.BinLocation
	if err := db.Where("tenant_id = ? AND warehouse_id = ? AND bin_code = ?", tenantID, warehouseID, binCode).First(&bin).Error; err != nil {
		return err
	}
	scheduled := time.Now().UTC().Truncate(24 * time.Hour)
	nextDue := scheduled.AddDate(0, 0, 30)
	now := time.Now().UTC()
	var countIDRaw string
	if err := db.Raw(`
		INSERT INTO inventory.inv_cycle_counts (
			tenant_id,
			warehouse_id,
			cycle_count_no,
			count_status,
			count_type,
			abc_class,
			frequency_days,
			next_count_due,
			blind_count,
			variance_tolerance,
			scheduled_date,
			created_at,
			updated_at
		) VALUES (?, ?, ?, ?, 'CYCLE', 'A', 30, ?, TRUE, 0, ?, ?, ?)
		ON CONFLICT (tenant_id, cycle_count_no) DO UPDATE SET
			warehouse_id = EXCLUDED.warehouse_id,
			count_status = EXCLUDED.count_status,
			abc_class = EXCLUDED.abc_class,
			frequency_days = EXCLUDED.frequency_days,
			next_count_due = EXCLUDED.next_count_due,
			blind_count = EXCLUDED.blind_count,
			scheduled_date = EXCLUDED.scheduled_date,
			updated_at = EXCLUDED.updated_at
		RETURNING id
	`,
		tenantID,
		warehouseID,
		"CC-DEMO-BLIND-001",
		int16(inventory_domain.CycleCountStatusPlanned),
		nextDue,
		scheduled,
		now,
		now,
	).Scan(&countIDRaw).Error; err != nil {
		return fmt.Errorf("upsert demo cycle count: %w", err)
	}
	countID, err := uuid.Parse(countIDRaw)
	if err != nil {
		return fmt.Errorf("parse demo cycle count id: %w", err)
	}
	return db.Exec(`
		WITH updated AS (
			UPDATE inventory.inv_cycle_count_details
			SET serial_no = '',
				inventory_status = ?,
				expected_qty = 4,
				count_sequence = 1
			WHERE tenant_id = ?
				AND cycle_count_id = ?
				AND product_id = ?
				AND bin_location_id = ?
				AND batch_no = ?
			RETURNING id
		)
		INSERT INTO inventory.inv_cycle_count_details (
			tenant_id,
			cycle_count_id,
			product_id,
			bin_location_id,
			batch_no,
			serial_no,
			inventory_status,
			expected_qty,
			count_sequence
		)
		SELECT ?, ?, ?, ?, ?, '', ?, 4, 1
		WHERE NOT EXISTS (SELECT 1 FROM updated)
	`,
		int16(inventory_domain.InventoryStatusAvailable),
		tenantID,
		countID,
		productID,
		bin.ID,
		"FRZ-CHKN-PCK",
		tenantID,
		countID,
		productID,
		bin.ID,
		"FRZ-CHKN-PCK",
		int16(inventory_domain.InventoryStatusAvailable),
	).Error
}

func seedDemoLaborStandards(db *gorm.DB, tenantID, warehouseID uuid.UUID) error {
	now := time.Now().UTC()
	rows := []task_domain.LaborStandard{
		{ID: uuid.New(), TenantID: tenantID, WarehouseID: warehouseID, TaskType: task_domain.TaskTypePicking, StandardSeconds: 240, TravelSeconds: 45, EffectiveFrom: now, IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), TenantID: tenantID, WarehouseID: warehouseID, TaskType: task_domain.TaskTypePutaway, StandardSeconds: 300, TravelSeconds: 60, EffectiveFrom: now, IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), TenantID: tenantID, WarehouseID: warehouseID, TaskType: task_domain.TaskTypeReplenishment, StandardSeconds: 420, TravelSeconds: 90, EffectiveFrom: now, IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), TenantID: tenantID, WarehouseID: warehouseID, TaskType: task_domain.TaskTypeCycleCount, StandardSeconds: 180, TravelSeconds: 30, EffectiveFrom: now, IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: uuid.New(), TenantID: tenantID, WarehouseID: warehouseID, TaskType: task_domain.TaskTypePacking, StandardSeconds: 210, TravelSeconds: 15, EffectiveFrom: now, IsActive: true, CreatedAt: now, UpdatedAt: now},
	}
	for i := range rows {
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "warehouse_id"}, {Name: "task_type"}, {Name: "effective_from"}},
			DoUpdates: clause.AssignmentColumns([]string{"standard_seconds", "travel_seconds", "is_active", "updated_at"}),
		}).Create(&rows[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDemoLPN(db *gorm.DB, tenantID, warehouseID, productID, mixedProductID uuid.UUID) error {
	now := time.Now().UTC()
	upsertHU := func(lpnCode string, huType wms_domain.HUType, parentID *uuid.UUID) (uuid.UUID, error) {
		var huIDRaw string
		if err := db.Raw(`
			INSERT INTO wms.wms_handling_units (
				tenant_id,
				warehouse_id,
				hu_no,
				lpn_code,
				hu_type,
				status,
				parent_hu_id,
				created_at,
				updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (tenant_id, lpn_code) DO UPDATE SET
				warehouse_id = EXCLUDED.warehouse_id,
				hu_no = EXCLUDED.hu_no,
				hu_type = EXCLUDED.hu_type,
				status = EXCLUDED.status,
				parent_hu_id = EXCLUDED.parent_hu_id,
				updated_at = EXCLUDED.updated_at
			RETURNING id
		`,
			tenantID,
			warehouseID,
			lpnCode,
			lpnCode,
			int16(huType),
			int16(wms_domain.HUStatusAvailable),
			parentID,
			now,
			now,
		).Scan(&huIDRaw).Error; err != nil {
			return uuid.Nil, err
		}
		huID, err := uuid.Parse(huIDRaw)
		if err != nil {
			return uuid.Nil, err
		}
		return huID, nil
	}

	palletID, err := upsertHU("LPN-PAL-DEMO-001", wms_domain.HUTypePallet, nil)
	if err != nil {
		return fmt.Errorf("upsert pallet LPN: %w", err)
	}
	cartonID, err := upsertHU("LPN-CTN-DEMO-001", wms_domain.HUTypeCarton, &palletID)
	if err != nil {
		return fmt.Errorf("upsert carton LPN: %w", err)
	}
	innerPackID, err := upsertHU("LPN-IPK-DEMO-001", wms_domain.HUTypeInnerPack, &cartonID)
	if err != nil {
		return fmt.Errorf("upsert inner-pack LPN: %w", err)
	}

	content := wms_domain.HUContent{
		ID: uuid.New(), TenantID: tenantID, HUID: cartonID, ProductID: productID,
		Qty: 2, CreatedAt: now,
	}
	if err := db.Where("tenant_id = ? AND hu_id = ? AND product_id = ?", tenantID, cartonID, productID).
		Assign(wms_domain.HUContent{Qty: content.Qty}).
		FirstOrCreate(&content).Error; err != nil {
		return err
	}

	for _, item := range []struct {
		productID uuid.UUID
		qty       float64
	}{
		{productID, 8},
		{mixedProductID, 4},
	} {
		innerContent := wms_domain.HUContent{
			ID: uuid.New(), TenantID: tenantID, HUID: innerPackID, ProductID: item.productID,
			Qty: item.qty, CreatedAt: now,
		}
		if err := db.Where("tenant_id = ? AND hu_id = ? AND product_id = ?", tenantID, innerPackID, item.productID).
			Assign(wms_domain.HUContent{Qty: item.qty}).
			FirstOrCreate(&innerContent).Error; err != nil {
			return err
		}
	}

	for _, huID := range []uuid.UUID{palletID, cartonID, innerPackID} {
		if err := db.Exec(`
			INSERT INTO wms.wms_hu_events (
				tenant_id,
				warehouse_id,
				hu_id,
				event_type,
				new_status,
				payload,
				created_at
			)
			SELECT ?, ?, ?, ?, ?, ?::jsonb, ?
			WHERE NOT EXISTS (
				SELECT 1
				FROM wms.wms_hu_events
				WHERE tenant_id = ?
					AND hu_id = ?
					AND event_type = ?
			)
		`,
			tenantID,
			warehouseID,
			huID,
			"SEEDED_AVAILABLE",
			int16(wms_domain.HUStatusAvailable),
			`{"source":"master_data_seeder"}`,
			now,
			tenantID,
			huID,
			"SEEDED_AVAILABLE",
		).Error; err != nil {
			return err
		}
	}
	return nil
}

func statusPointer(value wms_domain.HUStatus) *wms_domain.HUStatus { return &value }

func seedActiveHold(db *gorm.DB, tenantID, orderID uuid.UUID, holdType oms_domain.HoldType, previousStatus oms_domain.OrderStatus, reason string) error {
	prev := int16(previousStatus)
	hold := oms_domain.OrderHold{
		TenantID:       tenantID,
		SalesOrderID:   orderID,
		HoldType:       holdType,
		HoldReason:     reason,
		PreviousStatus: &prev,
	}
	return db.Omit("ID").Where("tenant_id = ? AND sales_order_id = ? AND released_at IS NULL", tenantID, orderID).
		Assign(oms_domain.OrderHold{HoldType: holdType, HoldReason: reason, PreviousStatus: &prev}).
		FirstOrCreate(&hold).Error
}

func seedStatusHistory(db *gorm.DB, tenantID, orderID uuid.UUID, oldStatus *oms_domain.OrderStatus, newStatus oms_domain.OrderStatus, remarks string) error {
	var old *int16
	if oldStatus != nil {
		value := int16(*oldStatus)
		old = &value
	}
	history := oms_domain.OrderStatusHistory{
		TenantID:     tenantID,
		SalesOrderID: orderID,
		OldStatus:    old,
		NewStatus:    int16(newStatus),
		Remarks:      remarks,
	}
	return db.Omit("ID").Where("tenant_id = ? AND sales_order_id = ? AND new_status = ? AND remarks = ?", tenantID, orderID, int16(newStatus), remarks).
		Assign(oms_domain.OrderStatusHistory{OldStatus: old, NewStatus: int16(newStatus), Remarks: remarks}).
		FirstOrCreate(&history).Error
}

func seedOrderSummary(db *gorm.DB, order *oms_domain.SalesOrder) error {
	var totals struct {
		Items      int
		TotalQty   float64
		ShippedQty float64
	}
	if err := db.Model(&oms_domain.SalesOrderDetail{}).
		Select("COUNT(*) AS items, COALESCE(SUM(ordered_qty), 0) AS total_qty, COALESCE(SUM(shipped_qty), 0) AS shipped_qty").
		Where("tenant_id = ? AND sales_order_id = ?", order.TenantID, order.ID).
		Scan(&totals).Error; err != nil {
		return err
	}
	summary := projection_domain.OrderSummary{
		TenantID:     order.TenantID,
		SalesOrderID: order.ID,
		TotalItems:   totals.Items,
		TotalQty:     totals.TotalQty,
		ShippedQty:   totals.ShippedQty,
		OrderStatus:  int16(order.OrderStatus),
		UpdatedAt:    time.Now().UTC(),
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "sales_order_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"total_items", "total_qty", "shipped_qty", "order_status", "updated_at"}),
	}).Create(&summary).Error
}

func linkDemoIntercompanyPO(db *gorm.DB, tenantID, poID, soID uuid.UUID, soNo string, sellingTenantID uuid.UUID) error {
	return db.Model(&oms_domain.PurchaseOrder{}).
		Where("tenant_id = ? AND id = ?", tenantID, poID).
		Updates(map[string]any{
			"linked_sales_order_id": soID,
			"linked_document_type":  "SALES_ORDER",
			"linked_document_id":    soID,
			"linked_document_no":    soNo,
			"intercompany":          true,
			"selling_tenant_id":     sellingTenantID,
		}).Error
}

func findProduct(db *gorm.DB, tenantID uuid.UUID, sku string) (*master_domain.Product, error) {
	var row master_domain.Product
	if err := db.Where("tenant_id = ? AND sku_code = ?", tenantID, sku).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func findCustomer(db *gorm.DB, tenantID uuid.UUID, code string) (*master_domain.Customer, error) {
	var row master_domain.Customer
	if err := db.Where("tenant_id = ? AND customer_code = ?", tenantID, code).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func findSupplier(db *gorm.DB, tenantID uuid.UUID, code string) (*master_domain.Supplier, error) {
	var row master_domain.Supplier
	if err := db.Where("tenant_id = ? AND supplier_code = ?", tenantID, code).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func ptrDate(t time.Time) *time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

func ptrFloat64(value float64) *float64 {
	return &value
}

func seedFormMaster(data *seededData) error {
	db := dbManager.Core()

	for tenantCode, tenant := range data.Tenants {
		if tenantCode == "PLATFORM" {
			continue
		}
		tenantID := tenant.ID

		form := form_domain.Form{
			TenantID:       &tenantID,
			IndustryType:   form_domain.IndustryGeneral,
			ProcessType:    form_domain.ProcessInboundQC,
			FormCode:       "QC-INBOUND",
			FormName:       "Pemeriksaan Kualitas Inbound",
			ModuleCode:     "WMS",
			CurrentVersion: 1,
			IsActive:       true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND form_code = ?", tenant.ID, form.FormCode).
			Assign(form_domain.Form{FormName: form.FormName, ModuleCode: form.ModuleCode, IndustryType: form.IndustryType, ProcessType: form.ProcessType, CurrentVersion: 1, IsActive: true}).
			FirstOrCreate(&form).Error; err != nil {
			return err
		}
		if form.ID == uuid.Nil {
			if err := db.Where("tenant_id = ? AND form_code = ?", tenant.ID, form.FormCode).
				First(&form).Error; err != nil {
				return err
			}
		}
		if form.ID == uuid.Nil {
			return fmt.Errorf("form %s for tenant %s was not created", form.FormCode, tenantCode)
		}

		schemaJSON := `{"title":"Pemeriksaan Kualitas Inbound","type":"object"}`
		var versionIDRaw string
		if err := db.Raw(`
			INSERT INTO forms.form_form_versions (
				tenant_id,
				form_id,
				version_no,
				schema_json,
				is_active
			) VALUES (?, ?, ?, ?::jsonb, TRUE)
			ON CONFLICT (form_id, version_no) DO UPDATE SET
				schema_json = EXCLUDED.schema_json,
				is_active = TRUE
			RETURNING id
		`, tenantID, form.ID, 1, schemaJSON).Scan(&versionIDRaw).Error; err != nil {
			return fmt.Errorf("upsert form version for %s/%s: %w", tenantCode, form.FormCode, err)
		}
		versionID, err := uuid.Parse(versionIDRaw)
		if err != nil {
			return fmt.Errorf("parse form version id for %s/%s: %w", tenantCode, form.FormCode, err)
		}
		if versionID == uuid.Nil {
			return fmt.Errorf("form version %d for form %s was not created", 1, form.FormCode)
		}
		if err := db.Model(&form_domain.Form{}).
			Where("id = ?", form.ID).
			Updates(map[string]interface{}{"active_version_id": versionID, "current_version": 1}).Error; err != nil {
			return err
		}

		fields := []struct {
			name  string
			label string
			typ   form_domain.FieldType
			order int
		}{
			{"qc_passed", "Lolos QC", form_domain.FieldTypeBoolean, 1},
			{"temperature", "Suhu", form_domain.FieldTypeTemperature, 2},
			{"notes", "Catatan", form_domain.FieldTypeTextarea, 3},
		}
		for _, field := range fields {
			if err := db.Exec(`
				INSERT INTO forms.form_form_fields (
					tenant_id,
					form_id,
					form_version_id,
					field_key,
					field_name,
					field_label,
					field_type,
					sort_order,
					options,
					validation_rules,
					visibility_rules
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, '[]'::jsonb, '{}'::jsonb, '{}'::jsonb)
				ON CONFLICT (form_version_id, field_key) DO UPDATE SET
					field_name = EXCLUDED.field_name,
					field_label = EXCLUDED.field_label,
					field_type = EXCLUDED.field_type,
					sort_order = EXCLUDED.sort_order,
					options = COALESCE(forms.form_form_fields.options, '[]'::jsonb),
					validation_rules = COALESCE(forms.form_form_fields.validation_rules, '{}'::jsonb),
					visibility_rules = COALESCE(forms.form_form_fields.visibility_rules, '{}'::jsonb),
					updated_at = NOW()
			`,
				tenantID,
				form.ID,
				versionID,
				field.name,
				field.name,
				field.label,
				field.typ,
				field.order,
			).Error; err != nil {
				return fmt.Errorf("upsert form field %s for %s/%s: %w", field.name, tenantCode, form.FormCode, err)
			}
		}
	}

	return nil
}

func seedWorkflowMaster(data *seededData) error {
	db := dbManager.Core()

	for tenantCode, tenant := range data.Tenants {
		if tenantCode == "PLATFORM" {
			continue
		}

		for _, workflow := range wmsExecutionWorkflowCatalog() {
			var workflowIDRaw string
			if err := db.Raw(`
				INSERT INTO workflow_definitions (
					tenant_id,
					workflow_code,
					workflow_name,
					module_code
				)
				VALUES (?, ?, ?, ?)
				ON CONFLICT (tenant_id, workflow_code)
				DO UPDATE SET
					workflow_name = EXCLUDED.workflow_name,
					module_code = EXCLUDED.module_code
				RETURNING id
			`, tenant.ID, workflow.code, workflow.name, workflow.module).Scan(&workflowIDRaw).Error; err != nil {
				return err
			}
			workflowID, err := uuid.Parse(workflowIDRaw)
			if err != nil {
				return fmt.Errorf("parse workflow id for %s/%s: %w", tenantCode, workflow.code, err)
			}
			if workflowID == uuid.Nil {
				return fmt.Errorf("workflow id for %s/%s was not returned", tenantCode, workflow.code)
			}

			for _, transition := range workflow.transitions {
				rule, err := json.Marshal(map[string]any{
					"action":              transition.action,
					"permission":          transition.permission,
					"outbox_event":        transition.outboxEvent,
					"audit_required":      true,
					"tenant_scoped":       true,
					"warehouse_scoped":    true,
					"approval_integrated": transition.approvalIntegrated,
				})
				if err != nil {
					return err
				}
				if err := db.Exec(`
					INSERT INTO workflow_transitions (
						workflow_id,
						from_status,
						to_status,
						transition_rule
					)
					VALUES (?, ?, ?, ?::jsonb)
					ON CONFLICT (workflow_id, from_status, to_status)
					DO UPDATE SET transition_rule = EXCLUDED.transition_rule
				`, workflowID, transition.from, transition.to, string(rule)).Error; err != nil {
					return err
				}
			}
		}
	}

	return nil
}

type seededWorkflow struct {
	code        string
	name        string
	module      string
	transitions []seededWorkflowTransition
}

type seededWorkflowTransition struct {
	from               int16
	to                 int16
	action             string
	permission         string
	outboxEvent        string
	approvalIntegrated bool
}

func wmsExecutionWorkflowCatalog() []seededWorkflow {
	return []seededWorkflow{
		{
			code:   "INV_ADJUSTMENT_APPROVAL",
			name:   "Inventory Stock Adjustment Approval",
			module: rbac.ModuleInventory,
			transitions: []seededWorkflowTransition{
				{from: 0, to: 1, action: "submit", permission: string(rbac.PermissionInventoryAdjustCreate), outboxEvent: "InventoryAdjustmentSubmitted", approvalIntegrated: true},
				{from: 1, to: 2, action: "approve", permission: string(rbac.PermissionInventoryAdjustApprove), outboxEvent: "InventoryAdjustmentApproved", approvalIntegrated: true},
				{from: 2, to: 3, action: "post", permission: string(rbac.PermissionInventoryAdjustApprove), outboxEvent: "InventoryAdjustmentPosted", approvalIntegrated: true},
			},
		},
		{
			code:   "INV_HOLD_RELEASE",
			name:   "Inventory Quarantine Hold Release",
			module: rbac.ModuleInventory,
			transitions: []seededWorkflowTransition{
				{from: 1, to: 2, action: "release", permission: string(rbac.PermissionInventoryHoldRelease), outboxEvent: "InventoryHoldReleased", approvalIntegrated: false},
			},
		},
		{
			code:   "INV_CYCLE_COUNT_BLIND",
			name:   "Blind Cycle Count Workflow",
			module: rbac.ModuleInventory,
			transitions: []seededWorkflowTransition{
				{from: 0, to: 1, action: "release", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)), outboxEvent: "CycleCountReleased", approvalIntegrated: false},
				{from: 1, to: 2, action: "count", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)), outboxEvent: "CycleCountSubmitted", approvalIntegrated: false},
				{from: 2, to: 3, action: "recount", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionExecute)), outboxEvent: "CycleCountRecountRequired", approvalIntegrated: false},
				{from: 2, to: 4, action: "approve", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionApprove)), outboxEvent: "CycleCountApproved", approvalIntegrated: true},
				{from: 4, to: 5, action: "post", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionApprove)), outboxEvent: "CycleCountPosted", approvalIntegrated: true},
			},
		},
		{
			code:   "WMS_LPN_LIFECYCLE",
			name:   "LPN Handling Unit Lifecycle",
			module: rbac.ModuleWMS,
			transitions: []seededWorkflowTransition{
				{from: 0, to: 1, action: "receive", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionCreate)), outboxEvent: "LPNReceived", approvalIntegrated: false},
				{from: 1, to: 2, action: "qc_hold", permission: string(rbac.PermissionInventoryHoldCreate), outboxEvent: "LPNQCHeld", approvalIntegrated: false},
				{from: 1, to: 3, action: "putaway", permission: string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), outboxEvent: "LPNPutaway", approvalIntegrated: false},
				{from: 3, to: 4, action: "make_available", permission: string(rbac.Of(rbac.ModuleInventory, rbac.ActionUpdate)), outboxEvent: "LPNAvailable", approvalIntegrated: false},
				{from: 4, to: 5, action: "allocate", permission: string(rbac.PermissionOutboundAllocate), outboxEvent: "LPNAllocated", approvalIntegrated: false},
				{from: 5, to: 6, action: "pick", permission: string(rbac.PermissionOutboundPick), outboxEvent: "LPNPicked", approvalIntegrated: false},
				{from: 6, to: 7, action: "pack", permission: string(rbac.PermissionOutboundPack), outboxEvent: "LPNPacked", approvalIntegrated: false},
				{from: 7, to: 8, action: "ship", permission: string(rbac.PermissionOutboundDispatch), outboxEvent: "LPNShipped", approvalIntegrated: false},
				{from: 8, to: 9, action: "close", permission: string(rbac.PermissionOutboundDispatch), outboxEvent: "LPNClosed", approvalIntegrated: false},
			},
		},
		{
			code:   "WMS_REPLENISHMENT_EXECUTION",
			name:   "Reserve to Pick-Face Replenishment",
			module: rbac.ModuleWMS,
			transitions: []seededWorkflowTransition{
				{from: 0, to: 1, action: "generate_task", permission: string(rbac.PermissionOutboundReplenishmentGenerate), outboxEvent: "ReplenishmentGenerated", approvalIntegrated: false},
				{from: 1, to: 2, action: "start", permission: string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), outboxEvent: "ReplenishmentStarted", approvalIntegrated: false},
				{from: 2, to: 3, action: "confirm", permission: string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), outboxEvent: "ReplenishmentCompleted", approvalIntegrated: false},
			},
		},
		{
			code:   "TASK_LABOR_PRODUCTIVITY",
			name:   "Task Labor Standards and Productivity",
			module: rbac.ModuleTask,
			transitions: []seededWorkflowTransition{
				{from: 0, to: 1, action: "assign", permission: string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), outboxEvent: "TaskAssigned", approvalIntegrated: false},
				{from: 1, to: 2, action: "start", permission: string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), outboxEvent: "TaskStarted", approvalIntegrated: false},
				{from: 2, to: 3, action: "complete", permission: string(rbac.Of(rbac.ModuleWMS, rbac.ActionExecute)), outboxEvent: "TaskCompleted", approvalIntegrated: false},
			},
		},
	}
}
