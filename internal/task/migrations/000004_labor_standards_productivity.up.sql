-- Labor standards and productivity analytics.
CREATE TABLE IF NOT EXISTS task.task_labor_standards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    task_type SMALLINT NOT NULL,
    standard_seconds NUMERIC(10,2) NOT NULL,
    travel_seconds NUMERIC(10,2) NOT NULL DEFAULT 0,
    effective_from DATE NOT NULL DEFAULT CURRENT_DATE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, warehouse_id, task_type, effective_from)
);

CREATE INDEX IF NOT EXISTS idx_task_labor_standards_active
    ON task.task_labor_standards(tenant_id, warehouse_id, task_type, is_active, effective_from DESC);

ALTER TABLE task.task_tasks
    ADD COLUMN IF NOT EXISTS expected_duration_secs NUMERIC(10,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS actual_duration_secs NUMERIC(10,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS travel_time_secs NUMERIC(10,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS productivity_pct NUMERIC(7,2) DEFAULT 0;

ALTER TABLE projection.worker_daily_productivity
    ADD COLUMN IF NOT EXISTS expected_duration_secs NUMERIC(12,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS actual_duration_secs NUMERIC(12,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS travel_time_secs NUMERIC(12,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS productivity_pct NUMERIC(7,2) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS utilization_pct NUMERIC(7,2) DEFAULT 0;
