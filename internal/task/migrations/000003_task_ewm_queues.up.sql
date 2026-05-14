-- ============================================================
-- Task Module — SAP EWM Class Orchestration (Batch 15.1)
-- internal/task/migrations/000003_task_ewm_queues.up.sql
-- Database: wms_core
-- ============================================================

-- 1. Create Resource Queues Table
CREATE TABLE IF NOT EXISTS task.task_resource_queues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    queue_name VARCHAR(100) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_queues_lookup ON task.task_resource_queues(tenant_id, warehouse_id, is_active);

-- 2. Add EWM fields to Worker Profiles
ALTER TABLE task.task_worker_profiles
ADD COLUMN IF NOT EXISTS current_zone_id UUID,
ADD COLUMN IF NOT EXISTS assigned_queue_id UUID;

-- 3. Add EWM fields to Tasks
ALTER TABLE task.task_tasks
ADD COLUMN IF NOT EXISTS dynamic_priority NUMERIC(10,2) DEFAULT 0,
ADD COLUMN IF NOT EXISTS resource_queue_id UUID,
ADD COLUMN IF NOT EXISTS source_zone_id UUID,
ADD COLUMN IF NOT EXISTS target_zone_id UUID;


ALTER TABLE task.task_tasks ADD COLUMN IF NOT EXISTS retry_count INT DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_task_tasks_queue ON task.task_tasks(tenant_id, warehouse_id, resource_queue_id) WHERE task_status = 0;
CREATE INDEX IF NOT EXISTS idx_task_tasks_zones ON task.task_tasks(tenant_id, warehouse_id, source_zone_id, target_zone_id);
