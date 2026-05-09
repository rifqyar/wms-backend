-- ============================================================
-- OMS Module — Order Management Schema Migration
-- internal/oms/migrations/000001_oms_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

CREATE TABLE IF NOT EXISTS oms_sales_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    order_no VARCHAR(50) NOT NULL,
    customer_id UUID NOT NULL,
    order_status SMALLINT NOT NULL DEFAULT 0,
    order_date TIMESTAMPTZ NOT NULL,
    requested_ship_date TIMESTAMPTZ,
    priority_level SMALLINT DEFAULT 1,
    extension_data JSONB,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, order_no)
);
alter table oms_sales_orders add column delivery_address JSONB;
alter table oms_sales_orders add column billing_address JSONB;
alter table oms_sales_orders add column invoice_status SMALLINT DEFAULT 0;
alter table oms_sales_orders add column payment_status SMALLINT DEFAULT 0;
alter table oms_sales_orders add column sla_deadline TIMESTAMPTZ;
alter table oms_sales_orders add column order_type SMALLINT;

CREATE TABLE IF NOT EXISTS oms_sales_order_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    sales_order_id UUID NOT NULL,
    line_no INT NOT NULL,
    product_id UUID NOT NULL,
    ordered_qty NUMERIC(18,4) NOT NULL,
    allocated_qty NUMERIC(18,4) DEFAULT 0,
    shipped_qty NUMERIC(18,4) DEFAULT 0,
    extension_data JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
alter table oms_sales_order_details add column backorder_qty NUMERIC(18,4) DEFAULT 0;
alter table oms_sales_order_details add column line_status smallint default 0;
alter table oms_sales_order_details add column product_snapshot JSONB;
ALTER TABLE oms.oms_sales_order_details
ADD COLUMN unit_price NUMERIC(18,4) DEFAULT 0,
ADD COLUMN tax_amount NUMERIC(18,4) DEFAULT 0,
ADD COLUMN discount_amount NUMERIC(18,4) DEFAULT 0;

CREATE TABLE IF NOT EXISTS oms.oms_purchase_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    po_no VARCHAR(50) NOT NULL,
    supplier_id UUID NOT NULL,
    po_status SMALLINT NOT NULL DEFAULT 0,
    order_date TIMESTAMPTZ NOT NULL,
    expected_arrival_date TIMESTAMPTZ,
    extension_data JSONB,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, po_no)
);
alter table oms_purchase_orders add column delivery_address JSONB;
alter table oms_purchase_orders add column billing_address JSONB;

CREATE TABLE IF NOT EXISTS oms.oms_purchase_order_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    purchase_order_id UUID NOT NULL,
    line_no INT NOT NULL,
    product_id UUID NOT NULL,
    ordered_qty NUMERIC(18,4) NOT NULL,
    received_qty NUMERIC(18,4) DEFAULT 0,
    extension_data JSONB
);
alter table oms_purchase_order_details add column line_status smallint default 0;

CREATE TABLE IF NOT EXISTS oms.oms_allocations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    sales_order_id UUID NOT NULL,
    product_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    allocated_qty NUMERIC(18,4) NOT NULL,
    allocation_status SMALLINT NOT NULL DEFAULT 0,
    allocated_at TIMESTAMPTZ DEFAULT NOW()
);

alter table oms_allocations add column allocation_strategy smallint;
alter table oms_allocations add column allocation_priority INT;

CREATE TABLE IF NOT EXISTS oms.oms_order_status_histories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    sales_order_id UUID NOT NULL,
    old_status SMALLINT,
    new_status SMALLINT NOT NULL,
    remarks TEXT,
    changed_by UUID,
    changed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS oms.oms_shipments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    shipment_no VARCHAR(50) NOT NULL,
    sales_order_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    shipment_status SMALLINT NOT NULL DEFAULT 0,
    planned_ship_date TIMESTAMPTZ,
    actual_ship_date TIMESTAMPTZ,
    carrier_id UUID,
    tracking_no VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, shipment_no)
);

CREATE TABLE IF NOT EXISTS oms.oms_shipment_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    shipment_id UUID NOT NULL,
    sales_order_detail_id UUID NOT NULL,
    shipped_qty NUMERIC(18,4) NOT NULL
);

CREATE TABLE IF NOT EXISTS oms.oms_order_holds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    sales_order_id UUID NOT NULL,
    hold_type SMALLINT NOT NULL,
    hold_reason TEXT,
    released_by UUID,
    released_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS oms.oms_order_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    sales_order_id UUID NOT NULL,
    event_type VARCHAR(100),
    event_payload JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS oms.oms_return_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    return_no VARCHAR(50) NOT NULL,
    sales_order_id UUID,
    customer_id UUID NOT NULL,
    return_status SMALLINT DEFAULT 0,
    return_reason TEXT,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, return_no)
);

CREATE TABLE IF NOT EXISTS oms.oms_return_order_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    return_order_id UUID NOT NULL,
    sales_order_detail_id UUID,
    product_id UUID NOT NULL,
    return_qty NUMERIC(18,4) NOT NULL,
    received_qty NUMERIC(18,4) DEFAULT 0,
    return_condition SMALLINT,
    line_status SMALLINT DEFAULT 0
);