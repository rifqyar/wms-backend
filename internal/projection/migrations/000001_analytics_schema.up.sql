-- ============================================================
-- Projection Module — Analytics Projections Schema Migration
-- internal/projection/migrations/000001_analytics_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS projection;

-- Warehouse Daily KPI
CREATE TABLE IF NOT EXISTS projection.warehouse_daily_kpi (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    record_date DATE NOT NULL,
    receiving_volume NUMERIC(18,4) DEFAULT 0,
    putaway_volume NUMERIC(18,4) DEFAULT 0,
    cross_dock_volume NUMERIC(18,4) DEFAULT 0,
    avg_putaway_time_mins NUMERIC(10,2) DEFAULT 0,
    dock_utilization_pct NUMERIC(5,2) DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, record_date)
);

-- Worker Daily Productivity
CREATE TABLE IF NOT EXISTS projection.worker_daily_productivity (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    user_id UUID NOT NULL,
    record_date DATE NOT NULL,
    tasks_completed INT DEFAULT 0,
    avg_task_duration_secs NUMERIC(10,2) DEFAULT 0,
    total_active_hours NUMERIC(10,2) DEFAULT 0,
    expected_duration_secs NUMERIC(12,2) DEFAULT 0,
    actual_duration_secs NUMERIC(12,2) DEFAULT 0,
    travel_time_secs NUMERIC(12,2) DEFAULT 0,
    productivity_pct NUMERIC(7,2) DEFAULT 0,
    utilization_pct NUMERIC(7,2) DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, user_id, record_date)
);

-- Supplier Performance
CREATE TABLE IF NOT EXISTS projection.supplier_performance (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    total_deliveries INT DEFAULT 0,
    on_time_deliveries INT DEFAULT 0,
    total_items_received NUMERIC(18,4) DEFAULT 0,
    total_items_rejected NUMERIC(18,4) DEFAULT 0,
    qc_rejection_rate_pct NUMERIC(5,2) DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, supplier_id)
);

-- Bin Heatmap
CREATE TABLE IF NOT EXISTS projection.bin_heatmap (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    bin_id UUID NOT NULL,
    total_picks INT DEFAULT 0,
    total_putaways INT DEFAULT 0,
    last_activity_date TIMESTAMPTZ,
    heat_score NUMERIC(10,2) DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, bin_id)
);

-- Product ABC Analysis
CREATE TABLE IF NOT EXISTS projection.product_abc_analysis (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    movement_frequency INT DEFAULT 0,
    volume_turnover NUMERIC(18,4) DEFAULT 0,
    category_class VARCHAR(1) NOT NULL DEFAULT 'C',
    calculated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, product_id)
);

-- Inventory Aging
CREATE TABLE IF NOT EXISTS projection.inventory_aging (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    qty_0_to_30_days NUMERIC(18,4) DEFAULT 0,
    qty_31_to_60_days NUMERIC(18,4) DEFAULT 0,
    qty_61_to_90_days NUMERIC(18,4) DEFAULT 0,
    qty_over_90_days NUMERIC(18,4) DEFAULT 0,
    calculated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, product_id)
);
