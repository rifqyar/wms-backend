CREATE TABLE IF NOT EXISTS integration.erp_reconciliation_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    adapter_type VARCHAR(50) NOT NULL,
    scope VARCHAR(40) NOT NULL,
    status VARCHAR(40) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    total_items INT NOT NULL DEFAULT 0,
    mismatch_count INT NOT NULL DEFAULT 0,
    error_message TEXT,
    triggered_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS integration.erp_reconciliation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES integration.erp_reconciliation_runs(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    adapter_type VARCHAR(50) NOT NULL,
    reconciliation_type VARCHAR(80) NOT NULL,
    status VARCHAR(40) NOT NULL,
    severity VARCHAR(20) NOT NULL DEFAULT 'INFO',
    external_object_type VARCHAR(80),
    external_doc_no VARCHAR(120),
    external_line_no INT,
    source_document_no VARCHAR(120),
    target_document_no VARCHAR(120),
    local_object_type VARCHAR(120),
    local_object_id UUID,
    avolex_entity_type VARCHAR(120),
    avolex_entity_id UUID,
    expected_quantity NUMERIC(18,4),
    actual_quantity NUMERIC(18,4),
    delta_quantity NUMERIC(18,4),
    message TEXT,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    resolved_by UUID,
    resolved_at TIMESTAMPTZ,
    resolution_notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_erp_reconciliation_runs_tenant_time
ON integration.erp_reconciliation_runs(tenant_id, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_erp_reconciliation_items_run
ON integration.erp_reconciliation_items(run_id, reconciliation_type, status);

CREATE INDEX IF NOT EXISTS idx_erp_reconciliation_items_tenant_status
ON integration.erp_reconciliation_items(tenant_id, warehouse_id, adapter_type, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_erp_reconciliation_items_document
ON integration.erp_reconciliation_items(tenant_id, external_object_type, external_doc_no, target_document_no);
