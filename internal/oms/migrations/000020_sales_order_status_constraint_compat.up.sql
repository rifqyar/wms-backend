DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'chk_oms_sales_orders_status_lifecycle'
          AND conrelid = 'oms.oms_sales_orders'::regclass
    ) THEN
        ALTER TABLE oms.oms_sales_orders
            DROP CONSTRAINT chk_oms_sales_orders_status_lifecycle;
    END IF;

    ALTER TABLE oms.oms_sales_orders
        ADD CONSTRAINT chk_oms_sales_orders_status_lifecycle
        CHECK (order_status BETWEEN 0 AND 15);
END $$;

