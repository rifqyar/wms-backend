CREATE TABLE IF NOT EXISTS integration.erp_conflicts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NULL,
    adapter_type VARCHAR(50) NOT NULL,
    conflict_type VARCHAR(100) NOT NULL,
    status VARCHAR(40) NOT NULL DEFAULT 'OPEN',
    severity VARCHAR(20) NOT NULL DEFAULT 'HIGH',
    dedupe_key VARCHAR(300) NOT NULL,
    external_object_type VARCHAR(80) NULL,
    external_doc_no VARCHAR(120) NULL,
    external_line_no INTEGER NULL,
    source_document_no VARCHAR(120) NULL,
    target_document_no VARCHAR(120) NULL,
    local_object_type VARCHAR(120) NULL,
    local_object_id UUID NULL,
    avolex_entity_type VARCHAR(120) NULL,
    avolex_entity_id UUID NULL,
    reason TEXT NOT NULL,
    resolution_strategy VARCHAR(80) NULL,
    resolution_notes TEXT NULL,
    before_snapshot JSONB NOT NULL DEFAULT '{}',
    after_snapshot JSONB NOT NULL DEFAULT '{}',
    resolved_by UUID NULL,
    resolved_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_conflicts_tenant_dedupe
    ON integration.erp_conflicts (tenant_id, dedupe_key);

CREATE INDEX IF NOT EXISTS ix_erp_conflicts_tenant_status
    ON integration.erp_conflicts (tenant_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS ix_erp_conflicts_doc_ref
    ON integration.erp_conflicts (tenant_id, adapter_type, external_object_type, external_doc_no);

CREATE TABLE IF NOT EXISTS integration.erp_conflict_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    conflict_id UUID NOT NULL REFERENCES integration.erp_conflicts(id) ON DELETE CASCADE,
    action VARCHAR(80) NOT NULL,
    from_status VARCHAR(40) NULL,
    to_status VARCHAR(40) NULL,
    resolution_strategy VARCHAR(80) NULL,
    notes TEXT NULL,
    actor_id UUID NULL,
    before_snapshot JSONB NOT NULL DEFAULT '{}',
    after_snapshot JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS ix_erp_conflict_audit_conflict
    ON integration.erp_conflict_audit_logs (conflict_id, created_at ASC);
