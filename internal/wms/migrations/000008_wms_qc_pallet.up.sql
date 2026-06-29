-- ============================================================
-- WMS Module — Advanced QC & Partial Pallet Migration
-- internal/wms/migrations/000008_wms_qc_pallet.up.sql
-- Database: wms_core
-- ============================================================
-- QC Rules: Supplier-specific, dynamic inspection percentages
CREATE TABLE
    IF NOT EXISTS wms.wms_qc_rules (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        tenant_id UUID NOT NULL,
        warehouse_id UUID NOT NULL,
        supplier_id UUID,
        product_id UUID,
        rule_name VARCHAR(100) NOT NULL,
        sampling_percentage FLOAT NOT NULL DEFAULT 100,
        min_sample_qty INT NOT NULL DEFAULT 1,
        is_active BOOLEAN DEFAULT true,
        priority INT NOT NULL DEFAULT 0,
        created_at TIMESTAMPTZ DEFAULT NOW (),
        updated_at TIMESTAMPTZ DEFAULT NOW ()
    );

CREATE INDEX IF NOT EXISTS idx_wms_qc_rules_lookup ON wms.wms_qc_rules (tenant_id, warehouse_id, supplier_id, product_id);

-- QC Samples: Individual sample records generated from QC rules
CREATE TABLE
    IF NOT EXISTS wms.wms_qc_samples (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        tenant_id UUID NOT NULL,
        warehouse_id UUID NOT NULL,
        receiving_id UUID NOT NULL,
        product_id UUID NOT NULL,
        total_qty FLOAT NOT NULL,
        sample_qty FLOAT NOT NULL,
        inspected_qty FLOAT NOT NULL DEFAULT 0,
        passed_qty FLOAT NOT NULL DEFAULT 0,
        failed_qty FLOAT NOT NULL DEFAULT 0,
        status SMALLINT NOT NULL DEFAULT 0,
        inspected_by UUID,
        created_at TIMESTAMPTZ DEFAULT NOW (),
        updated_at TIMESTAMPTZ DEFAULT NOW ()
    );

CREATE INDEX IF NOT EXISTS idx_wms_qc_samples_recv ON wms.wms_qc_samples (tenant_id, receiving_id);

-- Handling Units (LPN): License Plate Numbers for partial/mixed pallets
CREATE TABLE
    IF NOT EXISTS wms.wms_handling_units (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        tenant_id UUID NOT NULL,
        warehouse_id UUID NOT NULL,
        lpn_code VARCHAR(50) NOT NULL,
        hu_type SMALLINT NOT NULL DEFAULT 1,
        bin_id UUID,
        status SMALLINT NOT NULL DEFAULT 0,
        parent_hu_id UUID,
        created_at TIMESTAMPTZ DEFAULT NOW (),
        updated_at TIMESTAMPTZ DEFAULT NOW ()
    );

ALTER TABLE wms.wms_handling_units
ADD COLUMN IF NOT EXISTS lpn_code VARCHAR(50) NOT NULL;

ALTER TABLE wms.wms_handling_units
ADD COLUMN IF NOT EXISTS status SMALLINT NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_handling_units_lpn ON wms.wms_handling_units (tenant_id, lpn_code);

-- Handling Unit Contents: SKU line items on a pallet/HU
CREATE TABLE
    IF NOT EXISTS wms.wms_hu_contents (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        tenant_id UUID NOT NULL,
        hu_id UUID NOT NULL,
        product_id UUID NOT NULL,
        qty FLOAT NOT NULL,
        lot_no VARCHAR(50),
        expiry_date DATE,
        created_at TIMESTAMPTZ DEFAULT NOW ()
    );

CREATE INDEX IF NOT EXISTS idx_wms_hu_contents_hu ON wms.wms_hu_contents (hu_id);
