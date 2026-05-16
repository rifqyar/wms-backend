-- ============================================================
-- OMS Module - Soft allocation line linkage
-- internal/oms/migrations/000004_soft_allocation_line_links.up.sql
-- Database: wms_core
--
-- OMS allocation is ATP / warehouse-level soft allocation only.
-- Bin, batch, serial, and task-level hard allocation remain WMS concerns.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

ALTER TABLE oms.oms_allocations
    ADD COLUMN IF NOT EXISTS sales_order_detail_id UUID,
    ADD COLUMN IF NOT EXISTS outbound_header_id UUID,
    ADD COLUMN IF NOT EXISTS backorder_qty NUMERIC(18,4) NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_oms_allocations_sales_order_detail
ON oms.oms_allocations(tenant_id, sales_order_detail_id);

CREATE INDEX IF NOT EXISTS idx_oms_allocations_active_atp
ON oms.oms_allocations(tenant_id, warehouse_id, product_id, allocation_status);

CREATE INDEX IF NOT EXISTS idx_oms_allocations_outbound_header
ON oms.oms_allocations(tenant_id, outbound_header_id);
