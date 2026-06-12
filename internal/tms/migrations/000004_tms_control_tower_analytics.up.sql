-- ============================================================
-- TMS Module - Yard & Dock Management Batch 6
-- Control Tower and Yard Analytics CQRS projections
-- ============================================================

CREATE SCHEMA IF NOT EXISTS projection;

ALTER TABLE projection.alerts
DROP CONSTRAINT IF EXISTS chk_projection_alerts_type;

ALTER TABLE projection.alerts
ADD CONSTRAINT chk_projection_alerts_type CHECK (alert_type IN (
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
    'PAYMENT_OVERDUE',
    'TRUCK_WAITING_TOO_LONG',
    'DOCK_CONGESTION',
    'MISSED_APPOINTMENT',
    'DOCK_OVERUTILIZED',
    'CARRIER_DELAY',
    'YARD_CAPACITY_HIGH'
));

CREATE TABLE IF NOT EXISTS projection.yard_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    total_slots INT NOT NULL DEFAULT 0,
    available_slots INT NOT NULL DEFAULT 0,
    occupied_slots INT NOT NULL DEFAULT 0,
    reserved_slots INT NOT NULL DEFAULT 0,
    unavailable_slots INT NOT NULL DEFAULT 0,
    active_appointments INT NOT NULL DEFAULT 0,
    waiting_trucks INT NOT NULL DEFAULT 0,
    loading_trucks INT NOT NULL DEFAULT 0,
    unloading_trucks INT NOT NULL DEFAULT 0,
    drop_hook_trailers INT NOT NULL DEFAULT 0,
    yard_occupancy_pct NUMERIC(8,2) NOT NULL DEFAULT 0,
    avg_wait_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.dock_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    total_doors INT NOT NULL DEFAULT 0,
    available_doors INT NOT NULL DEFAULT 0,
    occupied_doors INT NOT NULL DEFAULT 0,
    reserved_doors INT NOT NULL DEFAULT 0,
    unavailable_doors INT NOT NULL DEFAULT 0,
    assigned_trucks INT NOT NULL DEFAULT 0,
    loading_trucks INT NOT NULL DEFAULT 0,
    unloading_trucks INT NOT NULL DEFAULT 0,
    queue_length INT NOT NULL DEFAULT 0,
    dock_utilization_pct NUMERIC(8,2) NOT NULL DEFAULT 0,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.appointment_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    appointment_date DATE NOT NULL,
    appointment_type VARCHAR(20) NOT NULL,
    status VARCHAR(30) NOT NULL,
    total_count INT NOT NULL DEFAULT 0,
    on_time_count INT NOT NULL DEFAULT 0,
    delayed_count INT NOT NULL DEFAULT 0,
    avg_checkin_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    avg_wait_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    avg_loading_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    avg_unloading_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, appointment_date, appointment_type, status)
);

CREATE TABLE IF NOT EXISTS projection.carrier_performance (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    carrier_id UUID NOT NULL,
    carrier_code VARCHAR(50) NOT NULL,
    carrier_name VARCHAR(150) NOT NULL,
    total_appointments INT NOT NULL DEFAULT 0,
    on_time_count INT NOT NULL DEFAULT 0,
    delayed_count INT NOT NULL DEFAULT 0,
    on_time_pct NUMERIC(8,2) NOT NULL DEFAULT 0,
    delay_pct NUMERIC(8,2) NOT NULL DEFAULT 0,
    avg_wait_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    avg_loading_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    avg_unloading_minutes NUMERIC(12,2) NOT NULL DEFAULT 0,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, carrier_id)
);

CREATE INDEX IF NOT EXISTS idx_projection_appointment_summary_scope_date
    ON projection.appointment_summary (tenant_id, warehouse_id, appointment_date DESC);

CREATE INDEX IF NOT EXISTS idx_projection_carrier_performance_scope_ontime
    ON projection.carrier_performance (tenant_id, warehouse_id, on_time_pct DESC);
