DROP INDEX IF EXISTS wms.idx_wms_alloc_pref_shortage_behavior;

ALTER TABLE wms.wms_allocation_preferences
    DROP COLUMN IF EXISTS shortage_behavior;
