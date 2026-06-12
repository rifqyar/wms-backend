-- Dashboard command-center CQRS read models.
-- These tables are populated by projection workers/batch jobs and consumed by
-- /api/v1/dashboard/* endpoints. Payload columns intentionally hold shaped
-- read-model JSON so the dashboard never needs transactional table access.

CREATE SCHEMA IF NOT EXISTS projection;
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS projection.dashboard_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    role_scope VARCHAR(50) NOT NULL DEFAULT 'tenant_owner',
    kpis JSONB NOT NULL DEFAULT '[]'::jsonb,
    warehouse_health JSONB NOT NULL DEFAULT '{}'::jsonb,
    order_health JSONB NOT NULL DEFAULT '{}'::jsonb,
    platform_health JSONB NOT NULL DEFAULT '{}'::jsonb,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, role_scope)
);

CREATE TABLE IF NOT EXISTS projection.inventory_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    total_sku INT NOT NULL DEFAULT 0,
    available_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    allocated_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    quarantine_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    expiring_soon INT NOT NULL DEFAULT 0,
    low_stock_items INT NOT NULL DEFAULT 0,
    dead_stock INT NOT NULL DEFAULT 0,
    inventory_value NUMERIC(18,4) NOT NULL DEFAULT 0,
    status_breakdown JSONB NOT NULL DEFAULT '[]'::jsonb,
    trend JSONB NOT NULL DEFAULT '[]'::jsonb,
    aging JSONB NOT NULL DEFAULT '[]'::jsonb,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.fulfillment_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    inbound JSONB NOT NULL DEFAULT '[]'::jsonb,
    outbound JSONB NOT NULL DEFAULT '[]'::jsonb,
    sales_orders JSONB NOT NULL DEFAULT '[]'::jsonb,
    purchase_orders JSONB NOT NULL DEFAULT '[]'::jsonb,
    fulfillment_trend JSONB NOT NULL DEFAULT '[]'::jsonb,
    order_aging JSONB NOT NULL DEFAULT '[]'::jsonb,
    open_sales_orders INT NOT NULL DEFAULT 0,
    open_purchase_orders INT NOT NULL DEFAULT 0,
    fill_rate NUMERIC(8,2) NOT NULL DEFAULT 0,
    sla_compliance NUMERIC(8,2) NOT NULL DEFAULT 0,
    backorders INT NOT NULL DEFAULT 0,
    backorder_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    backorder_value NUMERIC(18,4) NOT NULL DEFAULT 0,
    top_backordered_sku VARCHAR(100) NOT NULL DEFAULT '',
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.shipment_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    pipeline JSONB NOT NULL DEFAULT '[]'::jsonb,
    ready_to_dispatch INT NOT NULL DEFAULT 0,
    departed INT NOT NULL DEFAULT 0,
    in_transit INT NOT NULL DEFAULT 0,
    delivered INT NOT NULL DEFAULT 0,
    delayed INT NOT NULL DEFAULT 0,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.billing_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    open_invoices INT NOT NULL DEFAULT 0,
    due_today INT NOT NULL DEFAULT 0,
    overdue_invoices INT NOT NULL DEFAULT 0,
    total_receivable NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid INT NOT NULL DEFAULT 0,
    revenue_today NUMERIC(18,4) NOT NULL DEFAULT 0,
    invoice_summary JSONB NOT NULL DEFAULT '[]'::jsonb,
    ar_aging JSONB NOT NULL DEFAULT '[]'::jsonb,
    collection_trend JSONB NOT NULL DEFAULT '[]'::jsonb,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.replenishment_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    open_tasks INT NOT NULL DEFAULT 0,
    critical_tasks INT NOT NULL DEFAULT 0,
    reserve_bin_shortages INT NOT NULL DEFAULT 0,
    workload JSONB NOT NULL DEFAULT '[]'::jsonb,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id)
);

CREATE TABLE IF NOT EXISTS projection.worker_productivity (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    user_id UUID NOT NULL,
    worker_name VARCHAR(150) NOT NULL DEFAULT '',
    role VARCHAR(30) NOT NULL,
    tasks_completed INT NOT NULL DEFAULT 0,
    picks_per_hour NUMERIC(10,2) NOT NULL DEFAULT 0,
    lines_per_hour NUMERIC(10,2) NOT NULL DEFAULT 0,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, user_id, role)
);

CREATE TABLE IF NOT EXISTS projection.system_health (
    tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    worker_heartbeat JSONB NOT NULL DEFAULT '[]'::jsonb,
    outbox_queue INT NOT NULL DEFAULT 0,
    dlq_queue INT NOT NULL DEFAULT 0,
    failed_jobs INT NOT NULL DEFAULT 0,
    event_throughput INT NOT NULL DEFAULT 0,
    platform_health VARCHAR(20) NOT NULL DEFAULT 'UNKNOWN',
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id)
);

CREATE TABLE IF NOT EXISTS projection.dashboard_activity_feed (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    event_type VARCHAR(80) NOT NULL,
    title VARCHAR(180) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    severity VARCHAR(20) NOT NULL DEFAULT 'info',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_dashboard_activity_feed_scope
    ON projection.dashboard_activity_feed(tenant_id, warehouse_id, occurred_at DESC);
