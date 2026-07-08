-- Ensure master data tables exist in the canonical master schema.
-- Early migrations created product category tables in public on fresh databases.

CREATE SCHEMA IF NOT EXISTS master;

CREATE TABLE IF NOT EXISTS master.ms_product_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    category_code VARCHAR(50) NOT NULL,
    category_name VARCHAR(100) NOT NULL,
    industry_module_code VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

DO $$
BEGIN
    IF to_regclass('public.ms_product_categories') IS NOT NULL THEN
        EXECUTE 'INSERT INTO master.ms_product_categories SELECT * FROM public.ms_product_categories ON CONFLICT (id) DO NOTHING';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_product_categories_tenant_code
ON master.ms_product_categories(tenant_id, category_code);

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

DO $$
BEGIN
    IF to_regclass('public.ms_category_attributes') IS NOT NULL THEN
        EXECUTE 'INSERT INTO master.ms_category_attributes SELECT * FROM public.ms_category_attributes ON CONFLICT (id) DO NOTHING';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_ms_category_attributes_tenant_category_name
ON master.ms_category_attributes(tenant_id, category_id, attribute_name);
