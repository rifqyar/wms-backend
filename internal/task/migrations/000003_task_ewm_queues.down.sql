-- ============================================================
-- Task Module — SAP EWM Class Orchestration (Batch 15.1)
-- internal/task/migrations/000003_task_ewm_queues.down.sql
-- Database: wms_core
-- ============================================================

DROP INDEX IF EXISTS task.idx_task_tasks_zones;
DROP INDEX IF EXISTS task.idx_task_tasks_queue;

ALTER TABLE task.task_tasks
DROP COLUMN IF EXISTS target_zone_id,
DROP COLUMN IF EXISTS source_zone_id,
DROP COLUMN IF EXISTS resource_queue_id,
DROP COLUMN IF EXISTS dynamic_priority;

ALTER TABLE task.task_worker_profiles
DROP COLUMN IF EXISTS assigned_queue_id,
DROP COLUMN IF EXISTS current_zone_id;

DROP TABLE IF EXISTS task.task_resource_queues;
