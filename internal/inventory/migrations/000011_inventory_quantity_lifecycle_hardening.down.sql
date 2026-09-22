DROP INDEX IF EXISTS inventory.idx_inv_balance_quantity_anomaly;

ALTER TABLE IF EXISTS inventory.inv_cycle_count_details
    DROP CONSTRAINT IF EXISTS chk_inv_cycle_count_qty_non_negative;

ALTER TABLE IF EXISTS inventory.inv_inventory_balance
    DROP CONSTRAINT IF EXISTS chk_inv_balance_allocated_lte_on_hand,
    DROP CONSTRAINT IF EXISTS chk_inv_balance_available_lte_on_hand;
