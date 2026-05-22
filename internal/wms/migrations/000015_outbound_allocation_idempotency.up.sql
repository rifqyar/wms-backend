-- Ensure a sales order has only one active WMS outbound request.
CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_outbound_headers_active_sales_order
ON wms.wms_outbound_headers(tenant_id, sales_order_id)
WHERE sales_order_id IS NOT NULL
  AND outbound_status <> 5;
