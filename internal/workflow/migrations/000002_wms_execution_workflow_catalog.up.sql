-- Batch 9 workflow catalog hardening for WMS execution modules.

CREATE SCHEMA IF NOT EXISTS workflow;

CREATE UNIQUE INDEX IF NOT EXISTS ux_workflow_definitions_tenant_code
    ON workflow_definitions(tenant_id, workflow_code);

CREATE UNIQUE INDEX IF NOT EXISTS ux_workflow_transitions_step
    ON workflow_transitions(workflow_id, from_status, to_status);
