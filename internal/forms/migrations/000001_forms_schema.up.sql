-- ============================================================
-- Forms Module — Schema-Driven Dynamic Forms Migration
-- internal/forms/migrations/000001_forms_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS forms;

-- ---- form_schemas (form template definitions) -----------------------
CREATE TABLE IF NOT EXISTS form_schemas (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID         NOT NULL,
    code           VARCHAR(100) NOT NULL,
    name           VARCHAR(255) NOT NULL,
    description    TEXT,
    module         VARCHAR(50)  NOT NULL,
    schema_version INT          DEFAULT 1,
    is_active      BOOLEAN      DEFAULT TRUE,
    fields         JSONB        NOT NULL,  -- Array of FieldDefinition
    ui_layout      JSONB,                  -- UI rendering configuration
    version        BIGINT       DEFAULT 1,
    created_by     UUID,
    updated_by     UUID,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ,
    UNIQUE (tenant_id, code, schema_version)
);
CREATE INDEX idx_form_schemas_tenant ON form_schemas (tenant_id);
CREATE INDEX idx_form_schemas_module ON form_schemas (module);

-- ---- form_data (submitted instances attached to transactions) --------
CREATE TABLE IF NOT EXISTS form_data (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID         NOT NULL,
    schema_id      UUID         NOT NULL,
    schema_code    VARCHAR(100) NOT NULL,
    schema_version INT          NOT NULL,
    entity_type    VARCHAR(50)  NOT NULL,
    entity_id      UUID         NOT NULL,
    data           JSONB        NOT NULL,  -- Submitted form field values
    version        BIGINT       DEFAULT 1,
    created_by     UUID,
    updated_by     UUID,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ
);
CREATE INDEX idx_form_data_entity    ON form_data (entity_type, entity_id);
CREATE INDEX idx_form_data_schema    ON form_data (schema_id);
CREATE INDEX idx_form_data_tenant    ON form_data (tenant_id);
