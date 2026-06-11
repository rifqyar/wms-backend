-- Batch 9 integration hardening.
-- The domain models use qualified integration/observability table names; keep
-- legacy unqualified deployments compatible and add operational indexes.

CREATE SCHEMA IF NOT EXISTS integration;
CREATE SCHEMA IF NOT EXISTS observability;

CREATE TABLE IF NOT EXISTS integration.integration_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    aggregate_type VARCHAR(50) NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    event_payload JSONB NOT NULL,
    publish_status SMALLINT DEFAULT 0,
    retry_count INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

DO $$
BEGIN
    IF to_regclass('public.integration_outbox') IS NOT NULL THEN
        INSERT INTO integration.integration_outbox (
            id,
            tenant_id,
            aggregate_type,
            aggregate_id,
            event_type,
            event_payload,
            publish_status,
            retry_count,
            created_at
        )
        SELECT
            id,
            tenant_id,
            aggregate_type,
            aggregate_id,
            event_type,
            event_payload,
            publish_status,
            retry_count,
            created_at
        FROM public.integration_outbox
        ON CONFLICT (id) DO NOTHING;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_integration_outbox_pending
    ON integration.integration_outbox(publish_status, retry_count, created_at)
    WHERE publish_status = 0;

CREATE INDEX IF NOT EXISTS idx_integration_outbox_failed
    ON integration.integration_outbox(publish_status, created_at DESC)
    WHERE publish_status = 2;

CREATE TABLE IF NOT EXISTS observability.obs_dead_letter_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_system VARCHAR(50),
    payload JSONB,
    error_message TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

DO $$
BEGIN
    IF to_regclass('public.obs_dead_letter_queue') IS NOT NULL THEN
        INSERT INTO observability.obs_dead_letter_queue (
            id,
            source_system,
            payload,
            error_message,
            created_at
        )
        SELECT
            id,
            source_system,
            payload,
            error_message,
            created_at
        FROM public.obs_dead_letter_queue
        ON CONFLICT (id) DO NOTHING;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_obs_dead_letter_queue_created
    ON observability.obs_dead_letter_queue(created_at DESC);

CREATE TABLE IF NOT EXISTS observability.obs_worker_heartbeat (
    worker_name VARCHAR(100) PRIMARY KEY,
    last_heartbeat TIMESTAMPTZ NOT NULL,
    worker_status SMALLINT NOT NULL
);

DO $$
BEGIN
    IF to_regclass('public.obs_worker_heartbeat') IS NOT NULL THEN
        INSERT INTO observability.obs_worker_heartbeat (
            worker_name,
            last_heartbeat,
            worker_status
        )
        SELECT
            worker_name,
            last_heartbeat,
            worker_status
        FROM public.obs_worker_heartbeat
        ON CONFLICT (worker_name) DO UPDATE SET
            last_heartbeat = EXCLUDED.last_heartbeat,
            worker_status = EXCLUDED.worker_status;
    END IF;
END $$;
