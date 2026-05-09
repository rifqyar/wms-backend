-- ============================================================
-- Workflow Module — Configurable Workflow Engine Migration
-- internal/workflow/migrations/000001_workflow_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS workflow;

-- ---- workflow_definitions --------------------------------------------
CREATE TABLE IF NOT EXISTS workflow_definitions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID        NOT NULL,
    code          VARCHAR(100) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    module        VARCHAR(50) NOT NULL,
    status        VARCHAR(20) DEFAULT 'active',
    initial_state VARCHAR(100) NOT NULL,
    states        JSONB,         -- {"pending":{}, "confirmed":{}, ...}
    transitions   JSONB,         -- [{"from":"draft","to":"confirmed","trigger":"confirm"}, ...]
    version       INT DEFAULT 1,
    created_by    UUID,
    updated_by    UUID,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ,
    UNIQUE (tenant_id, code)
);
CREATE INDEX idx_workflow_def_tenant ON workflow_definitions (tenant_id);

-- ---- workflow_instances (active instances) ---------------------------
CREATE TABLE IF NOT EXISTS workflow_instances (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             UUID        NOT NULL,
    workflow_definition_id UUID       NOT NULL,
    entity_type           VARCHAR(50) NOT NULL,
    entity_id             UUID        NOT NULL,
    current_state         VARCHAR(100) NOT NULL,
    context_data          JSONB,
    started_at            TIMESTAMPTZ DEFAULT NOW(),
    completed_at          TIMESTAMPTZ,
    created_by            UUID
);
CREATE INDEX idx_workflow_inst_entity ON workflow_instances (entity_type, entity_id);
CREATE INDEX idx_workflow_inst_state  ON workflow_instances (current_state);

-- ---- workflow_transitions (audit trail of state changes) -------------
CREATE TABLE IF NOT EXISTS workflow_transition_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID        NOT NULL,
    instance_id   UUID        NOT NULL,
    from_state    VARCHAR(100),
    to_state      VARCHAR(100) NOT NULL,
    triggered_by  VARCHAR(100),
    triggered_at  TIMESTAMPTZ DEFAULT NOW(),
    actor_id      UUID,
    comments      TEXT,
    metadata      JSONB
);
CREATE INDEX idx_workflow_trans_instance ON workflow_transition_logs (instance_id);
