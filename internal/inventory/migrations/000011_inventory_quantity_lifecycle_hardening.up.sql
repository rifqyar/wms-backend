-- Sprint 5: harden inventory quantity lifecycle invariants.
-- Constraints are NOT VALID so existing production data can be cleaned and
-- validated in a controlled maintenance window.

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_inv_balance_available_lte_on_hand'
          AND conrelid = 'inventory.inv_inventory_balance'::regclass
    ) THEN
        ALTER TABLE inventory.inv_inventory_balance
            ADD CONSTRAINT chk_inv_balance_available_lte_on_hand
            CHECK (qty_available <= qty_on_hand) NOT VALID;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_inv_balance_allocated_lte_on_hand'
          AND conrelid = 'inventory.inv_inventory_balance'::regclass
    ) THEN
        ALTER TABLE inventory.inv_inventory_balance
            ADD CONSTRAINT chk_inv_balance_allocated_lte_on_hand
            CHECK (qty_allocated <= qty_on_hand) NOT VALID;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_inv_cycle_count_qty_non_negative'
          AND conrelid = 'inventory.inv_cycle_count_details'::regclass
    ) THEN
        ALTER TABLE inventory.inv_cycle_count_details
            ADD CONSTRAINT chk_inv_cycle_count_qty_non_negative
            CHECK (
                (expected_qty IS NULL OR expected_qty >= 0)
                AND (counted_qty IS NULL OR counted_qty >= 0)
            ) NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_inv_balance_quantity_anomaly
    ON inventory.inv_inventory_balance (
        tenant_id,
        warehouse_id,
        updated_at DESC
    )
    WHERE qty_on_hand < 0
       OR qty_allocated < 0
       OR qty_available < 0
       OR qty_available > qty_on_hand
       OR qty_allocated > qty_on_hand;
