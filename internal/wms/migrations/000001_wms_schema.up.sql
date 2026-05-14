-- ============================================================
-- WMS Module — Warehouse Execution Schema Migration
-- internal/wms/migrations/000001_wms_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS wms;

CREATE TABLE IF NOT EXISTS wms.wms_inbound_headers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    inbound_no VARCHAR(50) NOT NULL,
    inbound_type SMALLINT NOT NULL,
    inbound_status SMALLINT NOT NULL DEFAULT 0,
    supplier_id UUID,
    arrival_date TIMESTAMPTZ,
    extension_data JSONB,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, inbound_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_inbound_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    inbound_header_id UUID NOT NULL,
    line_no INT NOT NULL,
    product_id UUID NOT NULL,
    expected_qty NUMERIC(18,4) NOT NULL,
    received_qty NUMERIC(18,4) DEFAULT 0,
    batch_no VARCHAR(50),
    serial_no VARCHAR(100),
    expiry_date DATE,
    extension_data JSONB
);

CREATE TABLE IF NOT EXISTS wms.wms_outbound_headers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    outbound_no VARCHAR(50) NOT NULL,
    outbound_status SMALLINT NOT NULL DEFAULT 0,
    customer_id UUID,
    shipment_date TIMESTAMPTZ,
    extension_data JSONB,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, outbound_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_outbound_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    outbound_header_id UUID NOT NULL,
    line_no INT NOT NULL,
    product_id UUID NOT NULL,
    ordered_qty NUMERIC(18,4) NOT NULL,
    picked_qty NUMERIC(18,4) DEFAULT 0,
    shipped_qty NUMERIC(18,4) DEFAULT 0,
    extension_data JSONB
);

CREATE TABLE IF NOT EXISTS wms.wms_receiving (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    inbound_header_id UUID NOT NULL,
    receiving_no VARCHAR(50) NOT NULL,
    receiving_status SMALLINT NOT NULL DEFAULT 0,
    received_by UUID,
    received_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, receiving_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_putaway (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    putaway_no VARCHAR(50) NOT NULL,
    putaway_status SMALLINT NOT NULL DEFAULT 0,
    source_bin_id UUID,
    target_bin_id UUID,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, putaway_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_picking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    picking_no VARCHAR(50) NOT NULL,
    outbound_header_id UUID NOT NULL,
    picking_status SMALLINT NOT NULL DEFAULT 0,
    picked_by UUID,
    picked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, picking_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_packing (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    packing_no VARCHAR(50) NOT NULL,
    outbound_header_id UUID NOT NULL,
    packing_status SMALLINT NOT NULL DEFAULT 0,
    packed_by UUID,
    packed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, packing_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_receiving_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    receiving_id UUID NOT NULL,
    inbound_detail_id UUID NOT NULL,
    product_id UUID NOT NULL,
    received_qty NUMERIC(18,4) NOT NULL,
    damaged_qty NUMERIC(18,4) DEFAULT 0,
    rejected_qty NUMERIC(18,4) DEFAULT 0,
    batch_no VARCHAR(50) DEFAULT '',
    serial_no VARCHAR(100) DEFAULT '',
    expiry_date DATE,
    source_bin_id UUID,
    extension_data JSONB
);

CREATE TABLE IF NOT EXISTS wms.wms_putaway_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    putaway_id UUID NOT NULL,
    product_id UUID NOT NULL,
    source_bin_id UUID NOT NULL,
    target_bin_id UUID NOT NULL,
    qty NUMERIC(18,4) NOT NULL,
    batch_no VARCHAR(50) DEFAULT '',
    serial_no VARCHAR(100) DEFAULT '',
    putaway_status SMALLINT DEFAULT 0
);

CREATE TABLE IF NOT EXISTS wms.wms_picking_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    picking_id UUID NOT NULL,
    outbound_detail_id UUID NOT NULL,
    product_id UUID NOT NULL,
    source_bin_id UUID NOT NULL,
    picked_qty NUMERIC(18,4) NOT NULL,
    batch_no VARCHAR(50) DEFAULT '',
    serial_no VARCHAR(100) DEFAULT '',
    picked_by UUID,
    picked_at TIMESTAMPTZ,
    line_status SMALLINT DEFAULT 0
);

CREATE TABLE IF NOT EXISTS wms.wms_packing_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    packing_id UUID NOT NULL,
    outbound_detail_id UUID NOT NULL,
    product_id UUID NOT NULL,
    packed_qty NUMERIC(18,4) NOT NULL,
    carton_no VARCHAR(50),
    pallet_no VARCHAR(50),
    packed_by UUID,
    packed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS wms.wms_shipments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    shipment_no VARCHAR(50) NOT NULL,
    outbound_header_id UUID NOT NULL,
    shipment_status SMALLINT DEFAULT 0,
    carrier_id UUID,
    vehicle_no VARCHAR(50),
    driver_name VARCHAR(100),
    departure_time TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, shipment_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_shipment_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    shipment_id UUID NOT NULL,
    outbound_detail_id UUID NOT NULL,
    shipped_qty NUMERIC(18,4) NOT NULL
);

CREATE TABLE IF NOT EXISTS wms.wms_waves (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    wave_no VARCHAR(50) NOT NULL,
    wave_status SMALLINT DEFAULT 0,
    wave_type SMALLINT,
    released_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, wave_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_wave_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    wave_id UUID NOT NULL,
    outbound_header_id UUID NOT NULL
);

CREATE TABLE IF NOT EXISTS wms.wms_replenishments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    replenishment_no VARCHAR(50) NOT NULL,
    replenishment_status SMALLINT DEFAULT 0,
    source_bin_id UUID NOT NULL,
    target_bin_id UUID NOT NULL,
    product_id UUID NOT NULL,
    qty NUMERIC(18,4) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, replenishment_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_inventory_holds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    batch_no VARCHAR(50) DEFAULT '',
    serial_no VARCHAR(100) DEFAULT '',
    hold_reason TEXT,
    hold_status SMALLINT DEFAULT 1,
    qty NUMERIC(18,4),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wms.wms_docks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    dock_code VARCHAR(50) NOT NULL,
    dock_type SMALLINT,
    is_active BOOLEAN DEFAULT TRUE,
    UNIQUE(tenant_id, warehouse_id, dock_code)
);

CREATE TABLE IF NOT EXISTS wms.wms_asn (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    asn_no VARCHAR(50) NOT NULL,
    supplier_id UUID,
    expected_arrival TIMESTAMPTZ,
    asn_status SMALLINT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, asn_no)
);

CREATE TABLE IF NOT EXISTS wms.wms_handling_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    hu_no VARCHAR(50) NOT NULL,
    hu_type SMALLINT,
    parent_hu_id UUID,
    current_bin_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, hu_no)
);
