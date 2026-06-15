-- ============================================================
-- Forms Module - Dynamic Tenant-Based Form Engine Foundation
-- Batch 1: schema, versioning metadata, field metadata, submissions
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE SCHEMA IF NOT EXISTS forms;

CREATE TABLE IF NOT EXISTS forms.form_forms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    warehouse_id UUID,
    product_id UUID,
    category_id UUID,
    industry_type VARCHAR(50) NOT NULL DEFAULT 'general',
    process_type VARCHAR(50) NOT NULL DEFAULT 'inbound_receiving',
    form_code VARCHAR(80) NOT NULL,
    form_name VARCHAR(160) NOT NULL,
    module_code VARCHAR(50),
    current_version INT NOT NULL DEFAULT 1,
    active_version_id UUID,
    allow_unknown_fields BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE forms.form_forms
    ALTER COLUMN tenant_id DROP NOT NULL,
    ALTER COLUMN form_code TYPE VARCHAR(80),
    ALTER COLUMN form_name TYPE VARCHAR(160),
    ALTER COLUMN is_active SET NOT NULL,
    ALTER COLUMN created_at SET NOT NULL;

ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS warehouse_id UUID;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS product_id UUID;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS category_id UUID;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS industry_type VARCHAR(50) NOT NULL DEFAULT 'general';
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS process_type VARCHAR(50) NOT NULL DEFAULT 'inbound_receiving';
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS active_version_id UUID;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS allow_unknown_fields BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS created_by UUID;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS updated_by UUID;
ALTER TABLE forms.form_forms ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE TABLE IF NOT EXISTS forms.form_form_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    form_id UUID NOT NULL,
    version_no INT NOT NULL,
    schema_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT FALSE,
    activated_at TIMESTAMPTZ,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE forms.form_form_versions
    ALTER COLUMN tenant_id DROP NOT NULL,
    ALTER COLUMN schema_json SET DEFAULT '{}'::jsonb,
    ALTER COLUMN created_at SET NOT NULL;

ALTER TABLE forms.form_form_versions ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE forms.form_form_versions ADD COLUMN IF NOT EXISTS activated_at TIMESTAMPTZ;
ALTER TABLE forms.form_form_versions ADD COLUMN IF NOT EXISTS created_by UUID;

CREATE TABLE IF NOT EXISTS forms.form_form_fields (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    form_id UUID NOT NULL,
    form_version_id UUID NOT NULL,
    field_key VARCHAR(100) NOT NULL,
    field_label VARCHAR(160) NOT NULL,
    field_type VARCHAR(40) NOT NULL,
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0,
    default_value TEXT,
    placeholder VARCHAR(200),
    help_text TEXT,
    options JSONB NOT NULL DEFAULT '[]'::jsonb,
    validation_rules JSONB NOT NULL DEFAULT '{}'::jsonb,
    visibility_rules JSONB NOT NULL DEFAULT '{}'::jsonb,
    unit VARCHAR(30),
    group_name VARCHAR(100),
    section_name VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE forms.form_form_fields
    ALTER COLUMN tenant_id DROP NOT NULL,
    ALTER COLUMN field_label TYPE VARCHAR(160),
    ALTER COLUMN sort_order SET DEFAULT 0;

ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS form_id UUID;
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS field_key VARCHAR(100);
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS is_required BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS default_value TEXT;
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS placeholder VARCHAR(200);
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS help_text TEXT;
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS options JSONB NOT NULL DEFAULT '[]'::jsonb;
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS visibility_rules JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS unit VARCHAR(30);
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS group_name VARCHAR(100);
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS section_name VARCHAR(100);
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE forms.form_form_fields ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'forms'
          AND table_name = 'form_form_fields'
          AND column_name = 'field_name'
    ) THEN
        EXECUTE 'UPDATE forms.form_form_fields SET field_key = COALESCE(NULLIF(field_key, ''''), field_name) WHERE field_key IS NULL OR field_key = ''''';
    END IF;
END $$;

UPDATE forms.form_form_fields
SET field_key = id::text
WHERE field_key IS NULL OR field_key = '';

UPDATE forms.form_form_fields f
SET form_id = v.form_id
FROM forms.form_form_versions v
WHERE f.form_version_id = v.id
  AND f.form_id IS NULL;

DO $$
DECLARE
    field_type_data_type TEXT;
BEGIN
    SELECT data_type INTO field_type_data_type
    FROM information_schema.columns
    WHERE table_schema = 'forms'
      AND table_name = 'form_form_fields'
      AND column_name = 'field_type';

    IF field_type_data_type IN ('smallint', 'integer') THEN
        ALTER TABLE forms.form_form_fields
        ALTER COLUMN field_type TYPE VARCHAR(40)
        USING CASE field_type::text
            WHEN '1' THEN 'text'
            WHEN '2' THEN 'number'
            WHEN '3' THEN 'decimal'
            WHEN '4' THEN 'select'
            WHEN '5' THEN 'date'
            WHEN '6' THEN 'boolean'
            ELSE field_type::text
        END;
    END IF;
