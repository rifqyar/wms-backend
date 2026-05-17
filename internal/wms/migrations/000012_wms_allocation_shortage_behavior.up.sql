-- Explicit outbound allocation shortage behavior.
-- 1=partial allocation, 2=backorder, 3=split allocated/backorder lines, 4=block allocation
ALTER TABLE wms.wms_allocation_preferences
    ADD COLUMN IF NOT EXISTS shortage_behavior SMALLINT NOT NULL DEFAULT 2;

CREATE INDEX IF NOT EXISTS idx_wms_alloc_pref_shortage_behavior
    ON wms.wms_allocation_preferences(tenant_id, warehouse_id, shortage_behavior)
    WHERE is_active = true;
