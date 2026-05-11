-- ============================================================
-- WMS Module — Cross-Docking Schema Migration
-- internal/wms/migrations/000003_wms_crossdock.up.sql
-- Database: wms_core
-- ============================================================

CREATE TABLE IF NOT EXISTS wms.wms_crossdock_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    inbound_detail_id UUID NOT NULL,
    sales_order_detail_id UUID NOT NULL,
    product_id UUID NOT NULL,
    crossdock_qty NUMERIC(18,4) NOT NULL,
    crossdock_status SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    executed_at TIMESTAMPTZ,
    UNIQUE(tenant_id, inbound_detail_id, sales_order_detail_id)
);

-- Extend wms_inbound_details to track quantities already flagged for cross-dock
-- so they aren't standard putaway'd.
ALTER TABLE wms.wms_inbound_details ADD COLUMN IF NOT EXISTS crossdock_qty NUMERIC(18,4) DEFAULT 0;
