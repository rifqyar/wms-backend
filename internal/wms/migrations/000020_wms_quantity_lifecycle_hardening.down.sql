DROP INDEX IF EXISTS wms.idx_wms_outbound_details_qty_anomaly;
DROP INDEX IF EXISTS wms.idx_wms_outbound_headers_stuck_monitor;

ALTER TABLE IF EXISTS wms.wms_outbound_details
    DROP CONSTRAINT IF EXISTS chk_wms_outbound_details_qty_lifecycle;

ALTER TABLE IF EXISTS wms.wms_inbound_details
    DROP CONSTRAINT IF EXISTS chk_wms_inbound_details_qty_lifecycle;
