-- Runtime compatibility for the ERP adapter API against the earlier
-- integration.erp_* foundation tables.

ALTER TABLE integration.erp_feature_flags
    ADD COLUMN IF NOT EXISTS sync_mode VARCHAR(30) NOT NULL DEFAULT 'manual',
    ADD COLUMN IF NOT EXISTS enabled_by UUID,
    ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ;

UPDATE integration.erp_feature_flags
SET erp_type = CASE erp_type
    WHEN 'SAP_BUSINESS_ONE' THEN 'SAP_B1'
    WHEN 'GENERIC_REST_ERP' THEN 'GENERIC_REST'
    ELSE erp_type
END
WHERE erp_type IN ('SAP_BUSINESS_ONE', 'GENERIC_REST_ERP');

ALTER TABLE integration.erp_connections
    ADD COLUMN IF NOT EXISTS ssl_enabled BOOLEAN,
    ADD COLUMN IF NOT EXISTS last_error TEXT,
    ADD COLUMN IF NOT EXISTS mock_mode BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS endpoint_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS field_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS payload_template JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS object_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS last_test_result JSONB NOT NULL DEFAULT '{}'::jsonb;

UPDATE integration.erp_connections
SET ssl_enabled = COALESCE(ssl_enabled, ssl, TRUE),
    last_error = COALESCE(last_error, last_failure_reason, '')
WHERE ssl_enabled IS NULL OR last_error IS NULL;

UPDATE integration.erp_connections
SET erp_type = CASE erp_type
    WHEN 'SAP_BUSINESS_ONE' THEN 'SAP_B1'
    WHEN 'GENERIC_REST_ERP' THEN 'GENERIC_REST'
    ELSE erp_type
END
WHERE erp_type IN ('SAP_BUSINESS_ONE', 'GENERIC_REST_ERP');

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_connections_tenant_erp_type
ON integration.erp_connections(tenant_id, erp_type);

ALTER TABLE integration.erp_object_mapping
    ADD COLUMN IF NOT EXISTS local_object_type VARCHAR(120),
    ADD COLUMN IF NOT EXISTS erp_object_type VARCHAR(120);

UPDATE integration.erp_object_mapping
SET local_object_type = COALESCE(local_object_type, local_object),
    erp_object_type = COALESCE(erp_object_type, erp_object)
WHERE local_object_type IS NULL OR erp_object_type IS NULL;

ALTER TABLE integration.erp_object_mapping
    ALTER COLUMN local_object_type SET DEFAULT '',
    ALTER COLUMN erp_object_type SET DEFAULT '';

UPDATE integration.erp_object_mapping
SET erp_type = CASE erp_type
    WHEN 'SAP_BUSINESS_ONE' THEN 'SAP_B1'
    WHEN 'GENERIC_REST_ERP' THEN 'GENERIC_REST'
    ELSE erp_type
END
WHERE erp_type IN ('SAP_BUSINESS_ONE', 'GENERIC_REST_ERP');

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_object_mapping_tenant_erp_object
ON integration.erp_object_mapping(tenant_id, erp_type, object_type);

ALTER TABLE integration.erp_scheduler
    ADD COLUMN IF NOT EXISTS erp_type VARCHAR(50),
    ADD COLUMN IF NOT EXISTS job_name VARCHAR(120),
    ADD COLUMN IF NOT EXISTS sync_direction VARCHAR(30) NOT NULL DEFAULT 'inbound',
    ADD COLUMN IF NOT EXISTS last_status VARCHAR(40);

UPDATE integration.erp_scheduler
SET erp_type = COALESCE(erp_type, 'MOCK_ERP'),
    job_name = COALESCE(job_name, job_code),
    last_status = COALESCE(last_status, status, 'IDLE')
WHERE erp_type IS NULL OR job_name IS NULL OR last_status IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_scheduler_tenant_erp_job
ON integration.erp_scheduler(tenant_id, erp_type, job_name);

ALTER TABLE integration.erp_job_queue
    ADD COLUMN IF NOT EXISTS erp_type VARCHAR(50) NOT NULL DEFAULT 'MOCK_ERP',
    ADD COLUMN IF NOT EXISTS operation VARCHAR(50),
    ADD COLUMN IF NOT EXISTS reference_type VARCHAR(120),
    ADD COLUMN IF NOT EXISTS reference_id UUID,
    ADD COLUMN IF NOT EXISTS job_status VARCHAR(40),
    ADD COLUMN IF NOT EXISTS locked_by VARCHAR(120),
    ADD COLUMN IF NOT EXISTS locked_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_error TEXT;

UPDATE integration.erp_job_queue
SET operation = COALESCE(operation, job_type, 'retry'),
    job_status = COALESCE(job_status, CASE status
        WHEN 'PENDING' THEN 'QUEUED'
        ELSE status
    END),
    last_error = COALESCE(last_error, error_message, '')
WHERE operation IS NULL OR job_status IS NULL OR last_error IS NULL;

ALTER TABLE integration.erp_sync_logs
    ADD COLUMN IF NOT EXISTS erp_type VARCHAR(50) NOT NULL DEFAULT 'MOCK_ERP',
    ADD COLUMN IF NOT EXISTS reference_type VARCHAR(120),
    ADD COLUMN IF NOT EXISTS reference_id UUID,
    ADD COLUMN IF NOT EXISTS duration_ms BIGINT,
    ADD COLUMN IF NOT EXISTS summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS error_message TEXT;

UPDATE integration.erp_sync_logs
SET error_message = COALESCE(error_message, message, '')
WHERE error_message IS NULL;

ALTER TABLE integration.erp_error_logs
    ADD COLUMN IF NOT EXISTS erp_type VARCHAR(50) NOT NULL DEFAULT 'MOCK_ERP',
    ADD COLUMN IF NOT EXISTS error_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS resolved_by UUID,
    ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMPTZ;

UPDATE integration.erp_error_logs
SET error_payload = COALESCE(error_payload, context, '{}'::jsonb)
WHERE error_payload = '{}'::jsonb AND context IS NOT NULL;

ALTER TABLE integration.erp_payload_logs
    ADD COLUMN IF NOT EXISTS erp_type VARCHAR(50) NOT NULL DEFAULT 'MOCK_ERP';
