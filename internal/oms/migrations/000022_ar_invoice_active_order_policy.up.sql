-- Enforce OMS billing policy: one active AR invoice per Sales Order.
-- Run duplicate cleanup in staging before applying this migration to production.

DO $$
DECLARE
    duplicate_summary TEXT;
BEGIN
    SELECT STRING_AGG(
        FORMAT(
            'tenant=%s sales_order_id=%s order_no=%s active_count=%s invoices=%s',
            tenant_id,
            sales_order_id,
            order_no,
            active_invoice_count,
            invoice_numbers
        ),
        E'\n'
        ORDER BY active_invoice_count DESC, order_no
    )
    INTO duplicate_summary
    FROM (
        SELECT
            tenant_id,
            sales_order_id,
            order_no,
            COUNT(*) AS active_invoice_count,
            ARRAY_AGG(invoice_no ORDER BY created_at) AS invoice_numbers
        FROM oms.ar_invoices
        WHERE invoice_status <> 'CANCELLED'
        GROUP BY tenant_id, sales_order_id, order_no
        HAVING COUNT(*) > 1
    ) duplicates;

    IF duplicate_summary IS NOT NULL THEN
        RAISE EXCEPTION
            'Cannot enforce one-active-AR-invoice-per-SO policy. Active duplicate AR invoices exist:%',
            E'\n' || duplicate_summary
            USING
                ERRCODE = '23505',
                HINT = 'Run scripts/oms_duplicate_invoice_audit.sql, clean or cancel duplicate invoices through an approved finance process, then rerun migrations.';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_oms_ar_invoice_one_active_order
    ON oms.ar_invoices(tenant_id, sales_order_id)
    WHERE invoice_status <> 'CANCELLED';
