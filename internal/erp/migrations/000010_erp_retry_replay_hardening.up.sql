ALTER TABLE integration.erp_job_queue
    ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255),
    ADD COLUMN IF NOT EXISTS processing_lease_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_attempt_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS dlq_reason TEXT,
    ADD COLUMN IF NOT EXISTS replayed_from_job_id UUID,
    ADD COLUMN IF NOT EXISTS replayed_by UUID,
    ADD COLUMN IF NOT EXISTS replayed_at TIMESTAMPTZ;

UPDATE integration.erp_job_queue
SET idempotency_key = CONCAT_WS(
    '|',
    tenant_id::text,
    erp_type,
    object_type,
    operation,
    COALESCE(reference_type, '-'),
    COALESCE(reference_id::text, '-')
)
WHERE idempotency_key IS NULL OR idempotency_key = '';

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_job_queue_idempotency_key
    ON integration.erp_job_queue (tenant_id, idempotency_key)
    WHERE job_status IN ('QUEUED', 'RETRY', 'PROCESSING');

CREATE INDEX IF NOT EXISTS ix_erp_job_queue_due_claim
    ON integration.erp_job_queue (job_status, next_retry_at, processing_lease_until, priority, created_at);

CREATE TABLE IF NOT EXISTS integration.erp_replay_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    source_job_id UUID NULL,
    replay_job_id UUID NULL,
    source_error_id UUID NULL,
    operation VARCHAR(80) NOT NULL,
    object_type VARCHAR(80) NULL,
    idempotency_key VARCHAR(255) NULL,
    replay_reason TEXT NULL,
    replayed_by UUID NULL,
    replayed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    payload JSONB NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS ix_erp_replay_audit_tenant_created
    ON integration.erp_replay_audit_logs (tenant_id, replayed_at DESC);
