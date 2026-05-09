-- ============================================================
-- Master Module — Enterprise Master Data Schema Migration
-- internal/master/migrations/000001_master_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS master;

-- ---- master.products -------------------------------------------------
CREATE TABLE IF NOT EXISTS "master.products" (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID         NOT NULL,
    sku                VARCHAR(100) NOT NULL,
    name               VARCHAR(255) NOT NULL,
    description        TEXT,
    category_id        UUID,
    primary_uom        VARCHAR(20)  NOT NULL,
    base_weight        DECIMAL(12,4),
    base_volume        DECIMAL(12,4),
    is_active          BOOLEAN      DEFAULT TRUE,
    -- JSONB for dynamic, industry-specific attributes
    -- e.g. frozen food: {"storage_temp":"-18C","shelf_life_days":180}
    -- e.g. steel: {"grade":"S235","thickness_mm":10,"surface":"hot_rolled"}
    dynamic_attributes JSONB,
    version            BIGINT DEFAULT 1,
    created_by         UUID,
    updated_by         UUID,
    created_at         TIMESTAMPTZ DEFAULT NOW(),
    updated_at         TIMESTAMPTZ DEFAULT NOW(),
    deleted_at         TIMESTAMPTZ,
    UNIQUE (tenant_id, sku)
);
CREATE INDEX idx_master_products_tenant   ON "master.products" (tenant_id);
CREATE INDEX idx_master_products_category ON "master.products" (category_id);
-- GIN index for fast JSONB attribute search
CREATE INDEX idx_master_products_attrs ON "master.products" USING gin (dynamic_attributes);

-- ---- master.product_categories ---------------------------------------
CREATE TABLE IF NOT EXISTS "master.product_categories" (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID         NOT NULL,
    parent_id   UUID,
    name        VARCHAR(100) NOT NULL,
    description TEXT,
    is_active   BOOLEAN DEFAULT TRUE,
    UNIQUE (tenant_id, name, parent_id)
);

-- ---- master.category_attributes (JSONB schema per category) ----------
CREATE TABLE IF NOT EXISTS "master.category_attributes" (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID         NOT NULL,
    category_id  UUID         NOT NULL,
    -- JSONB schema definition for dynamic product attributes of this category
    -- e.g.: [{"key":"storage_temp","type":"text","required":true}, ...]
    attribute_schema JSONB    NOT NULL,
    version      INT          DEFAULT 1,
    updated_at   TIMESTAMPTZ  DEFAULT NOW()
);

-- ---- master.customers -----------------------------------------------
CREATE TABLE IF NOT EXISTS "master.customers" (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID         NOT NULL,
    customer_code VARCHAR(100) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    email         VARCHAR(255),
    phone         VARCHAR(50),
    billing_data  JSONB,   -- billing address etc
    shipping_data JSONB,   -- shipping address etc
    is_active     BOOLEAN DEFAULT TRUE,
    version       BIGINT DEFAULT 1,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ,
    UNIQUE (tenant_id, customer_code)
);

-- ---- master.suppliers -----------------------------------------------
CREATE TABLE IF NOT EXISTS "master.suppliers" (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID         NOT NULL,
    supplier_code VARCHAR(100) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    contact_info  JSONB,
    is_active     BOOLEAN DEFAULT TRUE,
    version       BIGINT DEFAULT 1,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ,
    UNIQUE (tenant_id, supplier_code)
);

-- ---- master.carriers -----------------------------------------------
CREATE TABLE IF NOT EXISTS "master.carriers" (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID         NOT NULL,
    carrier_code VARCHAR(100) NOT NULL,
    name         VARCHAR(255) NOT NULL,
    service_data JSONB,
    is_active    BOOLEAN DEFAULT TRUE,
    version      BIGINT DEFAULT 1,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ,
    UNIQUE (tenant_id, carrier_code)
);
