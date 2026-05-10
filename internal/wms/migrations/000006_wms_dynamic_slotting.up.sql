-- ============================================================
-- WMS Module — Dynamic Slotting & Congestion Migration
-- internal/wms/migrations/000006_wms_dynamic_slotting.up.sql
-- Database: wms_core
-- ============================================================

CREATE TABLE IF NOT EXISTS wms.wms_aisle_congestion (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    aisle VARCHAR(50) NOT NULL,
    active_forklifts INT NOT NULL DEFAULT 0,
    congestion_score FLOAT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_aisle_congestion_aisle ON wms.wms_aisle_congestion(tenant_id, warehouse_id, aisle);

CREATE TABLE IF NOT EXISTS wms.wms_bin_statistics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    bin_id UUID NOT NULL,
    movement_velocity FLOAT NOT NULL DEFAULT 0,
    abc_classification VARCHAR(10) NOT NULL DEFAULT 'C',
    last_recalculated TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_bin_statistics_bin ON wms.wms_bin_statistics(tenant_id, warehouse_id, bin_id);

-- Normally, hazmat and temp data would be in master.ms_products. 
-- Since we don't have access to modify the exact master schema right now, 
-- we will mock it in the rule engine logic or we could add an extension table here.
-- For now, we will add an extension table for product slotting attributes.
CREATE TABLE IF NOT EXISTS wms.wms_product_slotting_attributes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    product_id UUID NOT NULL,
    is_hazmat BOOLEAN DEFAULT false,
    hazmat_class VARCHAR(50),
    min_temperature FLOAT,
    max_temperature FLOAT,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_product_slot_attr_prod ON wms.wms_product_slotting_attributes(tenant_id, product_id);
