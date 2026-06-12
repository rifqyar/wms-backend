-- ============================================================
-- RMA Batch 2 — Shipping tracking, Notes, Status History
-- internal/oms/migrations/000016_rma_batch2.up.sql
-- Database: wms_core
-- ============================================================

-- Add shipping tracking fields to return_orders
ALTER TABLE oms.oms_return_orders
    ADD COLUMN IF NOT EXISTS tracking_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS carrier VARCHAR(100),
    ADD COLUMN IF NOT EXISTS shipped_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_oms_return_orders_tracking
    ON oms.oms_return_orders(tenant_id, tracking_number)
    WHERE tracking_number IS NOT NULL;

-- RMA Notes table
CREATE TABLE IF NOT EXISTS oms.oms_return_order_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    return_order_id UUID NOT NULL,
    note_type VARCHAR(30) NOT NULL DEFAULT 'GENERAL',
    content TEXT NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (return_order_id) REFERENCES oms.oms_return_orders(id)
);

CREATE INDEX IF NOT EXISTS idx_oms_return_order_notes_tenant_order
    ON oms.oms_return_order_notes(tenant_id, return_order_id);

-- RMA Status History table
CREATE TABLE IF NOT EXISTS oms.oms_return_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    return_order_id UUID NOT NULL,
    old_status SMALLINT,
    new_status SMALLINT NOT NULL,
    remarks TEXT,
    changed_by UUID,
    changed_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (return_order_id) REFERENCES oms.oms_return_orders(id)
);

CREATE INDEX IF NOT EXISTS idx_oms_return_status_history_tenant_order
    ON oms.oms_return_status_history(tenant_id, return_order_id);