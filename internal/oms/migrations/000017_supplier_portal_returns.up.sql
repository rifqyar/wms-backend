ALTER TABLE oms.oms_return_orders
    ADD COLUMN IF NOT EXISTS supplier_id UUID,
    ADD COLUMN IF NOT EXISTS purchase_order_id UUID,
    ADD COLUMN IF NOT EXISTS disposition VARCHAR(80);

CREATE INDEX IF NOT EXISTS idx_oms_return_orders_supplier
    ON oms.oms_return_orders(tenant_id, supplier_id, return_status, created_at DESC)
    WHERE supplier_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_oms_return_orders_purchase_order
    ON oms.oms_return_orders(tenant_id, purchase_order_id)
    WHERE purchase_order_id IS NOT NULL;
