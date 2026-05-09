-- ============================================================
-- Task Module — Warehouse Task Orchestration Schema Migration
-- internal/task/migrations/000001_task_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS task;

-- ---- task.tasks (dedicated task orchestration) -----------------------
CREATE TABLE IF NOT EXISTS task_assignments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    task_id     UUID        NOT NULL,
    user_id     UUID        NOT NULL,
    assigned_at TIMESTAMPTZ DEFAULT NOW(),
    released_at TIMESTAMPTZ
);
CREATE INDEX idx_task_assignments_task ON task_assignments (task_id);
CREATE INDEX idx_task_assignments_user ON task_assignments (user_id);

-- ---- task_histories --------------------------------------------------
CREATE TABLE IF NOT EXISTS task_histories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    task_id     UUID        NOT NULL,
    from_status VARCHAR(20),
    to_status   VARCHAR(20) NOT NULL,
    changed_by  UUID,
    notes       TEXT,
    changed_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_task_histories_task ON task_histories (task_id);
