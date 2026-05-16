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
	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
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
	if err := seedIAMMaster(data); err != nil {
		return nil, fmt.Errorf("seed iam master: %w", err)
	}
	if err := seedFormMaster(data); err != nil {
		return nil, fmt.Errorf("seed forms: %w", err)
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
		{"INVENTORY", "Persediaan", 1},
		{"FORMS", "Form Dinamis", 1},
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
		{"FROZEN", "WH-FROZEN-JKT", "Gudang Beku Cakung", []string{"RCV-01", "QC-01", "A1-R1-L1", "A1-R1-L2", "STG-01", "SHP-01"}},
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
			categoryID = category.ID
			seenCategories[catKey] = categoryID

			if err := seedCategoryAttribute(db, tenant.ID, categoryID, "handling_note", 3, false, 1); err != nil {
				return err
			}
			if err := seedCategoryAttribute(db, tenant.ID, categoryID, "expiry_date_required", 1, false, 2); err != nil {
				return err
			}
		}

		attrs, _ := json.Marshal(seed.attrs)
		product := master_domain.Product{
			TenantID:          tenant.ID,
			CategoryID:        categoryID,
			SKUCode:           seed.sku,
			SKUName:           seed.name,
			UOM:               seed.uom,
			TrackingType:      master_domain.TrackingType(seed.tracking),
			InventoryStrategy: master_domain.InventoryStrategy(seed.strategy),
			ProductAttributes: attrs,
			IsActive:          true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND sku_code = ?", tenant.ID, seed.sku).
			Assign(master_domain.Product{CategoryID: categoryID, SKUName: seed.name, UOM: seed.uom, TrackingType: product.TrackingType, InventoryStrategy: product.InventoryStrategy, ProductAttributes: attrs, IsActive: true}).
			FirstOrCreate(&product).Error; err != nil {
			return err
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
		rbac.ModulePlatform:  "Platform",
		rbac.ModuleIAM:       "Pengguna",
		rbac.ModuleWMS:       "Gudang",
		rbac.ModuleOMS:       "Pesanan",
		rbac.ModuleInventory: "Persediaan",
		rbac.ModuleForms:     "Form",
		rbac.ModuleWorkflow:  "Alur Kerja",
		rbac.ModuleRules:     "Aturan",
		rbac.ModuleTask:      "Tugas",
		rbac.ModuleAuditLog:  "Audit",
		rbac.ModuleReports:   "Laporan",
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

	purchasingAdminPerms := append(
		permissionSet([]string{rbac.ModuleOMS, rbac.ModuleReports}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate, rbac.ActionApprove}),
		purchaseOrderPermissionSet()...,
	)
	purchasingAdminPerms = append(purchasingAdminPerms, []string{
		string(rbac.PermissionSalesOrderView),
		string(rbac.PermissionApprovalView),
		string(rbac.PermissionApprovalExecute),
	}...)

	warehouseManagerPerms := append(
		permissionSet([]string{rbac.ModuleWMS, rbac.ModuleInventory, rbac.ModuleTask, rbac.ModuleReports}, []string{rbac.ActionRead, rbac.ActionUpdate, rbac.ActionApprove, rbac.ActionExecute}),
		warehouseOmsPermissionSet()...,
	)

	roleDefs := []struct {
		code   string
		name   string
		system bool
		perms  []string
	}{
		{"SUPER_ADMIN", "Super Admin", true, allPermissionCodes(permissions)},
		{"ADMIN_TENANT", "Admin Tenant", true, tenantAdminPerms},
		{"SALES_ADMIN", "Sales Admin", true, salesAdminPerms},
		{"PURCHASING_ADMIN", "Purchasing Admin", true, purchasingAdminPerms},
		{"WAREHOUSE_MANAGER", "Warehouse Manager", true, warehouseManagerPerms},
		{"MANAGER_TENANT", "Manager Tenant", true, append(permissionSet([]string{rbac.ModuleWMS, rbac.ModuleOMS, rbac.ModuleInventory, rbac.ModuleForms, rbac.ModuleReports, rbac.ModuleTask}, []string{rbac.ActionRead, rbac.ActionUpdate, rbac.ActionApprove, rbac.ActionExecute}), enterpriseReadAndApprovalPermissionSet()...)},
		{"ADMIN_WAREHOUSE", "Admin Gudang", true, append(permissionSet([]string{rbac.ModuleWMS, rbac.ModuleInventory, rbac.ModuleTask, rbac.ModuleForms, rbac.ModuleReports}, []string{rbac.ActionRead, rbac.ActionCreate, rbac.ActionUpdate, rbac.ActionDelete, rbac.ActionApprove, rbac.ActionExecute}), warehouseOmsPermissionSet()...)},
		{"MANAGER_WAREHOUSE", "Manager / SPV Gudang", true, warehouseManagerPerms},
		{"OPERATIONAL_WAREHOUSE", "Operasional Gudang", true, append(permissionSet([]string{rbac.ModuleWMS, rbac.ModuleInventory, rbac.ModuleTask}, []string{rbac.ActionRead, rbac.ActionExecute}), enterpriseReadOnlyPermissionSet()...)},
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

func seedFormMaster(data *seededData) error {
	db := dbManager.Core()

	for tenantCode, tenant := range data.Tenants {
		if tenantCode == "PLATFORM" {
			continue
		}

		form := form_domain.Form{
			TenantID:       tenant.ID,
			FormCode:       "QC-INBOUND",
			FormName:       "Pemeriksaan Kualitas Inbound",
			ModuleCode:     "WMS",
			CurrentVersion: 1,
			IsActive:       true,
		}
		if err := db.Omit("ID").Where("tenant_id = ? AND form_code = ?", tenant.ID, form.FormCode).
			Assign(form_domain.Form{FormName: form.FormName, ModuleCode: form.ModuleCode, CurrentVersion: 1, IsActive: true}).
			FirstOrCreate(&form).Error; err != nil {
			return err
		}

		schemaJSON := []byte(`{"title":"Pemeriksaan Kualitas Inbound","type":"object"}`)
		version := form_domain.FormVersion{TenantID: tenant.ID, FormID: form.ID, VersionNo: 1, SchemaJSON: schemaJSON}
		if err := db.Omit("ID").Where("tenant_id = ? AND form_id = ? AND version_no = ?", tenant.ID, form.ID, 1).
			Assign(form_domain.FormVersion{SchemaJSON: schemaJSON}).
			FirstOrCreate(&version).Error; err != nil {
			return err
		}

		fields := []struct {
			name  string
			label string
			typ   int16
			order int
		}{
			{"qc_passed", "Lolos QC", 1, 1},
			{"temperature", "Suhu", 2, 2},
			{"notes", "Catatan", 3, 3},
		}
		for _, field := range fields {
			row := form_domain.FormField{
				TenantID:      tenant.ID,
				FormVersionID: version.ID,
				FieldName:     field.name,
				FieldLabel:    field.label,
				FieldType:     field.typ,
				SortOrder:     field.order,
			}
			if err := db.Omit("ID").Where("tenant_id = ? AND form_version_id = ? AND field_name = ?", tenant.ID, version.ID, field.name).
				Assign(form_domain.FormField{FieldLabel: field.label, FieldType: field.typ, SortOrder: field.order}).
				FirstOrCreate(&row).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
