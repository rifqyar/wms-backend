ALTER TABLE inventory.inv_inventory_reservations
    ADD COLUMN IF NOT EXISTS source_bin_id UUID;

CREATE INDEX IF NOT EXISTS idx_inv_reservations_source_bin
    ON inventory.inv_inventory_reservations(tenant_id, warehouse_id, source_document_id, source_bin_id)
    WHERE source_bin_id IS NOT NULL;
