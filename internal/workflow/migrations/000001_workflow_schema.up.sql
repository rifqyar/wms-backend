-- ============================================================
-- Workflow Module — Configurable Workflow Engine Migration
-- internal/workflow/migrations/000001_workflow_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS workflow;

-- ---- workflow_definitions --------------------------------------------
CREATE TABLE IF NOT EXISTS workflow_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    workflow_code VARCHAR(50) NOT NULL,
    workflow_name VARCHAR(100) NOT NULL,
    module_code VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS workflow_transitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL,
    from_status SMALLINT NOT NULL,
    to_status SMALLINT NOT NULL,
    transition_rule JSONB
);