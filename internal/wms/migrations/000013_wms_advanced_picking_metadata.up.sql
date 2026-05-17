ALTER TABLE wms.wms_picking
    ADD COLUMN IF NOT EXISTS extension_data JSONB;

CREATE INDEX IF NOT EXISTS idx_wms_picking_extension_gin
    ON wms.wms_picking USING GIN (extension_data);
