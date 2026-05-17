-- ============================================================
-- WMS Module — Enterprise Outbound Execution Schema Migration
-- internal/wms/migrations/000011_wms_outbound_enterprise.up.sql
-- Database: wms_core
--
-- Extends existing WMS outbound tables with enterprise-grade
-- allocation, wave planning, picking orchestration, packing,
-- VAS, dispatch, approvals, and exception tracking capabilities.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS wms;

-- ---- Allocation Strategy Preferences -------------------------------------
-- Hierarchical: product > category > tenant > system default
CREATE TABLE IF NOT EXISTS wms.wms_allocation_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    scope_level SMALLINT NOT NULL DEFAULT 0, -- 0=tenant, 1=category, 2=product
    category_id UUID,
    product_id UUID,
    allocation_strategy SMALLINT NOT NULL DEFAULT 2, -- 1=FEFO, 2=FIFO, 3=LIFO
    allow_partial_allocation BOOLEAN NOT NULL DEFAULT TRUE,
    respect_hold BOOLEAN NOT NULL DEFAULT TRUE,
    respect_expiry BOOLEAN NOT NULL DEFAULT TRUE,
    min_shelf_life_days INT DEFAULT 0,
    priority_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_alloc_pref_tenant_wh_scope
    ON wms.wms_allocation_preferences(tenant_id, warehouse_id, scope_level, COALESCE(category_id, '00000000-0000-0000-0000-000000000000'), COALESCE(product_id, '00000000-0000-0000-0000-000000000000'));

CREATE INDEX IF NOT EXISTS idx_wms_alloc_pref_product
    ON wms.wms_allocation_preferences(tenant_id, warehouse_id, product_id)
    WHERE product_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_alloc_pref_category
    ON wms.wms_allocation_preferences(tenant_id, warehouse_id, category_id)
    WHERE category_id IS NOT NULL AND product_id IS NULL;

-- ---- Extend Outbound Headers with outbound lifecycle fields ---------------
ALTER TABLE wms.wms_outbound_headers
    ADD COLUMN IF NOT EXISTS outbound_type SMALLINT DEFAULT 1, -- 1=sales_order, 2=transfer, 3=manual
    ADD COLUMN IF NOT EXISTS priority SMALLINT DEFAULT 3, -- 1=urgent, 2=high, 3=normal, 4=low
    ADD COLUMN IF NOT EXISTS approval_status SMALLINT DEFAULT 0, -- 0=not_required, 1=pending, 2=approved, 3=rejected
    ADD COLUMN IF NOT EXISTS confirmed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS confirmed_by UUID,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_by UUID,
    ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_by UUID,
    ADD COLUMN IF NOT EXISTS cancel_reason TEXT,
    ADD COLUMN IF NOT EXISTS wave_id UUID,
    ADD COLUMN IF NOT EXISTS carrier_id UUID,
    ADD COLUMN IF NOT EXISTS dock_door_id UUID,
    ADD COLUMN IF NOT EXISTS staging_area VARCHAR(50),
    ADD COLUMN IF NOT EXISTS reference_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS notes TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_wms_outbound_headers_tenant_wh_status
    ON wms.wms_outbound_headers(tenant_id, warehouse_id, outbound_status);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_headers_wave
    ON wms.wms_outbound_headers(tenant_id, wave_id)
    WHERE wave_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_outbound_headers_carrier
    ON wms.wms_outbound_headers(tenant_id, carrier_id)
    WHERE carrier_id IS NOT NULL;

-- ---- Extend Outbound Details with batch/serial/expiry allocation ---------
ALTER TABLE wms.wms_outbound_details
    ADD COLUMN IF NOT EXISTS batch_no VARCHAR(50) DEFAULT '',
    ADD COLUMN IF NOT EXISTS serial_no VARCHAR(100) DEFAULT '',
    ADD COLUMN IF NOT EXISTS expiry_date DATE,
    ADD COLUMN IF NOT EXISTS source_bin_id UUID,
    ADD COLUMN IF NOT EXISTS line_status SMALLINT DEFAULT 0, -- 0=open, 1=allocated, 2=partial, 3=picked, 4=packed, 5=shipped, 8=cancelled, 9=on_hold
    ADD COLUMN IF NOT EXISTS allocation_strategy SMALLINT,
    ADD COLUMN IF NOT EXISTS allocation_id UUID;

