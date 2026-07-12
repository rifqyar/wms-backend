-- OMS billing operational monitoring queries.
-- Run against staging/production read replica where possible.

-- 1. Active invoice status distribution.
SELECT
    tenant_id,
    invoice_status,
    pdf_status,
    COUNT(*) AS invoice_count,
    MIN(created_at) AS oldest_created_at,
    MAX(updated_at) AS newest_updated_at
FROM oms.ar_invoices
WHERE invoice_status <> 'CANCELLED'
GROUP BY tenant_id, invoice_status, pdf_status
ORDER BY tenant_id, invoice_status, pdf_status;

-- 2. Approved invoices with PDF not completed after 10 minutes.
SELECT
    tenant_id,
    invoice_no,
    order_no,
    invoice_status,
    pdf_status,
    pdf_error,
    updated_at
FROM oms.ar_invoices
WHERE invoice_status = 'APPROVED'
  AND COALESCE(pdf_status, '') <> 'COMPLETED'
  AND updated_at < NOW() - INTERVAL '10 minutes'
ORDER BY updated_at ASC;

-- 3. Duplicate invoice attempts blocked by service guard.
SELECT
    tenant_id,
    invoice_type,
    invoice_id,
    event_type,
    payload,
    created_at
FROM oms.invoice_events
WHERE event_type IN ('ARInvoiceDuplicateAttemptBlocked', 'ARInvoiceIdempotencyReplayBlocked')
ORDER BY created_at DESC
LIMIT 100;

-- 4. Potential duplicate active AR invoices by sales order, should always be empty.
SELECT
    tenant_id,
    sales_order_id,
    COUNT(*) AS active_invoice_count,
    ARRAY_AGG(invoice_no ORDER BY created_at) AS invoice_numbers
FROM oms.ar_invoices
WHERE invoice_status <> 'CANCELLED'
GROUP BY tenant_id, sales_order_id
HAVING COUNT(*) > 1
ORDER BY active_invoice_count DESC;

