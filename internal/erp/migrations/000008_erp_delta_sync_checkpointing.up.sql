CREATE TABLE IF NOT EXISTS integration.erp_sync_checkpoints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    adapter_type VARCHAR(50) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    sync_direction VARCHAR(30) NOT NULL DEFAULT 'inbound',
    last_successful_sync_at TIMESTAMPTZ,
    external_high_water_mark TIMESTAMPTZ,
    pagination_cursor TEXT,
    continuation_token TEXT,
    pending_high_water_mark TIMESTAMPTZ,
    pending_cursor TEXT,
    pending_continuation_token TEXT,
    last_started_at TIMESTAMPTZ,
    last_completed_at TIMESTAMPTZ,
    last_status VARCHAR(40) NOT NULL DEFAULT 'IDLE',
    last_error TEXT,
    processed_count INT NOT NULL DEFAULT 0,
    duplicate_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS integration.erp_sync_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    adapter_type VARCHAR(50) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    sync_batch_size INT NOT NULL DEFAULT 100,
    sync_overlap_minutes INT NOT NULL DEFAULT 10,
    sync_timeout_seconds INT NOT NULL DEFAULT 60,
    sync_max_pages INT NOT NULL DEFAULT 10,
    sync_object_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    cancellation_sync_policy VARCHAR(40) NOT NULL DEFAULT 'MARK_CANCELLED',
    manual_full_resync_allowed BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_sync_checkpoints_scope
ON integration.erp_sync_checkpoints(tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), adapter_type, object_type, sync_direction);

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_sync_settings_scope
ON integration.erp_sync_settings(tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), adapter_type, object_type);

CREATE INDEX IF NOT EXISTS idx_erp_sync_checkpoints_lag
ON integration.erp_sync_checkpoints(tenant_id, adapter_type, object_type, last_status, external_high_water_mark);

CREATE INDEX IF NOT EXISTS idx_erp_sync_settings_object
ON integration.erp_sync_settings(tenant_id, adapter_type, object_type, sync_object_enabled);
