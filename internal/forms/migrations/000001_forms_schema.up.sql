-- ============================================================
-- Forms Module — Schema-Driven Dynamic Forms Migration
-- internal/forms/migrations/000001_forms_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS forms;

CREATE TABLE IF NOT EXISTS forms.form_forms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    form_code VARCHAR(50) NOT NULL,
    form_name VARCHAR(100) NOT NULL,
    module_code VARCHAR(50),
    current_version INT NOT NULL DEFAULT 1,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, form_code)
);

CREATE INDEX IF NOT EXISTS idx_forms_form_forms_form_code ON forms.form_forms(form_code);
CREATE INDEX IF NOT EXISTS idx_forms_form_forms_tenant_id ON forms.form_forms(tenant_id);

CREATE TABLE IF NOT EXISTS forms.form_form_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    form_id UUID NOT NULL,
    version_no INT NOT NULL,
    schema_json JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(form_id, version_no)
);

CREATE TABLE IF NOT EXISTS forms.form_form_fields (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    form_version_id UUID NOT NULL,
    field_name VARCHAR(50) NOT NULL,
    field_label VARCHAR(100) NOT NULL,
    field_type SMALLINT NOT NULL,
    validation_rules JSONB,
    field_options JSONB,
    sort_order INT DEFAULT 0,
    UNIQUE(form_version_id, field_name)
);

-- Index biar query form_fields pas render UI frontend langsung wusss
CREATE INDEX IF NOT EXISTS idx_forms_form_fields_tenant_id ON forms.form_form_fields(tenant_id);
CREATE INDEX IF NOT EXISTS idx_forms_form_fields_form_version_id ON forms.form_form_fields(form_version_id);

CREATE TABLE IF NOT EXISTS forms.form_transaction_extensions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    reference_type SMALLINT NOT NULL,
    reference_id UUID NOT NULL,
    form_version_id UUID NOT NULL,
    extension_data JSONB NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_forms_transaction_extensions_reference
ON forms.form_transaction_extensions(tenant_id, reference_type, reference_id);
