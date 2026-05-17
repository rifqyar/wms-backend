-- ============================================================
-- OMS Module - Intercompany document links
-- internal/oms/migrations/000005_intercompany_document_links.up.sql
-- Database: wms_core
--
-- Supports async PO -> SO orchestration traceability without creating
-- duplicate order tables.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

ALTER TABLE oms.oms_sales_orders
    ADD COLUMN IF NOT EXISTS linked_document_type VARCHAR(30),
    ADD COLUMN IF NOT EXISTS linked_document_id UUID,
    ADD COLUMN IF NOT EXISTS linked_document_no VARCHAR(50);

ALTER TABLE oms.oms_purchase_orders
    ADD COLUMN IF NOT EXISTS linked_document_type VARCHAR(30),
    ADD COLUMN IF NOT EXISTS linked_document_id UUID,
    ADD COLUMN IF NOT EXISTS linked_document_no VARCHAR(50);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_linked_doc
ON oms.oms_sales_orders(tenant_id, linked_document_type, linked_document_id);

CREATE INDEX IF NOT EXISTS idx_oms_purchase_orders_linked_doc
ON oms.oms_purchase_orders(tenant_id, linked_document_type, linked_document_id);
