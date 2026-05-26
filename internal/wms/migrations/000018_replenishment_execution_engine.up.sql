-- Replenishment execution policies and document-to-task traceability.

CREATE TABLE IF NOT EXISTS wms.wms_replenishment_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    source_bin_id UUID NOT NULL,
    target_bin_id UUID NOT NULL,
    min_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    max_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    base_priority SMALLINT NOT NULL DEFAULT 3,
    allow_partial BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_replenishment_policy_min_max CHECK (min_qty >= 0 AND max_qty > min_qty),
    UNIQUE(tenant_id, warehouse_id, product_id, target_bin_id)
);

CREATE INDEX IF NOT EXISTS idx_wms_replenishment_policies_scope
    ON wms.wms_replenishment_policies(tenant_id, warehouse_id, is_active, product_id);

ALTER TABLE wms.wms_replenishments
    ADD COLUMN IF NOT EXISTS task_id UUID,
    ADD COLUMN IF NOT EXISTS policy_id UUID,
    ADD COLUMN IF NOT EXISTS trigger_type VARCHAR(30) NOT NULL DEFAULT 'MANUAL',
    ADD COLUMN IF NOT EXISTS priority SMALLINT NOT NULL DEFAULT 3,
    ADD COLUMN IF NOT EXISTS requested_qty NUMERIC(18,4),
    ADD COLUMN IF NOT EXISTS available_source_qty NUMERIC(18,4),
    ADD COLUMN IF NOT EXISTS shortage_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS exception_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS created_by UUID,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE UNIQUE INDEX IF NOT EXISTS ux_wms_replenishments_task
    ON wms.wms_replenishments(task_id)
    WHERE task_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_replenishments_policy_status
    ON wms.wms_replenishments(tenant_id, warehouse_id, policy_id, replenishment_status);

CREATE UNIQUE INDEX IF NOT EXISTS ux_wms_replenishments_open_policy
    ON wms.wms_replenishments(tenant_id, warehouse_id, policy_id)
    WHERE policy_id IS NOT NULL AND replenishment_status IN (0, 1);
