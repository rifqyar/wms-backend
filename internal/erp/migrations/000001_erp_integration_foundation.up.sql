-- ============================================================
-- ERP Integration Foundation
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS integration;

CREATE TABLE IF NOT EXISTS integration.erp_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    erp_code VARCHAR(50) NOT NULL UNIQUE,
    erp_name VARCHAR(120) NOT NULL,
    adapter_key VARCHAR(80) NOT NULL,
    auth_modes JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO integration.erp_types (erp_code, erp_name, adapter_key, auth_modes)
VALUES ('SAP_B1', 'SAP Business One', 'sap_b1_service_layer', '["service_layer"]'::jsonb)
ON CONFLICT (erp_code) DO UPDATE
SET erp_name = EXCLUDED.erp_name,
    adapter_key = EXCLUDED.adapter_key,
    auth_modes = EXCLUDED.auth_modes,
    is_active = TRUE;

INSERT INTO integration.erp_types (erp_code, erp_name, adapter_key, auth_modes)
VALUES
    ('GENERIC_REST', 'Generic REST ERP', 'generic_rest', '["api_key","bearer","basic","none"]'::jsonb),
    ('MOCK_ERP', 'Mock ERP', 'mock_erp', '["none"]'::jsonb)
ON CONFLICT (erp_code) DO UPDATE
SET erp_name = EXCLUDED.erp_name,
    adapter_key = EXCLUDED.adapter_key,
    auth_modes = EXCLUDED.auth_modes,
    is_active = TRUE;

CREATE TABLE IF NOT EXISTS integration.erp_feature_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    erp_type VARCHAR(50),
    sync_mode VARCHAR(30) NOT NULL DEFAULT 'manual',
    enabled_by UUID,
    enabled_at TIMESTAMPTZ,
    disabled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_erp_feature_flags_erp_type CHECK (erp_type IS NULL OR erp_type IN ('SAP_B1', 'GENERIC_REST', 'MOCK_ERP')),
    CONSTRAINT ck_erp_feature_flags_sync_mode CHECK (sync_mode IN ('manual', 'scheduled', 'near_realtime', 'realtime'))
);

CREATE INDEX IF NOT EXISTS idx_erp_feature_flags_enabled
ON integration.erp_feature_flags(enabled, erp_type);

CREATE TABLE IF NOT EXISTS integration.erp_connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    connection_name VARCHAR(120) NOT NULL DEFAULT 'Default',
    base_url TEXT NOT NULL,
    company_database VARCHAR(120) NOT NULL,
    username VARCHAR(120) NOT NULL,
    password_secret TEXT NOT NULL,
    authentication_mode VARCHAR(50) NOT NULL DEFAULT 'service_layer',
    ssl_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    timeout_seconds INT NOT NULL DEFAULT 30,
    retry_policy JSONB NOT NULL DEFAULT '{"max_attempts":3,"backoff_seconds":30}'::jsonb,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    connection_status VARCHAR(40) NOT NULL DEFAULT 'DISCONNECTED',
    last_success TIMESTAMPTZ,
    last_failure TIMESTAMPTZ,
    last_error TEXT,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    mock_mode BOOLEAN NOT NULL DEFAULT FALSE,
    endpoint_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    field_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    payload_template JSONB NOT NULL DEFAULT '{}'::jsonb,
    object_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_test_result JSONB NOT NULL DEFAULT '{}'::jsonb,
    CONSTRAINT ck_erp_connections_erp_type CHECK (erp_type IN ('SAP_B1', 'GENERIC_REST', 'MOCK_ERP')),
    CONSTRAINT ck_erp_connections_auth_mode CHECK (authentication_mode IN ('service_layer', 'oauth2', 'api_key', 'bearer', 'basic', 'none')),
    CONSTRAINT ck_erp_connections_timeout CHECK (timeout_seconds BETWEEN 1 AND 300),
    UNIQUE(tenant_id, erp_type)
);

CREATE INDEX IF NOT EXISTS idx_erp_connections_tenant_enabled
ON integration.erp_connections(tenant_id, enabled, connection_status);