CREATE INDEX IF NOT EXISTS idx_wms_outbound_details_status
    ON wms.wms_outbound_details(tenant_id, line_status);

-- ---- Extend Waves with grouping criteria ---------------------------------
ALTER TABLE wms.wms_waves
    ADD COLUMN IF NOT EXISTS grouping_criteria JSONB,
    ADD COLUMN IF NOT EXISTS priority SMALLINT DEFAULT 3,
    ADD COLUMN IF NOT EXISTS planned_ship_date TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS carrier_route VARCHAR(100),
    ADD COLUMN IF NOT EXISTS temperature_class VARCHAR(20),
    ADD COLUMN IF NOT EXISTS total_orders INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_lines INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS created_by UUID,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_wms_waves_tenant_wh_status
    ON wms.wms_waves(tenant_id, warehouse_id, wave_status);

-- ---- Load Plans ----------------------------------------------------------
CREATE TABLE IF NOT EXISTS wms.wms_load_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    load_plan_no VARCHAR(50) NOT NULL,
    wave_id UUID NOT NULL,
    carrier_id UUID,
    vehicle_no VARCHAR(50),
    dock_door_id UUID,
    staging_area VARCHAR(50),
    load_sequence INT DEFAULT 0,
    load_status SMALLINT DEFAULT 0, -- 0=planned, 1=loading, 2=loaded, 3=departed
    planned_departure TIMESTAMPTZ,
    actual_departure TIMESTAMPTZ,
    extension_data JSONB,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, load_plan_no)
);

CREATE INDEX IF NOT EXISTS idx_wms_load_plans_wave
    ON wms.wms_load_plans(tenant_id, wave_id);

CREATE INDEX IF NOT EXISTS idx_wms_load_plans_tenant_wh_status
    ON wms.wms_load_plans(tenant_id, warehouse_id, load_status);

-- ---- Load Plan Details (link outbounds to load plan) ---------------------
CREATE TABLE IF NOT EXISTS wms.wms_load_plan_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    load_plan_id UUID NOT NULL,
    outbound_header_id UUID NOT NULL,
    load_sequence INT DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_wms_load_plan_details_load
    ON wms.wms_load_plan_details(load_plan_id);

-- ---- Extend Picking with wave & assignment tracking ----------------------
ALTER TABLE wms.wms_picking
    ADD COLUMN IF NOT EXISTS wave_id UUID,
    ADD COLUMN IF NOT EXISTS assigned_to UUID,
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS total_lines INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS picked_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS short_qty NUMERIC(18,4) DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_wms_picking_wave
    ON wms.wms_picking(tenant_id, wave_id)
    WHERE wave_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_picking_tenant_wh_status
    ON wms.wms_picking(tenant_id, warehouse_id, picking_status);

-- ---- Extend Picking Details with denial tracking -------------------------
ALTER TABLE wms.wms_picking_details
    ADD COLUMN IF NOT EXISTS target_bin_id UUID,
    ADD COLUMN IF NOT EXISTS confirmed_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS short_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS denial_reason VARCHAR(100),
    ADD COLUMN IF NOT EXISTS confirmed_at TIMESTAMPTZ;

-- ---- Extend Replenishments with task assignment & status tracking ---------
ALTER TABLE wms.wms_replenishments
    ADD COLUMN IF NOT EXISTS outbound_header_id UUID,
    ADD COLUMN IF NOT EXISTS picking_id UUID,
    ADD COLUMN IF NOT EXISTS assigned_to UUID,
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS reference_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS notes TEXT;

CREATE INDEX IF NOT EXISTS idx_wms_replenishments_tenant_wh_status
    ON wms.wms_replenishments(tenant_id, warehouse_id, replenishment_status);

CREATE INDEX IF NOT EXISTS idx_wms_replenishments_outbound
    ON wms.wms_replenishments(tenant_id, outbound_header_id)
    WHERE outbound_header_id IS NOT NULL;

-- ---- Extend Packing with cartonization metadata --------------------------
ALTER TABLE wms.wms_packing
    ADD COLUMN IF NOT EXISTS carton_count INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS pallet_count INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_weight NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_volume NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS weight_uom VARCHAR(10) DEFAULT 'KG',
    ADD COLUMN IF NOT EXISTS volume_uom VARCHAR(10) DEFAULT 'M3',
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_wms_packing_tenant_wh_status
    ON wms.wms_packing(tenant_id, warehouse_id, packing_status);

