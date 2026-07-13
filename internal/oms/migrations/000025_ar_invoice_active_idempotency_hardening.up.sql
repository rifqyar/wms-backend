-- Hardening for environments where the old UNIQUE(tenant_id, idempotency_key)
-- constraint/index has a non-default name or 000024 was already marked applied.
-- Cancelled AR invoices must not block regeneration for the same Sales Order.

DO $$
DECLARE
    item RECORD;
BEGIN
    FOR item IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'oms.ar_invoices'::regclass
          AND contype = 'u'
          AND pg_get_constraintdef(oid) ILIKE '%UNIQUE (tenant_id, idempotency_key)%'
    LOOP
        EXECUTE FORMAT('ALTER TABLE oms.ar_invoices DROP CONSTRAINT IF EXISTS %I', item.conname);
    END LOOP;

    FOR item IN
        SELECT indexname
        FROM pg_indexes
        WHERE schemaname = 'oms'
          AND tablename = 'ar_invoices'
          AND indexdef ILIKE '%UNIQUE%'
          AND indexdef ILIKE '%tenant_id%'
          AND indexdef ILIKE '%idempotency_key%'
          AND indexdef NOT ILIKE '%invoice_status <> ''CANCELLED''%'
    LOOP
        EXECUTE FORMAT('DROP INDEX IF EXISTS oms.%I', item.indexname);
    END LOOP;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_oms_ar_invoice_one_active_idempotency
    ON oms.ar_invoices(tenant_id, idempotency_key)
    WHERE invoice_status <> 'CANCELLED';

