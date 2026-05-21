ALTER TABLE oms.oms_purchase_order_details
    ADD COLUMN IF NOT EXISTS unit_price NUMERIC(18,4) DEFAULT 0;
