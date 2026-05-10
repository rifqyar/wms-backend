-- ============================================================
-- WMS Module — Putaway Exception Schema Migration
-- internal/wms/migrations/000004_wms_putaway_exception.up.sql
-- Database: wms_core
-- ============================================================

CREATE TABLE IF NOT EXISTS wms.wms_bin_denials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    task_id UUID NOT NULL,
    putaway_detail_id UUID NOT NULL,
    bin_id UUID NOT NULL,
    product_id UUID NOT NULL,
    user_id UUID NOT NULL,
    reason_code VARCHAR(50) NOT NULL,
    remarks TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_bin_denials_task ON wms.wms_bin_denials(tenant_id, task_id);
