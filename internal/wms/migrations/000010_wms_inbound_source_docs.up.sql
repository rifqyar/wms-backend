-- ============================================================
-- WMS Module — Add source document columns to inbound headers
-- internal/wms/migrations/000010_wms_inbound_source_docs.up.sql
-- Database: wms_core
--
-- Adds: purchase_order_id, return_order_id
-- These nullable UUID columns link inbound shipments to their
-- source purchase orders (PO type) or return orders (Return type).
-- Idempotent: uses ADD COLUMN IF NOT EXISTS (PostgreSQL 9.6+).
-- ============================================================

ALTER TABLE wms.wms_inbound_headers ADD COLUMN IF NOT EXISTS purchase_order_id UUID;
ALTER TABLE wms.wms_inbound_headers ADD COLUMN IF NOT EXISTS return_order_id UUID;