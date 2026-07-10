-- Sprint 5: harden OMS order and return quantity lifecycle invariants.
-- Constraints are NOT VALID so existing data can be audited, cleaned, and
-- validated before the database starts enforcing historical rows.

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_oms_sales_order_details_qty_lifecycle'
          AND conrelid = 'oms.oms_sales_order_details'::regclass
    ) THEN
        ALTER TABLE oms.oms_sales_order_details
            ADD CONSTRAINT chk_oms_sales_order_details_qty_lifecycle
            CHECK (
                ordered_qty > 0
                AND COALESCE(allocated_qty, 0) >= 0
                AND COALESCE(shipped_qty, 0) >= 0
                AND COALESCE(delivered_qty, 0) >= 0
                AND COALESCE(cancelled_qty, 0) >= 0
                AND COALESCE(backorder_qty, 0) >= 0
                AND COALESCE(allocated_qty, 0) <= ordered_qty
                AND COALESCE(shipped_qty, 0) <= ordered_qty
                AND COALESCE(delivered_qty, 0) <= ordered_qty
                AND COALESCE(cancelled_qty, 0) <= ordered_qty
                AND COALESCE(backorder_qty, 0) <= ordered_qty
            ) NOT VALID;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_oms_return_order_details_qty_lifecycle'
          AND conrelid = 'oms.oms_return_order_details'::regclass
    ) THEN
        ALTER TABLE oms.oms_return_order_details
            ADD CONSTRAINT chk_oms_return_order_details_qty_lifecycle
            CHECK (
                return_qty > 0
                AND COALESCE(received_qty, 0) >= 0
                AND COALESCE(accepted_qty, 0) >= 0
                AND COALESCE(rejected_qty, 0) >= 0
                AND COALESCE(received_qty, 0) <= return_qty
                AND COALESCE(accepted_qty, 0) <= COALESCE(received_qty, 0)
                AND COALESCE(rejected_qty, 0) <= COALESCE(received_qty, 0)
                AND COALESCE(accepted_qty, 0) + COALESCE(rejected_qty, 0) <= COALESCE(received_qty, 0)
            ) NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_stuck_monitor
    ON oms.oms_sales_orders (
        tenant_id,
        warehouse_id,
        order_status,
        created_at
    )
    WHERE order_status IN (2, 3, 4, 5, 6, 8, 14, 15);

CREATE INDEX IF NOT EXISTS idx_oms_sales_order_details_qty_anomaly
    ON oms.oms_sales_order_details (
        tenant_id,
        sales_order_id
    )
    WHERE COALESCE(allocated_qty, 0) > ordered_qty
       OR COALESCE(shipped_qty, 0) > ordered_qty
       OR COALESCE(delivered_qty, 0) > ordered_qty
       OR COALESCE(cancelled_qty, 0) > ordered_qty
       OR COALESCE(backorder_qty, 0) > ordered_qty;
