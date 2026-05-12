-- ============================================================
-- OMS Module — Schema compatibility for legacy public tables
-- internal/oms/migrations/000002_oms_schema_compat.up.sql
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

-- Ensure canonical schema tables exist even if legacy migrations created
-- unqualified public tables.
DO $$
BEGIN
    IF to_regclass('oms.oms_sales_orders') IS NULL AND to_regclass('public.oms_sales_orders') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE oms.oms_sales_orders (LIKE public.oms_sales_orders INCLUDING ALL)';
        EXECUTE 'INSERT INTO oms.oms_sales_orders SELECT * FROM public.oms_sales_orders';
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('oms.oms_sales_order_details') IS NULL AND to_regclass('public.oms_sales_order_details') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE oms.oms_sales_order_details (LIKE public.oms_sales_order_details INCLUDING ALL)';
        EXECUTE 'INSERT INTO oms.oms_sales_order_details SELECT * FROM public.oms_sales_order_details';
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('oms.oms_purchase_orders') IS NULL AND to_regclass('public.oms_purchase_orders') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE oms.oms_purchase_orders (LIKE public.oms_purchase_orders INCLUDING ALL)';
        EXECUTE 'INSERT INTO oms.oms_purchase_orders SELECT * FROM public.oms_purchase_orders';
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('oms.oms_purchase_order_details') IS NULL AND to_regclass('public.oms_purchase_order_details') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE oms.oms_purchase_order_details (LIKE public.oms_purchase_order_details INCLUDING ALL)';
        EXECUTE 'INSERT INTO oms.oms_purchase_order_details SELECT * FROM public.oms_purchase_order_details';
    END IF;
END $$;
