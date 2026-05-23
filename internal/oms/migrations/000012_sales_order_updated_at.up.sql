DO $$
BEGIN
    ALTER TABLE oms.oms_sales_orders
        ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ;
END $$;
