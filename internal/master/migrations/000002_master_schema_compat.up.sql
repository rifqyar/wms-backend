-- ============================================================
-- Master Module — Schema compatibility for legacy public tables
-- internal/master/migrations/000002_master_schema_compat.up.sql
-- ============================================================

CREATE SCHEMA IF NOT EXISTS master;

DO $$
BEGIN
    IF to_regclass('master.ms_products') IS NULL AND to_regclass('public.ms_products') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE master.ms_products (LIKE public.ms_products INCLUDING ALL)';
        EXECUTE 'INSERT INTO master.ms_products SELECT * FROM public.ms_products';
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('master.ms_suppliers') IS NULL AND to_regclass('public.ms_suppliers') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE master.ms_suppliers (LIKE public.ms_suppliers INCLUDING ALL)';
        EXECUTE 'INSERT INTO master.ms_suppliers SELECT * FROM public.ms_suppliers';
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('master.ms_customers') IS NULL AND to_regclass('public.ms_customers') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE master.ms_customers (LIKE public.ms_customers INCLUDING ALL)';
        EXECUTE 'INSERT INTO master.ms_customers SELECT * FROM public.ms_customers';
    END IF;
END $$;
