CREATE SCHEMA IF NOT EXISTS integration;

CREATE TABLE IF NOT EXISTS integration.erp_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type_code VARCHAR(80) NOT NULL UNIQUE,
    type_name VARCHAR(160) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO integration.erp_types (type_code, type_name, description, is_active)
VALUES
    ('SAP_BUSINESS_ONE', 'SAP Business One', 'SAP Business One Service Layer adapter', TRUE),
    ('SAP_S4', 'SAP S/4HANA', 'SAP S/4HANA adapter reserved for future implementation', FALSE),
    ('ORACLE_ERP', 'Oracle ERP', 'Oracle ERP adapter reserved for future implementation', FALSE),
    ('MICROSOFT_DYNAMICS', 'Microsoft Dynamics', 'Microsoft Dynamics adapter reserved for future implementation', FALSE),
    ('ODOO', 'Odoo', 'Odoo adapter reserved for future implementation', FALSE),
    ('ACCURATE', 'Accurate', 'Accurate adapter reserved for future implementation', FALSE),
    ('CUSTOM_ERP', 'Custom ERP', 'Custom ERP adapter reserved for future implementation', FALSE)
ON CONFLICT (type_code) DO UPDATE
SET type_name = EXCLUDED.type_name,
    description = EXCLUDED.description,
    is_active = EXCLUDED.is_active;

CREATE TABLE IF NOT EXISTS integration.erp_feature_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    erp_type VARCHAR(80),
    enabled_by UUID,
    disabled_by UUID,
    enabled_at TIMESTAMPTZ,
    disabled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_erp_feature_type_enabled CHECK (
        enabled = FALSE OR erp_type IS NOT NULL
    )
);

CREATE TABLE IF NOT EXISTS integration.erp_connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    erp_type VARCHAR(80) NOT NULL REFERENCES integration.erp_types(type_code),
    connection_name VARCHAR(160) NOT NULL,
    base_url TEXT NOT NULL,
    company_database VARCHAR(160) NOT NULL,
    username VARCHAR(160) NOT NULL,
    password_secret TEXT NOT NULL,
    authentication_mode VARCHAR(80) NOT NULL,
    ssl BOOLEAN NOT NULL DEFAULT TRUE,
    timeout_seconds INT NOT NULL DEFAULT 30,
    retry_policy JSONB NOT NULL DEFAULT '{}'::jsonb,
    sync_mode VARCHAR(40) NOT NULL DEFAULT 'MANUAL',
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    connection_status VARCHAR(80) NOT NULL DEFAULT 'DISCONNECTED',
    last_success TIMESTAMPTZ,
    last_failure TIMESTAMPTZ,
    last_failure_reason TEXT,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_erp_connection_sync_mode CHECK (sync_mode IN ('MANUAL','SCHEDULED','NEAR_REALTIME','REALTIME')),
    CONSTRAINT chk_erp_connection_timeout CHECK (timeout_seconds BETWEEN 1 AND 300)
);
CREATE INDEX IF NOT EXISTS idx_erp_connections_tenant ON integration.erp_connections(tenant_id);
CREATE INDEX IF NOT EXISTS idx_erp_connections_tenant_enabled ON integration.erp_connections(tenant_id, enabled);

CREATE TABLE IF NOT EXISTS integration.erp_object_mapping (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    connection_id UUID REFERENCES integration.erp_connections(id) ON DELETE SET NULL,
    erp_type VARCHAR(80) NOT NULL REFERENCES integration.erp_types(type_code),
    object_type VARCHAR(100) NOT NULL,
    local_object VARCHAR(120) NOT NULL,
    erp_object VARCHAR(120) NOT NULL,
    field_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    transform_rules JSONB NOT NULL DEFAULT '{}'::jsonb,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, erp_type, object_type, local_object)
);
CREATE INDEX IF NOT EXISTS idx_erp_mapping_tenant ON integration.erp_object_mapping(tenant_id);

CREATE TABLE IF NOT EXISTS integration.erp_scheduler (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    connection_id UUID REFERENCES integration.erp_connections(id) ON DELETE CASCADE,
    job_code VARCHAR(120) NOT NULL,
    object_type VARCHAR(100) NOT NULL,
    sync_mode VARCHAR(40) NOT NULL DEFAULT 'MANUAL',
    cron_expression VARCHAR(120),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    last_run_at TIMESTAMPTZ,
    next_run_at TIMESTAMPTZ,
    status VARCHAR(80) NOT NULL DEFAULT 'IDLE',
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, job_code),
    CONSTRAINT chk_erp_scheduler_sync_mode CHECK (sync_mode IN ('MANUAL','SCHEDULED','NEAR_REALTIME','REALTIME'))
);
CREATE INDEX IF NOT EXISTS idx_erp_scheduler_due ON integration.erp_scheduler(enabled, next_run_at);

CREATE TABLE IF NOT EXISTS integration.erp_job_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    connection_id UUID REFERENCES integration.erp_connections(id) ON DELETE SET NULL,
    job_type VARCHAR(100) NOT NULL,
    object_type VARCHAR(100) NOT NULL,
    object_id VARCHAR(160),
    direction VARCHAR(20) NOT NULL DEFAULT 'OUTBOUND',
    status VARCHAR(60) NOT NULL DEFAULT 'PENDING',
    priority INT NOT NULL DEFAULT 5,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    retry_count INT NOT NULL DEFAULT 0,
    max_retries INT NOT NULL DEFAULT 3,
    next_retry_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_erp_job_queue_tenant_status ON integration.erp_job_queue(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_erp_job_queue_retry ON integration.erp_job_queue(status, next_retry_at);

CREATE TABLE IF NOT EXISTS integration.erp_sync_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    connection_id UUID REFERENCES integration.erp_connections(id) ON DELETE SET NULL,
    object_type VARCHAR(100),
    direction VARCHAR(20),
    sync_mode VARCHAR(40),
    status VARCHAR(60) NOT NULL,
    message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_erp_sync_logs_tenant_started ON integration.erp_sync_logs(tenant_id, started_at DESC);

CREATE TABLE IF NOT EXISTS integration.erp_error_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    connection_id UUID REFERENCES integration.erp_connections(id) ON DELETE SET NULL,
    job_id UUID REFERENCES integration.erp_job_queue(id) ON DELETE SET NULL,
    error_code VARCHAR(120),
    error_type VARCHAR(120),
    error_message TEXT NOT NULL,
    context JSONB NOT NULL DEFAULT '{}'::jsonb,
    resolved BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_erp_error_logs_tenant_created ON integration.erp_error_logs(tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS integration.erp_payload_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    connection_id UUID REFERENCES integration.erp_connections(id) ON DELETE SET NULL,
    job_id UUID REFERENCES integration.erp_job_queue(id) ON DELETE SET NULL,
    direction VARCHAR(20) NOT NULL,
    endpoint TEXT,
    request_payload JSONB,
    response_payload JSONB,
    response_status INT,
    duration_ms BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_erp_payload_logs_tenant_created ON integration.erp_payload_logs(tenant_id, created_at DESC);
