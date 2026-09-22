ALTER TABLE oms.ar_invoice_lines
    DROP COLUMN IF EXISTS uom;

ALTER TABLE oms.ar_invoices
    DROP COLUMN IF EXISTS shipping_address,
    DROP COLUMN IF EXISTS billing_address,
    DROP COLUMN IF EXISTS ship_to_code,
    DROP COLUMN IF EXISTS sold_to_code,
    DROP COLUMN IF EXISTS customer_name;

