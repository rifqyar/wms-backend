-- ============================================================
-- Master Module — Enterprise Master Data Schema Migration
-- internal/master/migrations/000001_master_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS master;

-- ---- master -------------------------------------------------
CREATE TABLE IF NOT EXISTS master.ms_product_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    category_code VARCHAR(50) NOT NULL,
    category_name VARCHAR(100) NOT NULL,
    industry_module_code VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, category_code)
);

CREATE TABLE IF NOT EXISTS master.ms_category_attributes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    category_id UUID NOT NULL,
    attribute_name VARCHAR(100) NOT NULL,
    field_type SMALLINT NOT NULL,
    is_required BOOLEAN DEFAULT FALSE,
    validation_rules JSONB,
    sort_order INT DEFAULT 0
);

CREATE TABLE IF NOT EXISTS master.ms_products (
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
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, sku_code)
);

CREATE INDEX IF NOT EXISTS idx_ms_products_attributes
ON master.ms_products
USING GIN(product_attributes);

CREATE INDEX IF NOT EXISTS idx_ms_products_search
ON master.ms_products
USING GIN(searchable_data);

CREATE TABLE IF NOT EXISTS master.ms_customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    customer_code VARCHAR(50) NOT NULL,
    customer_name VARCHAR(100) NOT NULL,
    address TEXT,
    phone VARCHAR(30),
    email VARCHAR(100),
    customer_type SMALLINT DEFAULT 1,
    extension_data JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, customer_code)
);

CREATE TABLE IF NOT EXISTS master.ms_suppliers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    supplier_code VARCHAR(50) NOT NULL,
    supplier_name VARCHAR(100) NOT NULL,
    address TEXT,
    phone VARCHAR(30),
    email VARCHAR(100),
    extension_data JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, supplier_code)
);

CREATE TABLE IF NOT EXISTS master.ms_carriers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    carrier_code VARCHAR(50) NOT NULL,
    carrier_name VARCHAR(100) NOT NULL,
    vehicle_type VARCHAR(50),
    extension_data JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, carrier_code)
);

-- --- public schema ---
CREATE TABLE IF NOT EXISTS ms_field_types (
    id SMALLINT PRIMARY KEY,
    field_type_name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS ms_status (
    id SMALLINT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS ms_status_transaction (
    id SMALLINT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS ms_order_type(
    id SMALLINT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS tx_transactions (
    id UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    transaction_code VARCHAR(50) NOT NULL,
    form_id UUID NOT NULL,
    form_version_id UUID NOT NULL,
    transaction_type SMALLINT NOT NULL,
    transaction_status SMALLINT NOT NULL DEFAULT 0,
    transaction_date TIMESTAMPTZ NOT NULL,
    dynamic_data JSONB NOT NULL,
    searchable_data TSVECTOR,
    created_by UUID,
    updated_by UUID,
    deleted_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(id, created_at),
    UNIQUE(tenant_id, transaction_code, created_at)
)
PARTITION BY RANGE(created_at);

CREATE INDEX IF NOT EXISTS idx_tx_transactions_tenant_status
ON tx_transactions(tenant_id, transaction_status);
CREATE INDEX IF NOT EXISTS idx_tx_transactions_tenant_wh
ON tx_transactions(tenant_id, warehouse_id);
CREATE INDEX IF NOT EXISTS idx_tx_transactions_form
ON tx_transactions(tenant_id, form_id);
CREATE INDEX IF NOT EXISTS idx_tx_transactions_dynamic
ON tx_transactions
USING GIN(dynamic_data);
CREATE INDEX IF NOT EXISTS idx_tx_transactions_search
ON tx_transactions
USING GIN(searchable_data);

ALTER TABLE tx_transactions ENABLE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies 
        WHERE policyname = 'tenant_isolation_policy' 
        AND tablename = 'tx_transactions'
    ) THEN
        CREATE POLICY tenant_isolation_policy ON tx_transactions 
        USING (tenant_id = current_setting('app.tenant_id')::UUID);
    END IF;
END
$$;

CREATE TABLE IF NOT EXISTS modules_registry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_code VARCHAR(50) NOT NULL UNIQUE,
    module_name VARCHAR(100) NOT NULL,
    module_type SMALLINT NOT NULL,
    module_config JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
