-- ============================================================
-- Task Module — Warehouse Task Orchestration Schema Migration
-- internal/task/migrations/000001_task_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS task;

CREATE TABLE IF NOT EXISTS task_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    task_type SMALLINT NOT NULL,
    task_status SMALLINT NOT NULL DEFAULT 0,
    priority_level SMALLINT DEFAULT 1,
    source_document_type SMALLINT,    
    source_document_id UUID,
    source_bin_id UUID,    
    target_bin_id UUID,
    assigned_user_id UUID,
    assigned_device_id UUID,
    started_at TIMESTAMPTZ,    
    completed_at TIMESTAMPTZ,
    extension_data JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS task.task_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL,
    assigned_user_id UUID NOT NULL,
    assigned_at TIMESTAMPTZ DEFAULT NOW(),
    accepted_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS task.task_histories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL,
    old_status SMALLINT,    
    new_status SMALLINT,
    remarks TEXT,
    changed_by UUID,
    changed_at TIMESTAMPTZ DEFAULT NOW()
);