-- ---- Extend Packing Details with weight/volume per item -------------------
ALTER TABLE wms.wms_packing_details
    ADD COLUMN IF NOT EXISTS weight NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS volume NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS batch_no VARCHAR(50) DEFAULT '',
    ADD COLUMN IF NOT EXISTS serial_no VARCHAR(100) DEFAULT '';

-- ---- Extend Shipments with dock, staging, label metadata -----------------
ALTER TABLE wms.wms_shipments
    ADD COLUMN IF NOT EXISTS dock_door_id UUID,
    ADD COLUMN IF NOT EXISTS staging_area VARCHAR(50),
    ADD COLUMN IF NOT EXISTS load_plan_id UUID,
    ADD COLUMN IF NOT EXISTS tracking_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS label_data JSONB,
    ADD COLUMN IF NOT EXISTS label_generated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS dispatched_by UUID,
    ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_wms_shipments_tenant_wh_status
    ON wms.wms_shipments(tenant_id, warehouse_id, shipment_status);

-- ---- Extend VAS Orders with outbound reference ---------------------------
ALTER TABLE wms.wms_vas_orders
    ADD COLUMN IF NOT EXISTS outbound_header_id UUID,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_wms_vas_orders_outbound
    ON wms.wms_vas_orders(tenant_id, outbound_header_id)
    WHERE outbound_header_id IS NOT NULL;

-- ---- Outbound Approvals --------------------------------------------------
CREATE TABLE IF NOT EXISTS wms.wms_outbound_approvals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    outbound_header_id UUID NOT NULL,
    approval_type SMALLINT NOT NULL DEFAULT 1, -- 1=release, 2=dispatch, 3=cancellation
    approval_status SMALLINT NOT NULL DEFAULT 0, -- 0=pending, 1=approved, 2=rejected
    requested_by UUID,
    requested_at TIMESTAMPTZ DEFAULT NOW(),
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    rejected_by UUID,
    rejected_at TIMESTAMPTZ,
    remarks TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_approvals_outbound
    ON wms.wms_outbound_approvals(tenant_id, outbound_header_id);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_approvals_status
    ON wms.wms_outbound_approvals(tenant_id, approval_status)
    WHERE approval_status = 0;

-- ---- Outbound Exceptions (pick denial, shortage, etc.) ------------------
CREATE TABLE IF NOT EXISTS wms.wms_outbound_exceptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    exception_no VARCHAR(50) NOT NULL,
    exception_type SMALLINT NOT NULL, -- 1=shortage, 2=pick_denial, 3=quality_hold, 4=damaged, 5=other
    source_type SMALLINT NOT NULL DEFAULT 1, -- 1=picking, 2=packing, 3=vas, 4=dispatch
    source_id UUID NOT NULL,
    outbound_header_id UUID,
    product_id UUID,
    product_code VARCHAR(50),
    bin_id UUID,
    expected_qty NUMERIC(18,4),
    actual_qty NUMERIC(18,4) DEFAULT 0,
    exception_status SMALLINT NOT NULL DEFAULT 0, -- 0=open, 1=resolved, 2=cancelled
    resolution VARCHAR(50),
    resolved_by UUID,
    resolved_at TIMESTAMPTZ,
    remarks TEXT,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, exception_no)
);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_exceptions_tenant_wh
    ON wms.wms_outbound_exceptions(tenant_id, warehouse_id, exception_status);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_exceptions_outbound
    ON wms.wms_outbound_exceptions(tenant_id, outbound_header_id)
    WHERE outbound_header_id IS NOT NULL;

-- ---- Shipping Labels ------------------------------------------------------
CREATE TABLE IF NOT EXISTS wms.wms_shipping_labels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    shipment_id UUID NOT NULL,
    label_no VARCHAR(50) NOT NULL,
    label_type SMALLINT NOT NULL DEFAULT 1, -- 1=shipping, 2=package, 3=pallet
    carrier_code VARCHAR(50),
    tracking_no VARCHAR(100),
    label_format VARCHAR(10) DEFAULT 'PDF',
    label_data JSONB,
    generated_by UUID,
    generated_at TIMESTAMPTZ DEFAULT NOW(),
    printed_at TIMESTAMPTZ,
    UNIQUE(tenant_id, label_no)
);

CREATE INDEX IF NOT EXISTS idx_wms_shipping_labels_shipment
    ON wms.wms_shipping_labels(tenant_id, shipment_id);