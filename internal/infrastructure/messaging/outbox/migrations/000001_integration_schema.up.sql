-- ============================================================
-- Integration Module — Outbox, Inbox, Event Schemas Migration
-- internal/infrastructure/messaging/outbox/migrations/000001_integration_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS integration;
CREATE SCHEMA IF NOT EXISTS event;
CREATE SCHEMA IF NOT EXISTS observability;

-- ---- integration.outbox ----------------------------------------------
CREATE TABLE IF NOT EXISTS integration_outbox (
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

CREATE TABLE IF NOT EXISTS integration.integration_inbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_system VARCHAR(100),
    message_type VARCHAR(100),
    payload JSONB NOT NULL,
    process_status SMALLINT DEFAULT 0,
    received_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS integration.integration_webhook_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_url TEXT NOT NULL,
    request_payload JSONB,
    response_payload JSONB,
    response_status INT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ---- event.event_store (event sourcing ready) -----------------------
CREATE TABLE IF NOT EXISTS event_store (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID         NOT NULL,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID         NOT NULL,
    event_type      VARCHAR(150) NOT NULL,
    event_version   BIGINT       NOT NULL,
    payload         JSONB        NOT NULL,
    metadata        JSONB,
    occurred_at     TIMESTAMPTZ  DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_event_store_aggregate ON event_store (aggregate_type, aggregate_id);
CREATE UNIQUE INDEX IF NOT EXISTS uix_event_store_version ON event_store (aggregate_id, event_version);

-- ---- event.event_snapshots (for replay optimization) ----------------
CREATE TABLE IF NOT EXISTS event.event_store (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    event_id UUID NOT NULL DEFAULT gen_random_uuid(),
    event_type VARCHAR(150) NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,
    aggregate_version BIGINT DEFAULT 1,
    correlation_id UUID,
    causation_id UUID,
    event_payload JSONB NOT NULL,
    metadata JSONB,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    UNIQUE(event_id)
);

CREATE INDEX IF NOT EXISTS idx_event_store_aggregate
ON event.event_store (
    aggregate_type,
    aggregate_id
);

CREATE INDEX IF NOT EXISTS idx_event_store_event_type
ON event.event_store(event_type);

CREATE INDEX IF NOT EXISTS idx_event_store_occurred_at
ON event.event_store(occurred_at);

CREATE TABLE IF NOT EXISTS event.outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    event_type VARCHAR(150) NOT NULL,
    aggregate_type VARCHAR(100),
    aggregate_id UUID,
    payload JSONB NOT NULL,
    publish_status SMALLINT NOT NULL DEFAULT 0,
    retry_count INT DEFAULT 0,
    next_retry_at TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_outbox_pending
ON event.outbox_events (
    publish_status,
    next_retry_at
);

CREATE TABLE IF NOT EXISTS event.event_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscriber_name VARCHAR(100) NOT NULL,
    event_type VARCHAR(150) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(subscriber_name, event_type)
);

CREATE TABLE IF NOT EXISTS event.event_consumers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_name VARCHAR(100) NOT NULL,
    event_id UUID NOT NULL,
    consume_status SMALLINT DEFAULT 0,
    consumed_at TIMESTAMPTZ,
    retry_count INT DEFAULT 0,
    error_message TEXT
);

CREATE TABLE IF NOT EXISTS event.event_delivery_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    target_service VARCHAR(100),
    delivery_status SMALLINT DEFAULT 0,
    response_payload JSONB,
    delivered_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS event.event_failures (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    consumer_name VARCHAR(100),
    failure_reason TEXT,
    payload JSONB,
    failed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS event.event_retries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    retry_no INT DEFAULT 0,
    next_retry_at TIMESTAMPTZ,
    retry_status SMALLINT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS event.event_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,
    aggregate_version BIGINT NOT NULL,
    snapshot_data JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(
        aggregate_type,
        aggregate_id,
        aggregate_version
    )
);

-- ---- observability.dead_letter_queue --------------------------------
CREATE TABLE IF NOT EXISTS obs_dead_letter_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_system VARCHAR(50),
    payload JSONB,
    error_message TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS obs_worker_heartbeat (
    worker_name VARCHAR(100) PRIMARY KEY,
    last_heartbeat TIMESTAMPTZ NOT NULL,
    worker_status SMALLINT NOT NULL
);

CREATE TABLE IF NOT EXISTS observability.obs_scheduler_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scheduler_name VARCHAR(100),
    execution_status SMALLINT,
    execution_log TEXT,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ
);
