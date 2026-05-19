-- Enterprise OMS lifecycle, billing, and document integrity hardening.
-- Constraints are NOT VALID so upgrades can run before historical data cleanup.

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_sales_orders_status_lifecycle') THEN
        ALTER TABLE oms.oms_sales_orders
            ADD CONSTRAINT chk_oms_sales_orders_status_lifecycle
            CHECK (order_status BETWEEN 0 AND 12) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_sales_orders_invoice_status') THEN
        ALTER TABLE oms.oms_sales_orders
            ADD CONSTRAINT chk_oms_sales_orders_invoice_status
            CHECK (invoice_status BETWEEN 0 AND 3) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_sales_orders_payment_status') THEN
        ALTER TABLE oms.oms_sales_orders
            ADD CONSTRAINT chk_oms_sales_orders_payment_status
            CHECK (payment_status BETWEEN 0 AND 3) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_sales_order_details_non_negative_qty') THEN
        ALTER TABLE oms.oms_sales_order_details
            ADD CONSTRAINT chk_oms_sales_order_details_non_negative_qty
            CHECK (
                ordered_qty > 0
                AND allocated_qty >= 0
                AND shipped_qty >= 0
                AND backorder_qty >= 0
            ) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_oms_sales_order_details_header') THEN
        ALTER TABLE oms.oms_sales_order_details
            ADD CONSTRAINT fk_oms_sales_order_details_header
            FOREIGN KEY (sales_order_id)
            REFERENCES oms.oms_sales_orders(id)
            ON DELETE CASCADE
            NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_oms_order_status_histories_header') THEN
        ALTER TABLE oms.oms_order_status_histories
            ADD CONSTRAINT fk_oms_order_status_histories_header
            FOREIGN KEY (sales_order_id)
            REFERENCES oms.oms_sales_orders(id)
            ON DELETE CASCADE
            NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_lifecycle
    ON oms.oms_sales_orders(tenant_id, order_status, approval_status, requested_ship_date);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_billing_queue
    ON oms.oms_sales_orders(tenant_id, invoice_status, payment_status, order_status)
    WHERE invoice_status IN (1, 2) OR payment_status = 1;

CREATE INDEX IF NOT EXISTS idx_oms_sales_order_details_line_lookup
    ON oms.oms_sales_order_details(tenant_id, sales_order_id, line_no);

CREATE INDEX IF NOT EXISTS idx_oms_allocations_order_warehouse
    ON oms.oms_allocations(tenant_id, sales_order_id, warehouse_id, allocation_status);