END $$;

ALTER TABLE forms.form_form_fields ALTER COLUMN field_key SET NOT NULL;
ALTER TABLE forms.form_form_fields ALTER COLUMN form_id SET NOT NULL;
ALTER TABLE forms.form_form_fields ALTER COLUMN field_type SET NOT NULL;
ALTER TABLE forms.form_form_fields ALTER COLUMN validation_rules SET DEFAULT '{}'::jsonb;
ALTER TABLE forms.form_form_fields ALTER COLUMN options SET DEFAULT '[]'::jsonb;
ALTER TABLE forms.form_form_fields ALTER COLUMN visibility_rules SET DEFAULT '{}'::jsonb;

CREATE TABLE IF NOT EXISTS forms.form_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    form_id UUID NOT NULL,
    form_version_id UUID NOT NULL,
    process_type VARCHAR(50) NOT NULL,
    reference_type VARCHAR(80) NOT NULL,
    reference_id UUID NOT NULL,
    dynamic_data JSONB NOT NULL,
    submitted_by UUID,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS forms.form_transaction_extensions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    reference_type SMALLINT NOT NULL,
    reference_id UUID NOT NULL,
    form_version_id UUID NOT NULL,
    extension_data JSONB NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE forms.form_transaction_extensions ADD COLUMN IF NOT EXISTS created_by UUID;
ALTER TABLE forms.form_transaction_extensions ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_forms_forms_tenant_process
ON forms.form_forms(tenant_id, process_type)
WHERE tenant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_forms_forms_industry_process
ON forms.form_forms(industry_type, process_type)
WHERE tenant_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_forms_forms_resolution
ON forms.form_forms(tenant_id, warehouse_id, process_type, product_id, category_id)
WHERE tenant_id IS NOT NULL AND is_active = TRUE;

CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_tenant_code
ON forms.form_forms(tenant_id, form_code)
WHERE tenant_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_template_code
ON forms.form_forms(industry_type, process_type, form_code)
WHERE tenant_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_versions_form_version
ON forms.form_form_versions(form_id, version_no);

CREATE UNIQUE INDEX IF NOT EXISTS ux_forms_fields_version_key
ON forms.form_form_fields(form_version_id, field_key);

CREATE INDEX IF NOT EXISTS idx_forms_fields_form_version_sort
ON forms.form_form_fields(form_version_id, sort_order);

CREATE INDEX IF NOT EXISTS idx_forms_submissions_reference
ON forms.form_submissions(tenant_id, reference_type, reference_id);

CREATE INDEX IF NOT EXISTS idx_forms_submissions_form_version
ON forms.form_submissions(form_version_id);

CREATE INDEX IF NOT EXISTS idx_forms_submissions_dynamic_data_gin
ON forms.form_submissions USING GIN (dynamic_data);

CREATE INDEX IF NOT EXISTS idx_forms_transaction_extensions_reference
ON forms.form_transaction_extensions(tenant_id, reference_type, reference_id);

CREATE INDEX IF NOT EXISTS idx_forms_transaction_extensions_form_version
ON forms.form_transaction_extensions(form_version_id);

CREATE INDEX IF NOT EXISTS idx_forms_transaction_extensions_data_gin
ON forms.form_transaction_extensions USING GIN (extension_data);

DO $$
BEGIN
    ALTER TABLE forms.form_form_versions
    ADD CONSTRAINT fk_forms_versions_form
    FOREIGN KEY (form_id) REFERENCES forms.form_forms(id) ON DELETE CASCADE;
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
    ALTER TABLE forms.form_form_fields
    ADD CONSTRAINT fk_forms_fields_form
    FOREIGN KEY (form_id) REFERENCES forms.form_forms(id) ON DELETE CASCADE;
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
    ALTER TABLE forms.form_form_fields
    ADD CONSTRAINT fk_forms_fields_version
    FOREIGN KEY (form_version_id) REFERENCES forms.form_form_versions(id) ON DELETE CASCADE;
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
    ALTER TABLE forms.form_submissions
    ADD CONSTRAINT fk_forms_submissions_form
    FOREIGN KEY (form_id) REFERENCES forms.form_forms(id);
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
    ALTER TABLE forms.form_submissions
    ADD CONSTRAINT fk_forms_submissions_version
    FOREIGN KEY (form_version_id) REFERENCES forms.form_form_versions(id);
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;
