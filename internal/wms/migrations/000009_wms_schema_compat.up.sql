-- Ensure WMS base tables exist in the canonical wms schema.
-- Early migrations created these four tables without schema qualification in some environments.

CREATE SCHEMA IF NOT EXISTS wms;

DO $$
BEGIN
    IF to_regclass('wms.wms_inbound_headers') IS NULL AND to_regclass('public.wms_inbound_headers') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE wms.wms_inbound_headers (LIKE public.wms_inbound_headers INCLUDING ALL)';
        EXECUTE 'INSERT INTO wms.wms_inbound_headers SELECT * FROM public.wms_inbound_headers';
    END IF;

    IF to_regclass('wms.wms_inbound_details') IS NULL AND to_regclass('public.wms_inbound_details') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE wms.wms_inbound_details (LIKE public.wms_inbound_details INCLUDING ALL)';
        EXECUTE 'INSERT INTO wms.wms_inbound_details SELECT * FROM public.wms_inbound_details';
    END IF;

    IF to_regclass('wms.wms_outbound_headers') IS NULL AND to_regclass('public.wms_outbound_headers') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE wms.wms_outbound_headers (LIKE public.wms_outbound_headers INCLUDING ALL)';
        EXECUTE 'INSERT INTO wms.wms_outbound_headers SELECT * FROM public.wms_outbound_headers';
    END IF;

    IF to_regclass('wms.wms_outbound_details') IS NULL AND to_regclass('public.wms_outbound_details') IS NOT NULL THEN
        EXECUTE 'CREATE TABLE wms.wms_outbound_details (LIKE public.wms_outbound_details INCLUDING ALL)';
        EXECUTE 'INSERT INTO wms.wms_outbound_details SELECT * FROM public.wms_outbound_details';
    END IF;
END $$;
