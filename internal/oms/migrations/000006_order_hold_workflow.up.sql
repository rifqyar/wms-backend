-- ============================================================
-- OMS Module - Enterprise order hold workflow support
-- internal/oms/migrations/000006_order_hold_workflow.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

ALTER TABLE oms.oms_order_holds
    ADD COLUMN IF NOT EXISTS previous_status SMALLINT,
    ADD COLUMN IF NOT EXISTS release_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_oms_order_holds_active
ON oms.oms_order_holds(tenant_id, sales_order_id)
WHERE released_at IS NULL;
