-- ============================================================
-- Projection Module - Alert Center read model
-- internal/projection/migrations/000002_alerts.up.sql
-- Database: wms_core
--
-- Alerts are projection/read-model records consumed by Alert Center and
-- Control Tower. They are created by alert rule workers, not by frontend
-- reads against transactional tables.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS projection;
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS projection.alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,

    alert_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,

    entity_type VARCHAR(80) NOT NULL,
    entity_id VARCHAR(120) NOT NULL,
    dedupe_key VARCHAR(220) NOT NULL,

    title VARCHAR(180) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    status VARCHAR(20) NOT NULL DEFAULT 'OPEN',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    dismissed_at TIMESTAMPTZ,
    last_triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    occurrence_count INT NOT NULL DEFAULT 1,

    CONSTRAINT chk_projection_alerts_type CHECK (alert_type IN (
        'LOW_STOCK',
        'CRITICAL_STOCK',
        'NEGATIVE_INVENTORY',
        'EXPIRING_INVENTORY',
        'BACKORDER_CREATED',
        'BACKORDER_AGING',
        'SLA_BREACH_RISK',
        'SLA_BREACHED',
        'SHIPMENT_DELAY',
        'SHIPMENT_EXCEPTION',
        'REPLENISHMENT_REQUIRED',
        'WAVE_STUCK',
        'PICKING_STUCK',
        'PACKING_STUCK',
        'FAILED_INTEGRATION',
        'FAILED_EVENT',
        'DLQ_MESSAGE',
        'WORKER_OFFLINE',
        'INVOICE_OVERDUE',
        'PAYMENT_OVERDUE'
    )),
    CONSTRAINT chk_projection_alerts_severity CHECK (severity IN (
        'INFO',
        'WARNING',
        'HIGH',
        'CRITICAL'
    )),
    CONSTRAINT chk_projection_alerts_status CHECK (status IN (
        'OPEN',
        'ACKNOWLEDGED',
        'RESOLVED',
        'DISMISSED'
    )),
    CONSTRAINT chk_projection_alerts_occurrence_count CHECK (occurrence_count > 0)
);

CREATE INDEX IF NOT EXISTS idx_projection_alerts_scope_status
    ON projection.alerts (tenant_id, warehouse_id, status, severity, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_projection_alerts_type_status
    ON projection.alerts (tenant_id, alert_type, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_projection_alerts_entity
    ON projection.alerts (tenant_id, warehouse_id, entity_type, entity_id);

CREATE UNIQUE INDEX IF NOT EXISTS ux_projection_alerts_active_dedupe
    ON projection.alerts (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key)
    WHERE status IN ('OPEN', 'ACKNOWLEDGED');
