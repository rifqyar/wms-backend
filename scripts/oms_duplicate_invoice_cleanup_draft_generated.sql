-- OMS AR Invoice duplicate cleanup helper for LOCAL/STAGING.
--
-- This script cancels duplicate active AR invoices only when the duplicate
-- invoice is still DRAFT or GENERATED. It keeps the oldest active invoice per
-- Sales Order and does not touch APPROVED/SENT/PAID invoices.
--
-- Review scripts/oms_duplicate_invoice_audit.sql output before running.
-- Do not run blindly in production. For sent/paid duplicates, use a formal
-- finance reversal or credit-note process.

BEGIN;

WITH ranked AS (
    SELECT
        id,
        tenant_id,
        sales_order_id,
        order_no,
        invoice_no,
        invoice_status,
        ROW_NUMBER() OVER (
            PARTITION BY tenant_id, sales_order_id
            ORDER BY
                CASE invoice_status
                    WHEN 'PAID' THEN 1
                    WHEN 'PARTIALLY_PAID' THEN 2
                    WHEN 'SENT' THEN 3
                    WHEN 'APPROVED' THEN 4
                    WHEN 'GENERATED' THEN 5
                    WHEN 'DRAFT' THEN 6
                    ELSE 9
                END,
                created_at,
                id
        ) AS keep_rank,
        COUNT(*) OVER (PARTITION BY tenant_id, sales_order_id) AS active_count
    FROM oms.ar_invoices
    WHERE invoice_status <> 'CANCELLED'
),
to_cancel AS (
    SELECT *
    FROM ranked
    WHERE active_count > 1
      AND keep_rank > 1
      AND invoice_status IN ('DRAFT', 'GENERATED')
)
UPDATE oms.ar_invoices ai
SET
    invoice_status = 'CANCELLED',
    cancelled_at = NOW(),
    cancel_reason = COALESCE(NULLIF(ai.cancel_reason, ''), 'Duplicate invoice remediation before one-active-invoice-per-SO constraint'),
    updated_at = NOW()
FROM to_cancel d
WHERE ai.tenant_id = d.tenant_id
  AND ai.id = d.id
RETURNING
    ai.tenant_id,
    ai.sales_order_id,
    ai.order_no,
    ai.invoice_no,
    ai.invoice_status,
    ai.cancel_reason;

-- If this still returns rows, manual finance review is required before the
-- unique index can be created.
SELECT
    tenant_id,
    sales_order_id,
    order_no,
    COUNT(*) AS remaining_active_invoice_count,
    ARRAY_AGG(invoice_no ORDER BY created_at) AS invoice_numbers,
    ARRAY_AGG(invoice_status ORDER BY created_at) AS invoice_statuses
FROM oms.ar_invoices
WHERE invoice_status <> 'CANCELLED'
GROUP BY tenant_id, sales_order_id, order_no
HAVING COUNT(*) > 1
ORDER BY remaining_active_invoice_count DESC, order_no;

COMMIT;

