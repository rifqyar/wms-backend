ALTER TABLE oms.oms_sales_order_details
    ADD COLUMN IF NOT EXISTS delivered_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cancelled_qty NUMERIC(18,4) NOT NULL DEFAULT 0;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_sales_orders_status_lifecycle') THEN
        ALTER TABLE oms.oms_sales_orders DROP CONSTRAINT chk_oms_sales_orders_status_lifecycle;
    END IF;
    ALTER TABLE oms.oms_sales_orders
        ADD CONSTRAINT chk_oms_sales_orders_status_lifecycle
        CHECK (order_status BETWEEN 0 AND 15);

    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_sales_orders_payment_status') THEN
        ALTER TABLE oms.oms_sales_orders DROP CONSTRAINT chk_oms_sales_orders_payment_status;
    END IF;
    ALTER TABLE oms.oms_sales_orders
        ADD CONSTRAINT chk_oms_sales_orders_payment_status
        CHECK (payment_status BETWEEN 0 AND 4);
END $$;

CREATE INDEX IF NOT EXISTS idx_oms_sales_order_open_backorders
    ON oms.oms_sales_order_details(tenant_id, sales_order_id, product_id)
    WHERE backorder_qty > 0 OR ordered_qty > delivered_qty + cancelled_qty;
