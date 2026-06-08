-- Stock adjustment approval workflow compatibility.
ALTER TABLE inventory.inv_inventory_adjustments
    ADD COLUMN IF NOT EXISTS submitted_by UUID,
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS posted_by UUID,
    ADD COLUMN IF NOT EXISTS posted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_inv_adjustments_scope_status
    ON inventory.inv_inventory_adjustments(tenant_id, warehouse_id, adjustment_status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_inv_adjustment_details_header
    ON inventory.inv_inventory_adjustment_details(tenant_id, adjustment_id);
