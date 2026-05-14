-- Ensure Inventory base tables exist in the canonical inventory schema.
-- Early migrations created base balance/movement tables without schema qualification in some environments.

CREATE SCHEMA IF NOT EXISTS inventory;

DO $$
BEGIN
    IF to_regclass('inventory.inv_inventory_balance') IS NULL AND to_regclass('public.inv_inventory_balance') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE inventory.inv_inventory_balance (LIKE public.inv_inventory_balance INCLUDING ALL)';
        EXECUTE 'INSERT INTO inventory.inv_inventory_balance SELECT * FROM public.inv_inventory_balance';
    END IF;

    IF to_regclass('inventory.inv_inventory_movements') IS NULL AND to_regclass('public.inv_inventory_movements') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE inventory.inv_inventory_movements (LIKE public.inv_inventory_movements INCLUDING ALL)';
        EXECUTE 'INSERT INTO inventory.inv_inventory_movements SELECT * FROM public.inv_inventory_movements';
    END IF;
END $$;