CREATE TABLE IF NOT EXISTS integration.erp_object_mapping (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    local_object_type VARCHAR(120) NOT NULL,
    erp_object_type VARCHAR(120) NOT NULL,
    field_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    transform_rules JSONB NOT NULL DEFAULT '{}'::jsonb,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, erp_type, object_type)
);

CREATE INDEX IF NOT EXISTS idx_erp_object_mapping_tenant_object
ON integration.erp_object_mapping(tenant_id, object_type, enabled);

CREATE TABLE IF NOT EXISTS integration.erp_scheduler (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    job_name VARCHAR(120) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    sync_direction VARCHAR(30) NOT NULL DEFAULT 'outbound',
    sync_mode VARCHAR(30) NOT NULL DEFAULT 'manual',
    cron_expression VARCHAR(120),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    last_run_at TIMESTAMPTZ,
    next_run_at TIMESTAMPTZ,
    last_status VARCHAR(40) NOT NULL DEFAULT 'IDLE',
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_erp_scheduler_direction CHECK (sync_direction IN ('inbound', 'outbound', 'bidirectional')),
    CONSTRAINT ck_erp_scheduler_mode CHECK (sync_mode IN ('manual', 'scheduled', 'near_realtime', 'realtime')),
    UNIQUE(tenant_id, erp_type, job_name)
);

CREATE INDEX IF NOT EXISTS idx_erp_scheduler_due
ON integration.erp_scheduler(enabled, next_run_at)
WHERE enabled = TRUE;

CREATE TABLE IF NOT EXISTS integration.erp_job_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    operation VARCHAR(50) NOT NULL,
    reference_type VARCHAR(120),
    reference_id UUID,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    job_status VARCHAR(40) NOT NULL DEFAULT 'QUEUED',
    priority INT NOT NULL DEFAULT 100,
    retry_count INT NOT NULL DEFAULT 0,
    max_retries INT NOT NULL DEFAULT 3,
    next_retry_at TIMESTAMPTZ,
    locked_by VARCHAR(120),
    locked_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_erp_job_queue_status
ON integration.erp_job_queue(tenant_id, job_status, priority, created_at);

CREATE INDEX IF NOT EXISTS idx_erp_job_queue_retry
ON integration.erp_job_queue(job_status, next_retry_at)
WHERE job_status IN ('FAILED', 'RETRY');

CREATE TABLE IF NOT EXISTS integration.erp_sync_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    object_type VARCHAR(80),
    direction VARCHAR(30),
    reference_type VARCHAR(120),
    reference_id UUID,
    status VARCHAR(40) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    duration_ms BIGINT,
    summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message TEXT
);

CREATE INDEX IF NOT EXISTS idx_erp_sync_logs_tenant_time
ON integration.erp_sync_logs(tenant_id, started_at DESC);

CREATE TABLE IF NOT EXISTS integration.erp_error_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    connection_id UUID,
    job_id UUID,
    error_code VARCHAR(80),
    error_type VARCHAR(80) NOT NULL,
    error_message TEXT NOT NULL,
    error_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    resolved BOOLEAN NOT NULL DEFAULT FALSE,
    resolved_by UUID,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_erp_error_logs_open
ON integration.erp_error_logs(tenant_id, resolved, created_at DESC);

CREATE TABLE IF NOT EXISTS integration.erp_payload_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(50) NOT NULL,
    connection_id UUID,
    job_id UUID,
    direction VARCHAR(30) NOT NULL,
    endpoint TEXT,
    request_payload JSONB,
    response_payload JSONB,
    response_status INT,
    duration_ms BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_erp_payload_logs_tenant_time
ON integration.erp_payload_logs(tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS integration.erp_imported_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    adapter_type VARCHAR(50) NOT NULL,
    external_object_type VARCHAR(80) NOT NULL,
    external_doc_entry VARCHAR(120),
    external_doc_no VARCHAR(120) NOT NULL,
    direction VARCHAR(30) NOT NULL,
    status VARCHAR(40) NOT NULL DEFAULT 'IMPORTED',
    local_object_type VARCHAR(120),
    local_object_id UUID,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, adapter_type, external_object_type, external_doc_no, direction)
);

CREATE INDEX IF NOT EXISTS idx_erp_imported_documents_tenant_time
ON integration.erp_imported_documents(tenant_id, created_at DESC);
