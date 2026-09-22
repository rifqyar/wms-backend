# OMS Billing Policy

This document defines the production billing policy used by OMS remediation.
It exists to remove ambiguity before implementing duplicate-invoice guards,
database constraints, frontend idempotency, and order-to-cash tests.

## Policy Decision

### AR invoice cardinality

The default production policy is:

**One Sales Order may have at most one active AR Invoice.**

An active AR Invoice is any invoice whose `invoice_status` is not `CANCELLED`.
Cancelled invoices are historical audit records and do not count as active
billable documents.

### Partial shipment invoicing

Partial shipment invoicing is **disabled by default**.

If the business later requires partial shipment invoicing, it must be enabled
through an explicit policy/feature flag and must use a separate invariant:

**One active AR Invoice per Sales Order shipment scope.**

That future mode must not silently coexist with the default one-invoice-per-SO
mode. The selected policy must be enforced in backend code, database indexes,
and API responses.

### Shipment auto-invoice behavior

`ShipmentDispatched` must not create a second invoice for a Sales Order that
already has an active invoice.

For the default policy, automatic invoice creation from `ShipmentDispatched`
should either:

1. be disabled until finance explicitly generates the AR Invoice, or
2. call the same generate service guarded by the one-active-invoice-per-SO
   invariant and return the existing invoice when one already exists.

The event consumer must never bypass the billing duplicate guard.

### Cancelled invoice behavior

A `CANCELLED` invoice does not count as active. A new invoice may only be
created after cancellation if the cancellation has a valid audit trail and the
business process accepts re-billing.

Regeneration of an invoice PDF is not invoice regeneration. PDF regeneration
must keep the same AR Invoice record, invoice number, and invoice lines.

### Invoice revision behavior

Invoice revision, credit note, debit note, or reversal is out of scope for the
default generate-AR-invoice flow. These actions must use dedicated endpoints
and must not be implemented by creating duplicate AR Invoices for the same SO.

## Backend Acceptance Criteria

The generate AR Invoice service must satisfy all criteria below:

- Generating an AR Invoice for one shipped Sales Order creates exactly one
  active AR Invoice.
- Repeating the same request returns the existing invoice or returns a clear
  duplicate/conflict response; it must not create a second invoice.
- Double-clicking the frontend Generate button cannot create a second invoice.
- Two concurrent requests for the same Sales Order cannot create a second
  invoice.
- Retrying the request with the same idempotency key cannot create a second
  invoice.
- A `ShipmentDispatched` event and a manual generate request for the same SO
  cannot create two active invoices.
- If one SO has multiple shipments, the default mode still allows only one
  active AR Invoice for that SO.
- Cancelled invoices remain queryable for audit, but are excluded from the
  active-invoice uniqueness rule.
- The API must return a user-safe error for duplicate attempts, preferably
  HTTP `409 Conflict`, including the existing invoice number when available.

## Frontend Acceptance Criteria

The Commercial Billing UI must satisfy all criteria below:

- The Generate button is disabled while the request is pending.
- The request includes an `Idempotency-Key` derived from the intended billing
  scope.
- A duplicate/conflict response is shown as a clear business message.
- After a successful generate or duplicate-existing response, the AR invoice
  list and selected detail are refreshed.

## Database Acceptance Criteria

The database must enforce the active invoice invariant. Application logic alone
is not sufficient for financial documents.

For the default one-active-invoice-per-SO policy, add a partial unique index:

```sql
CREATE UNIQUE INDEX IF NOT EXISTS ux_oms_ar_invoice_one_active_order
ON oms.ar_invoices(tenant_id, sales_order_id)
WHERE invoice_status <> 'CANCELLED';
```

If a future partial-shipment mode is explicitly enabled, use a shipment-scope
index instead and document the migration:

```sql
CREATE UNIQUE INDEX IF NOT EXISTS ux_oms_ar_invoice_one_active_order_shipment
ON oms.ar_invoices(tenant_id, sales_order_id, shipment_id)
WHERE invoice_status <> 'CANCELLED';
```

Do not enable both policies at the same time unless a formal migration plan
explains how SO-level and shipment-level invoices coexist.

## Existing Data Audit Queries

Run these queries in staging before adding the production unique index.

### Find active duplicate invoices per Sales Order

```sql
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
```

### Find SO-level plus shipment-level mixed invoices

```sql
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
```

### Find duplicate line source coverage

```sql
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
```

### Find invoices without lines

```sql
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
```

## Existing Data Cleanup Strategy

Do not run blind mass updates. For each duplicate group:

1. Identify which invoice has been sent, approved, paid, exported, or integrated
   with accounting.
2. Keep the legally valid invoice active.
3. Cancel duplicate draft/generated invoices through the official cancel flow
   with an audit reason such as `Duplicate invoice remediation`.
4. If a duplicate invoice has already been sent or paid, involve finance and use
   a formal reversal/credit-note process instead of deleting rows.
5. Re-run the audit queries until no active duplicate groups remain.
6. Apply and validate the unique index in staging.

## Implementation Notes for Sprint 1

Recommended service behavior:

- Resolve the Sales Order first.
- Lock the Sales Order or active invoice scope inside the transaction.
- Search for an active AR Invoice by `tenant_id + sales_order_id`.
- If found, return the existing invoice for idempotent duplicate requests or
  return `409 Conflict` for conflicting scope requests.
- Create invoice header and lines only after the guard passes.
- Let the database unique index be the final protection for races.

Recommended API response for conflict:

```json
{
  "success": false,
  "message": "Sales order already has an active AR invoice",
  "code": "AR_INVOICE_ALREADY_EXISTS",
  "data": {
    "invoice_no": "ARINV-2026-000001",
    "order_no": "SO-2026-000001"
  }
}
```
