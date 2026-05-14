-- ============================================================
-- WMS Module — Remove source document columns from inbound headers
-- internal/wms/migrations/000010_wms_inbound_source_docs.down.sql
-- Database: wms_core
-- ============================================================

ALTER TABLE wms.wms_inbound_headers DROP COLUMN IF EXISTS return_order_id;
ALTER TABLE wms.wms_inbound_headers DROP COLUMN IF EXISTS purchase_order_id;