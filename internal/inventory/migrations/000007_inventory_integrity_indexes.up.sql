-- Enterprise inventory integrity and query-path hardening.
-- These constraints are added as NOT VALID to avoid blocking upgrades with
-- existing operational data; validate them after data cleanup in production.

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_inv_balance_non_negative_qty'
    ) THEN
        ALTER TABLE inventory.inv_inventory_balance
            ADD CONSTRAINT chk_inv_balance_non_negative_qty
            CHECK (qty_on_hand >= 0 AND qty_allocated >= 0 AND qty_available >= 0) NOT VALID;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_inv_reservations_positive_qty'
    ) THEN
        ALTER TABLE inventory.inv_inventory_reservations
            ADD CONSTRAINT chk_inv_reservations_positive_qty
            CHECK (qty_reserved > 0) NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_inv_balance_allocation_strategy
    ON inventory.inv_inventory_balance (
        tenant_id,
        warehouse_id,
        product_id,
        inventory_status,
        expiry_date,
        updated_at
    )
    WHERE qty_available > 0;

CREATE INDEX IF NOT EXISTS idx_inv_movements_reference
    ON inventory.inv_inventory_movements (
        tenant_id,
        warehouse_id,
        reference_type,
        reference_id,
        created_at DESC
    );

CREATE INDEX IF NOT EXISTS idx_inv_movements_product_date
    ON inventory.inv_inventory_movements (
        tenant_id,
        warehouse_id,
        product_id,
        movement_date DESC
    );

CREATE INDEX IF NOT EXISTS idx_inv_reservations_reference
    ON inventory.inv_inventory_reservations (
        tenant_id,
        warehouse_id,
        source_document_type,
        source_document_id
    );
