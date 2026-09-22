-- Immutable AR invoice snapshots for production order-to-cash.

ALTER TABLE oms.ar_invoices
    ADD COLUMN IF NOT EXISTS customer_name VARCHAR(200),
    ADD COLUMN IF NOT EXISTS sold_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS ship_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS billing_address JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS shipping_address JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE oms.ar_invoice_lines
    ADD COLUMN IF NOT EXISTS uom VARCHAR(30);

UPDATE oms.ar_invoices ai
SET
    customer_name = COALESCE(NULLIF(ai.customer_name, ''), NULLIF(ai.customer_code, '')),
    sold_to_code = COALESCE(NULLIF(ai.sold_to_code, ''), NULLIF(so.sold_to_code, '')),
    ship_to_code = COALESCE(NULLIF(ai.ship_to_code, ''), NULLIF(so.ship_to_code, '')),
    billing_address = CASE
        WHEN ai.billing_address IS NULL OR ai.billing_address = '{}'::jsonb THEN COALESCE(so.billing_address, '{}'::jsonb)
        ELSE ai.billing_address
    END,
    shipping_address = CASE
        WHEN ai.shipping_address IS NULL OR ai.shipping_address = '{}'::jsonb THEN COALESCE(so.delivery_address, '{}'::jsonb)
        ELSE ai.shipping_address
    END
FROM oms.oms_sales_orders so
WHERE so.tenant_id = ai.tenant_id
  AND so.id = ai.sales_order_id;

UPDATE oms.ar_invoice_lines ail
SET
    product_code = COALESCE(NULLIF(ail.product_code, ''), sod.product_snapshot ->> 'sku_code', sod.product_snapshot ->> 'product_code'),
    description = COALESCE(NULLIF(ail.description, ''), sod.product_snapshot ->> 'sku_name', sod.product_snapshot ->> 'product_name', sod.product_snapshot ->> 'description'),
    uom = COALESCE(NULLIF(ail.uom, ''), sod.product_snapshot ->> 'uom', sod.product_snapshot ->> 'unit_of_measure')
FROM oms.oms_sales_order_details sod
WHERE sod.tenant_id = ail.tenant_id
  AND sod.id = ail.sales_order_detail_id;
