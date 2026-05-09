-- ============================================================
-- Integration Module — Outbox, Inbox, Event Schemas Migration
-- internal/infrastructure/messaging/outbox/migrations/000001_integration_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS integration;
CREATE SCHEMA IF NOT EXISTS event;
CREATE SCHEMA IF NOT EXISTS observability;

-- ---- integration.outbox ----------------------------------------------
CREATE TABLE IF NOT EXISTS outbox_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID         NOT NULL,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID         NOT NULL,
    event_type      VARCHAR(150) NOT NULL,
    payload         JSONB        NOT NULL,
    correlation_id  VARCHAR(100),
    causation_id    VARCHAR(100),
    status          VARCHAR(20)  DEFAULT 'pending',
    retry_count     INT          DEFAULT 0,
    max_retries     INT          DEFAULT 5,
    last_error      TEXT,
    published_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  DEFAULT NOW()
);
CREATE INDEX idx_outbox_status  ON outbox_records (status, retry_count);
CREATE INDEX idx_outbox_tenant  ON outbox_records (tenant_id);
CREATE INDEX idx_outbox_created ON outbox_records (created_at);

-- ---- integration.inbox (idempotent consumer tracking) ----------------
CREATE TABLE IF NOT EXISTS integration_inbox (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        VARCHAR(150) NOT NULL UNIQUE, -- idempotency key
    event_type      VARCHAR(150) NOT NULL,
    source          VARCHAR(100),
    payload         JSONB        NOT NULL,
    processed_at    TIMESTAMPTZ,
    status          VARCHAR(20)  DEFAULT 'pending',
    created_at      TIMESTAMPTZ  DEFAULT NOW()
);

-- ---- integration.webhooks -------------------------------------------
CREATE TABLE IF NOT EXISTS integration_webhooks (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID         NOT NULL,
    name          VARCHAR(100) NOT NULL,
    url           TEXT         NOT NULL,
    secret        VARCHAR(255),
    event_types   JSONB,   -- ["order.created", "stock.reserved"]
    is_active     BOOLEAN DEFAULT TRUE,
    created_at    TIMESTAMPTZ DEFAULT NOW()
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
CREATE INDEX idx_event_store_aggregate ON event_store (aggregate_type, aggregate_id);
CREATE UNIQUE INDEX uix_event_store_version ON event_store (aggregate_id, event_version);

-- ---- event.event_snapshots (for replay optimization) ----------------
CREATE TABLE IF NOT EXISTS event_snapshots (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID         NOT NULL,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID         NOT NULL,
    snapshot_data   JSONB        NOT NULL,
    at_version      BIGINT       NOT NULL,
    created_at      TIMESTAMPTZ  DEFAULT NOW()
);

-- ---- event.event_consumers (consumer offsets) -----------------------
CREATE TABLE IF NOT EXISTS event_consumers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_group  VARCHAR(100) NOT NULL,
    event_type      VARCHAR(150) NOT NULL,
    last_event_id   UUID,
    last_offset     BIGINT DEFAULT 0,
    updated_at      TIMESTAMPTZ  DEFAULT NOW(),
    UNIQUE (consumer_group, event_type)
);

-- ---- event.event_failures (dead letter) ----------------------------
CREATE TABLE IF NOT EXISTS event_failures (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID         NOT NULL,
    event_type      VARCHAR(150) NOT NULL,
    consumer_group  VARCHAR(100),
    error_message   TEXT,
    payload         JSONB,
    retry_count     INT DEFAULT 0,
    failed_at       TIMESTAMPTZ DEFAULT NOW()
);

-- ---- observability.dead_letter_queue --------------------------------
CREATE TABLE IF NOT EXISTS dead_letter_queue (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_table    VARCHAR(100) NOT NULL,
    source_id       UUID         NOT NULL,
    payload         JSONB        NOT NULL,
    error_message   TEXT,
    created_at      TIMESTAMPTZ  DEFAULT NOW()
);

-- ---- observability.worker_heartbeat ---------------------------------
CREATE TABLE IF NOT EXISTS worker_heartbeat (
    worker_id   VARCHAR(100) PRIMARY KEY,
    worker_type VARCHAR(100) NOT NULL,
    last_beat   TIMESTAMPTZ  DEFAULT NOW(),
    status      VARCHAR(20)  DEFAULT 'running',
    metadata    JSONB
);

-- ---- observability.scheduler_history --------------------------------
CREATE TABLE IF NOT EXISTS scheduler_history (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_name    VARCHAR(100) NOT NULL,
    status      VARCHAR(20)  NOT NULL,
    started_at  TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    error       TEXT,
    metadata    JSONB
);
