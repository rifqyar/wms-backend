-- ============================================================
-- TMS Module - Yard & Dock Management Batch 2
-- Yard slot and dock door master data
-- ============================================================

CREATE TABLE IF NOT EXISTS tms.tms_yard_slots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    slot_code VARCHAR(50) NOT NULL,
    slot_type VARCHAR(30) NOT NULL DEFAULT 'GENERAL',
    status VARCHAR(30) NOT NULL DEFAULT 'AVAILABLE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, warehouse_id, slot_code)
);

CREATE TABLE IF NOT EXISTS tms.tms_dock_doors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    dock_code VARCHAR(50) NOT NULL,
    dock_type VARCHAR(30) NOT NULL DEFAULT 'DUAL',
    status VARCHAR(30) NOT NULL DEFAULT 'AVAILABLE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, warehouse_id, dock_code)
);

CREATE INDEX IF NOT EXISTS idx_tms_yard_slots_wh_status
ON tms.tms_yard_slots (tenant_id, warehouse_id, status);

CREATE INDEX IF NOT EXISTS idx_tms_yard_slots_wh_type
ON tms.tms_yard_slots (tenant_id, warehouse_id, slot_type);

CREATE INDEX IF NOT EXISTS idx_tms_dock_doors_wh_status
ON tms.tms_dock_doors (tenant_id, warehouse_id, status);

CREATE INDEX IF NOT EXISTS idx_tms_dock_doors_wh_type
ON tms.tms_dock_doors (tenant_id, warehouse_id, dock_type);
