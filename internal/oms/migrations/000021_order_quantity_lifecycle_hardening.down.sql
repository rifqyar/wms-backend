DROP INDEX IF EXISTS oms.idx_oms_sales_order_details_qty_anomaly;
DROP INDEX IF EXISTS oms.idx_oms_sales_orders_stuck_monitor;

ALTER TABLE IF EXISTS oms.oms_return_order_details
    DROP CONSTRAINT IF EXISTS chk_oms_return_order_details_qty_lifecycle;

ALTER TABLE IF EXISTS oms.oms_sales_order_details
    DROP CONSTRAINT IF EXISTS chk_oms_sales_order_details_qty_lifecycle;
