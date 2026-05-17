DROP INDEX IF EXISTS inventory.idx_inv_reservations_source_bin;

ALTER TABLE inventory.inv_inventory_reservations
    DROP COLUMN IF EXISTS source_bin_id;
