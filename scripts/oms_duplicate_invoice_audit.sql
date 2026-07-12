-- OMS AR Invoice duplicate audit.
-- Safe to run in local/staging/production read-only sessions.
-- This does not modify data.

-- 1) Active duplicate invoices per Sales Order.
SELECT
    tenant_id,
    sales_order_id,
    order_no,
    COUNT(*) AS active_invoice_count,
    ARRAY_AGG(invoice_no ORDER BY created_at) AS invoice_numbers,
    ARRAY_AGG(invoice_status ORDER BY created_at) AS invoice_statuses,
    MIN(created_at) AS first_created_at,
    MAX(created_at) AS last_created_at
FROM oms.ar_invoices
WHERE invoice_status <> 'CANCELLED'
GROUP BY tenant_id, sales_order_id, order_no
HAVING COUNT(*) > 1
ORDER BY active_invoice_count DESC, last_created_at DESC;

-- 2) Mixed SO-level and shipment-level invoices for the same Sales Order.
SELECT
    tenant_id,
    sales_order_id,
    order_no,
    COUNT(*) FILTER (WHERE shipment_id IS NULL) AS so_level_invoice_count,
    COUNT(*) FILTER (WHERE shipment_id IS NOT NULL) AS shipment_level_invoice_count,
    ARRAY_AGG(invoice_no ORDER BY created_at) AS invoice_numbers
FROM oms.ar_invoices
WHERE invoice_status <> 'CANCELLED'
GROUP BY tenant_id, sales_order_id, order_no
HAVING COUNT(*) FILTER (WHERE shipment_id IS NULL) > 0
   AND COUNT(*) FILTER (WHERE shipment_id IS NOT NULL) > 0
ORDER BY order_no;

-- 3) Duplicate active invoice line coverage for the same Sales Order line.
SELECT
    ail.tenant_id,
    ai.sales_order_id,
    ai.order_no,
    ail.sales_order_detail_id,
    COUNT(*) AS active_line_count,
    ARRAY_AGG(ai.invoice_no ORDER BY ai.created_at) AS invoice_numbers
FROM oms.ar_invoice_lines ail
JOIN oms.ar_invoices ai
  ON ai.tenant_id = ail.tenant_id
 AND ai.id = ail.ar_invoice_id
WHERE ai.invoice_status <> 'CANCELLED'
GROUP BY ail.tenant_id, ai.sales_order_id, ai.order_no, ail.sales_order_detail_id
HAVING COUNT(*) > 1
ORDER BY active_line_count DESC, ai.order_no;

-- 4) Active invoices without product lines.
SELECT
    ai.tenant_id,
    ai.id,
    ai.invoice_no,
    ai.order_no,
    ai.invoice_status,
    ai.created_at
FROM oms.ar_invoices ai
LEFT JOIN oms.ar_invoice_lines ail
  ON ail.tenant_id = ai.tenant_id
 AND ail.ar_invoice_id = ai.id
WHERE ai.invoice_status <> 'CANCELLED'
GROUP BY ai.tenant_id, ai.id, ai.invoice_no, ai.order_no, ai.invoice_status, ai.created_at
HAVING COUNT(ail.id) = 0
ORDER BY ai.created_at DESC;

