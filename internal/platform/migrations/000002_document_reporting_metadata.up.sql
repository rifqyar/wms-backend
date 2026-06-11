-- ============================================================
-- Platform Module - Document Center Metadata
-- internal/platform/migrations/000002_document_reporting_metadata.up.sql
-- Database: wms_platform
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS document;

ALTER TABLE document.files
    ADD COLUMN IF NOT EXISTS storage_provider VARCHAR(50) NOT NULL DEFAULT 'local',
    ADD COLUMN IF NOT EXISTS storage_bucket VARCHAR(150),
    ADD COLUMN IF NOT EXISTS checksum_sha256 VARCHAR(128),
    ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_document_files_tenant_uploaded
    ON document.files(tenant_id, uploaded_at DESC);

CREATE TABLE IF NOT EXISTS document.document_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    template_code VARCHAR(100) NOT NULL,
    template_name VARCHAR(150) NOT NULL,
    document_type VARCHAR(100) NOT NULL,
    renderer VARCHAR(30) NOT NULL DEFAULT 'html',
    template_body TEXT NOT NULL,
    template_schema JSONB NOT NULL DEFAULT '{}'::jsonb,
    branding JSONB NOT NULL DEFAULT '{}'::jsonb,
    locale VARCHAR(20) NOT NULL DEFAULT 'id-ID',
    version INT NOT NULL DEFAULT 1,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, template_code, version)
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_document_templates_system_code_version
    ON document.document_templates(template_code, version)
    WHERE tenant_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_document_templates_lookup
    ON document.document_templates(tenant_id, document_type, is_active, version DESC);

ALTER TABLE document.generated_documents
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS document_no VARCHAR(80),
    ADD COLUMN IF NOT EXISTS reference_type VARCHAR(80),
    ADD COLUMN IF NOT EXISTS template_id UUID,
    ADD COLUMN IF NOT EXISTS document_status VARCHAR(30) NOT NULL DEFAULT 'GENERATED',
    ADD COLUMN IF NOT EXISTS generation_status VARCHAR(30) NOT NULL DEFAULT 'COMPLETED',
    ADD COLUMN IF NOT EXISTS job_id UUID,
    ADD COLUMN IF NOT EXISTS generated_by UUID,
    ADD COLUMN IF NOT EXISTS downloaded_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS downloaded_by UUID,
    ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS error_message TEXT,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE UNIQUE INDEX IF NOT EXISTS ux_generated_documents_tenant_no
    ON document.generated_documents(tenant_id, document_no)
    WHERE document_no IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_generated_documents_tenant_type
    ON document.generated_documents(tenant_id, document_type, generated_at DESC);
CREATE INDEX IF NOT EXISTS idx_generated_documents_reference
    ON document.generated_documents(tenant_id, reference_type, reference_id);
CREATE INDEX IF NOT EXISTS idx_generated_documents_job
    ON document.generated_documents(tenant_id, job_id);
CREATE INDEX IF NOT EXISTS idx_generated_documents_status
    ON document.generated_documents(tenant_id, generation_status, generated_at DESC);

CREATE TABLE IF NOT EXISTS document.document_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    document_id UUID,
    document_type VARCHAR(100),
    document_no VARCHAR(80),
    action VARCHAR(80) NOT NULL,
    reference_type VARCHAR(80),
    reference_id UUID,
    actor_id UUID,
    request_id VARCHAR(100),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_document_audit_logs_tenant_created
    ON document.document_audit_logs(tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_document_audit_logs_document
    ON document.document_audit_logs(tenant_id, document_id);
CREATE INDEX IF NOT EXISTS idx_document_audit_logs_reference
    ON document.document_audit_logs(tenant_id, reference_type, reference_id);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_document_templates_renderer') THEN
        ALTER TABLE document.document_templates
            ADD CONSTRAINT chk_document_templates_renderer
            CHECK (renderer IN ('html', 'markdown')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_generated_documents_generation_status') THEN
        ALTER TABLE document.generated_documents
            ADD CONSTRAINT chk_generated_documents_generation_status
            CHECK (generation_status IN ('QUEUED', 'RUNNING', 'COMPLETED', 'FAILED', 'CANCELLED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_generated_documents_document_status') THEN
        ALTER TABLE document.generated_documents
            ADD CONSTRAINT chk_generated_documents_document_status
            CHECK (document_status IN ('DRAFT', 'GENERATED', 'SIGNED', 'SENT', 'VOIDED', 'ARCHIVED')) NOT VALID;
    END IF;
END $$;

