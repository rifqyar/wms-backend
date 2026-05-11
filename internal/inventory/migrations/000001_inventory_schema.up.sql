-- ============================================================
-- Inventory Module — Inventory Schema Migration
-- internal/inventory/migrations/000001_inventory_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS inventory;
CREATE SCHEMA IF NOT EXISTS projection;

CREATE TABLE IF NOT EXISTS inv_inventory_balance (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    bin_location_id UUID NOT NULL,
    inventory_status SMALLINT NOT NULL DEFAULT 1,
    batch_no VARCHAR(50),
    serial_no VARCHAR(100),
    owner_id UUID,
    qty_on_hand NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_allocated NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_available NUMERIC(18,4) NOT NULL DEFAULT 0,
    expiry_date DATE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (
        tenant_id,
        warehouse_id,
        product_id,
        bin_location_id,
        inventory_status,
        batch_no,
        serial_no
    )
);

CREATE INDEX IF NOT EXISTS idx_inventory_balance_lookup
ON inventory.inv_inventory_balance (
    tenant_id,
    warehouse_id,
    product_id
);

CREATE TABLE IF NOT EXISTS inv_inventory_movements (
    id UUID NOT NULL DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    movement_no VARCHAR(50) NOT NULL,
    movement_type SMALLINT NOT NULL,
    reference_type SMALLINT NOT NULL,
    reference_id UUID NOT NULL,
    product_id UUID NOT NULL,
    source_bin_id UUID,
    target_bin_id UUID,
    inventory_status SMALLINT NOT NULL DEFAULT 1,
    batch_no VARCHAR(50),
    serial_no VARCHAR(100),
    qty NUMERIC(18,4) NOT NULL,
    uom VARCHAR(20) NOT NULL,
    movement_date TIMESTAMPTZ NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(id, created_at)
)
PARTITION BY RANGE(created_at);

CREATE TABLE IF NOT EXISTS inv_inventory_movements_2026_05
PARTITION OF inv_inventory_movements
FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');



CREATE INDEX IF NOT EXISTS idx_inv_movements_tenant_product
ON inv_inventory_balance(tenant_id, product_id);

CREATE INDEX IF NOT EXISTS idx_inv_movements_wh_product
ON inv_inventory_balance(tenant_id, warehouse_id, product_id);

CREATE INDEX IF NOT EXISTS idx_inv_movements_batch
ON inv_inventory_balance(batch_no);

CREATE INDEX IF NOT EXISTS idx_inv_movements_serial
ON inv_inventory_balance(serial_no);

CREATE TABLE IF NOT EXISTS inventory.inv_inventory_statuses (
    id SMALLINT PRIMARY KEY,
    status_code VARCHAR(30) NOT NULL UNIQUE,
    status_name VARCHAR(50) NOT NULL,
    is_available BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS inventory.inv_inventory_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    source_document_type SMALLINT NOT NULL,
    source_document_id UUID NOT NULL,
    qty_reserved NUMERIC(18,4) NOT NULL,
    batch_no VARCHAR(50) NOT NULL DEFAULT '',
    serial_no VARCHAR(100) NOT NULL DEFAULT '',
    expiry_date DATE,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS inventory.inv_inventory_adjustments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    adjustment_no VARCHAR(50) NOT NULL,
    adjustment_type SMALLINT NOT NULL,
    adjustment_reason TEXT,
    adjustment_status SMALLINT NOT NULL DEFAULT 0,
    created_by UUID,
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, adjustment_no)
);

CREATE TABLE IF NOT EXISTS inventory.inv_inventory_adjustment_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    adjustment_id UUID NOT NULL,
    product_id UUID NOT NULL,
    bin_location_id UUID NOT NULL,
    batch_no VARCHAR(50) DEFAULT '',
    serial_no VARCHAR(100) DEFAULT '',
    qty_before NUMERIC(18,4),
    qty_after NUMERIC(18,4),
    qty_adjustment NUMERIC(18,4),
    remarks TEXT
);

CREATE TABLE IF NOT EXISTS inventory.inv_cycle_counts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    cycle_count_no VARCHAR(50) NOT NULL,
    count_status SMALLINT NOT NULL DEFAULT 0,
    scheduled_date DATE,
    counted_by UUID,
    approved_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, cycle_count_no)
);

CREATE TABLE IF NOT EXISTS inventory.inv_cycle_count_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    cycle_count_id UUID NOT NULL,
    product_id UUID NOT NULL,
    bin_location_id UUID NOT NULL,
    expected_qty NUMERIC(18,4),
    counted_qty NUMERIC(18,4),
    variance_qty NUMERIC(18,4)
);

CREATE TABLE IF NOT EXISTS projection.stock_summary (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    qty_on_hand NUMERIC(18,4),
    qty_allocated NUMERIC(18,4),
    qty_available NUMERIC(18,4),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (
        tenant_id,
        warehouse_id,
        product_id
    )
);

CREATE TABLE IF NOT EXISTS projection.order_summary (
    tenant_id UUID NOT NULL,
    sales_order_id UUID NOT NULL,
    total_items INT,
    total_qty NUMERIC(18,4),
    shipped_qty NUMERIC(18,4),
    order_status SMALLINT,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (
        tenant_id,
        sales_order_id
    )
);

CREATE TABLE IF NOT EXISTS projection.inventory_availability (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    qty_on_hand NUMERIC(18,4) DEFAULT 0,
    qty_allocated NUMERIC(18,4) DEFAULT 0,
    qty_available NUMERIC(18,4) DEFAULT 0,
    qty_inbound NUMERIC(18,4) DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (
        tenant_id,
        warehouse_id,
        product_id
    )
);