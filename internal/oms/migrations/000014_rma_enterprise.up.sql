-- ============================================================
-- RMA Enterprise — Extend return_orders and return_order_details
-- internal/oms/migrations/000014_rma_enterprise.up.sql
-- Database: wms_core
-- ============================================================

-- oms_return_orders: add enterprise RMA columns
ALTER TABLE oms.oms_return_orders
    ADD COLUMN IF NOT EXISTS return_type SMALLINT DEFAULT 1,
    ADD COLUMN IF NOT EXISTS shipment_id UUID,
    ADD COLUMN IF NOT EXISTS reason_code SMALLINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS requested_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS received_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;

-- Expand return_status constraint to support full RMA lifecycle (0-10)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_return_orders_status') THEN
        ALTER TABLE oms.oms_return_orders DROP CONSTRAINT chk_oms_return_orders_status;
    END IF;
    ALTER TABLE oms.oms_return_orders
        ADD CONSTRAINT chk_oms_return_orders_status
        CHECK (return_status BETWEEN 0 AND 10);
END $$;

-- oms_return_order_details: add enterprise columns
ALTER TABLE oms.oms_return_order_details
    ADD COLUMN IF NOT EXISTS ordered_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS shipped_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS accepted_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS rejected_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS disposition_code SMALLINT,
    ADD COLUMN IF NOT EXISTS reason_code SMALLINT;

-- Indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_oms_return_orders_tenant_status
    ON oms.oms_return_orders(tenant_id, return_status);
CREATE INDEX IF NOT EXISTS idx_oms_return_orders_tenant_customer
    ON oms.oms_return_orders(tenant_id, customer_id);
CREATE INDEX IF NOT EXISTS idx_oms_return_orders_tenant_sales_order
    ON oms.oms_return_orders(tenant_id, sales_order_id);
CREATE INDEX IF NOT EXISTS idx_oms_return_order_details_return_order
    ON oms.oms_return_order_details(tenant_id, return_order_id);