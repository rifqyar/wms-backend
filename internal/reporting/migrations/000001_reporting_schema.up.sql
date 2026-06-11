-- ============================================================
-- Reporting Module - Enterprise Reporting Read Models
-- internal/reporting/migrations/000001_reporting_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS reporting;

CREATE TABLE IF NOT EXISTS reporting.report_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    report_code VARCHAR(100) NOT NULL,
    report_name VARCHAR(150) NOT NULL,
    report_category VARCHAR(50) NOT NULL,
    description TEXT,
    default_filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    default_sort JSONB NOT NULL DEFAULT '{}'::jsonb,
    supported_formats JSONB NOT NULL DEFAULT '["csv","xlsx"]'::jsonb,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, report_code)
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_report_definitions_system_code
    ON reporting.report_definitions(report_code)
    WHERE tenant_id IS NULL;

CREATE TABLE IF NOT EXISTS reporting.report_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    report_definition_id UUID,
    report_code VARCHAR(100) NOT NULL,
    report_name VARCHAR(150),
    as_of_date DATE,
    date_from DATE,
    date_to DATE,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    daily_cutoff_time TIME,
    filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    sort JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'COMPLETED',
    total_rows BIGINT NOT NULL DEFAULT 0,
    aggregate_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message TEXT,
    requested_by UUID,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_report_runs_tenant_code_created
    ON reporting.report_runs(tenant_id, report_code, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_report_runs_tenant_warehouse_created
    ON reporting.report_runs(tenant_id, warehouse_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_report_runs_as_of
    ON reporting.report_runs(tenant_id, report_code, as_of_date DESC);

CREATE TABLE IF NOT EXISTS reporting.report_exports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    report_run_id UUID REFERENCES reporting.report_runs(id) ON DELETE SET NULL,
    report_code VARCHAR(100) NOT NULL,
    export_format VARCHAR(20) NOT NULL,
    export_status VARCHAR(30) NOT NULL DEFAULT 'QUEUED',
    job_id UUID,
    file_id UUID,
    file_name VARCHAR(255),
    file_path TEXT,
    mime_type VARCHAR(100),
    file_size BIGINT,
    requested_filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message TEXT,
    requested_by UUID,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    downloaded_at TIMESTAMPTZ,
    downloaded_by UUID
);

CREATE INDEX IF NOT EXISTS idx_report_exports_tenant_status
    ON reporting.report_exports(tenant_id, export_status, requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_report_exports_job
    ON reporting.report_exports(tenant_id, job_id);
CREATE INDEX IF NOT EXISTS idx_report_exports_run
    ON reporting.report_exports(tenant_id, report_run_id);

CREATE TABLE IF NOT EXISTS reporting.report_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    report_code VARCHAR(100),
    action VARCHAR(80) NOT NULL,
    reference_type VARCHAR(80),
    reference_id UUID,
    actor_id UUID,
    request_id VARCHAR(100),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_report_audit_logs_tenant_created
    ON reporting.report_audit_logs(tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_report_audit_logs_reference
    ON reporting.report_audit_logs(tenant_id, reference_type, reference_id);

CREATE TABLE IF NOT EXISTS reporting.ar_aging_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    report_run_id UUID REFERENCES reporting.report_runs(id) ON DELETE CASCADE,
    as_of_date DATE NOT NULL,
    customer_id UUID,
    customer_code VARCHAR(50),
    customer_name VARCHAR(150),
    invoice_id UUID NOT NULL,
    invoice_no VARCHAR(50) NOT NULL,
    order_no VARCHAR(50),
    invoice_status VARCHAR(30),
    currency_code VARCHAR(3) NOT NULL DEFAULT 'IDR',
    invoice_date DATE,
    due_date DATE,
    days_outstanding INT NOT NULL DEFAULT 0,
    original_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    outstanding_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    current_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_1_30_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_31_60_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_61_90_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_over_90_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    source_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ar_aging_snapshots_tenant_asof
    ON reporting.ar_aging_snapshots(tenant_id, as_of_date DESC, customer_code);
CREATE INDEX IF NOT EXISTS idx_ar_aging_snapshots_run
    ON reporting.ar_aging_snapshots(tenant_id, report_run_id);
CREATE INDEX IF NOT EXISTS idx_ar_aging_snapshots_invoice
    ON reporting.ar_aging_snapshots(tenant_id, invoice_id);

CREATE TABLE IF NOT EXISTS reporting.ap_aging_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID,
    report_run_id UUID REFERENCES reporting.report_runs(id) ON DELETE CASCADE,
    as_of_date DATE NOT NULL,
    supplier_id UUID,
    supplier_code VARCHAR(50),
    supplier_name VARCHAR(150),
    vendor_bill_id UUID NOT NULL,
    bill_no VARCHAR(50) NOT NULL,
    supplier_invoice_no VARCHAR(80),
    po_no VARCHAR(50),
    bill_status VARCHAR(30),
    matching_status VARCHAR(30),
    currency_code VARCHAR(3) NOT NULL DEFAULT 'IDR',
    bill_date DATE,
    due_date DATE,
    days_outstanding INT NOT NULL DEFAULT 0,
    original_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    outstanding_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    current_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_1_30_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_31_60_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_61_90_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    bucket_over_90_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    source_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ap_aging_snapshots_tenant_asof
    ON reporting.ap_aging_snapshots(tenant_id, as_of_date DESC, supplier_code);
CREATE INDEX IF NOT EXISTS idx_ap_aging_snapshots_run
    ON reporting.ap_aging_snapshots(tenant_id, report_run_id);
CREATE INDEX IF NOT EXISTS idx_ap_aging_snapshots_bill
    ON reporting.ap_aging_snapshots(tenant_id, vendor_bill_id);

CREATE TABLE IF NOT EXISTS reporting.inventory_aging_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    report_run_id UUID REFERENCES reporting.report_runs(id) ON DELETE CASCADE,
    as_of_date DATE NOT NULL,
    product_id UUID NOT NULL,
    product_code VARCHAR(80),
    product_name VARCHAR(150),
    category_code VARCHAR(80),
    bin_location_id UUID,
    bin_code VARCHAR(50),
    batch_no VARCHAR(50),
    serial_no VARCHAR(100),
    inventory_status SMALLINT,
    first_received_at TIMESTAMPTZ,
    last_movement_at TIMESTAMPTZ,
    age_days INT NOT NULL DEFAULT 0,
    qty_on_hand NUMERIC(18,4) NOT NULL DEFAULT 0,
    current_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_1_30_days NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_31_60_days NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_61_90_days NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_over_90_days NUMERIC(18,4) NOT NULL DEFAULT 0,
    source_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inventory_aging_snapshots_tenant_asof
    ON reporting.inventory_aging_snapshots(tenant_id, warehouse_id, as_of_date DESC);
CREATE INDEX IF NOT EXISTS idx_inventory_aging_snapshots_product
    ON reporting.inventory_aging_snapshots(tenant_id, warehouse_id, product_id, as_of_date DESC);
CREATE INDEX IF NOT EXISTS idx_inventory_aging_snapshots_slow_moving
    ON reporting.inventory_aging_snapshots(tenant_id, warehouse_id, as_of_date DESC, qty_over_90_days DESC);
CREATE INDEX IF NOT EXISTS idx_inventory_aging_snapshots_run
    ON reporting.inventory_aging_snapshots(tenant_id, report_run_id);

CREATE TABLE IF NOT EXISTS reporting.worker_productivity_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    report_run_id UUID REFERENCES reporting.report_runs(id) ON DELETE CASCADE,
    operational_date DATE NOT NULL,
    date_from TIMESTAMPTZ NOT NULL,
    date_to TIMESTAMPTZ NOT NULL,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    daily_cutoff_time TIME,
    user_id UUID NOT NULL,
    user_code VARCHAR(80),
    user_name VARCHAR(150),
    task_type SMALLINT,
    tasks_assigned INT NOT NULL DEFAULT 0,
    tasks_completed INT NOT NULL DEFAULT 0,
    tasks_cancelled INT NOT NULL DEFAULT 0,
    expected_duration_secs NUMERIC(12,2) NOT NULL DEFAULT 0,
    actual_duration_secs NUMERIC(12,2) NOT NULL DEFAULT 0,
    avg_task_duration_secs NUMERIC(10,2) NOT NULL DEFAULT 0,
    total_active_hours NUMERIC(10,2) NOT NULL DEFAULT 0,
    productivity_pct NUMERIC(7,2) NOT NULL DEFAULT 0,
    utilization_pct NUMERIC(7,2) NOT NULL DEFAULT 0,
    accuracy_pct NUMERIC(7,2) NOT NULL DEFAULT 0,
    source_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_worker_productivity_snapshots_tenant_day
    ON reporting.worker_productivity_snapshots(tenant_id, warehouse_id, operational_date DESC);
CREATE INDEX IF NOT EXISTS idx_worker_productivity_snapshots_user
    ON reporting.worker_productivity_snapshots(tenant_id, warehouse_id, user_id, operational_date DESC);
CREATE INDEX IF NOT EXISTS idx_worker_productivity_snapshots_run
    ON reporting.worker_productivity_snapshots(tenant_id, report_run_id);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_report_runs_status') THEN
        ALTER TABLE reporting.report_runs
            ADD CONSTRAINT chk_report_runs_status
            CHECK (status IN ('QUEUED', 'RUNNING', 'COMPLETED', 'FAILED', 'CANCELLED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_report_exports_status') THEN
        ALTER TABLE reporting.report_exports
            ADD CONSTRAINT chk_report_exports_status
            CHECK (export_status IN ('QUEUED', 'RUNNING', 'COMPLETED', 'FAILED', 'CANCELLED', 'EXPIRED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_report_exports_format') THEN
        ALTER TABLE reporting.report_exports
            ADD CONSTRAINT chk_report_exports_format
            CHECK (export_format IN ('csv', 'xlsx', 'pdf')) NOT VALID;
    END IF;
END $$;

