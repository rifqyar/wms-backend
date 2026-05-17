DROP INDEX IF EXISTS wms.idx_wms_picking_extension_gin;

ALTER TABLE wms.wms_picking
    DROP COLUMN IF EXISTS extension_data;
