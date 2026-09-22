# OMS Operational Readiness

## Monitoring Signals

### Duplicate Invoice Attempt

Signal source:
- Backend log message: `duplicate AR invoice generation attempt blocked`
- Invoice event: `ARInvoiceDuplicateAttemptBlocked`
- Idempotency replay event: `ARInvoiceIdempotencyReplayBlocked`

Recommended alert:
- Severity: warning
- Window: more than 3 events in 10 minutes per tenant
- Owner: finance operations and backend on-call
- First response: verify whether user retried from UI, API client retried, or integration job replayed stale payload.

### PDF Generation Failed

Signal source:
- Invoice event: `ARInvoicePDFGenerationFailed`
- Invoice fields: `pdf_status = FAILED`, `pdf_error IS NOT NULL`

Recommended alert:
- Severity: high for approved invoices
- Window: any approved invoice PDF failure older than 5 minutes
- Owner: finance operations and document service owner
- First response: regenerate PDF from AR invoice detail after checking document storage availability.

### Stuck Billing

Suggested query:

```sql
SELECT tenant_id, invoice_no, invoice_status, pdf_status, pdf_error, updated_at
FROM oms.ar_invoices
WHERE invoice_status = 'APPROVED'
  AND (pdf_status IS NULL OR pdf_status <> 'COMPLETED')
  AND updated_at < NOW() - INTERVAL '10 minutes'
ORDER BY updated_at ASC;
```

## SOP: Cancel AR Invoice

1. Confirm invoice is not paid.
2. Confirm cancellation reason with finance lead.
3. Use AR invoice detail cancel action and enter reason.
4. Verify invoice status becomes `CANCELLED`.
5. Verify the same SO can follow the approved business policy before any new invoice is generated.
6. Keep audit event and cancellation reason for client support.

## SOP: Reversal / Credit Note

Do not create a duplicate AR invoice to reverse a billing mistake.

Required flow:
- Use cancellation only before payment and before invoice is externally accepted.
- Use credit memo/reversal for approved/sent/paid invoice corrections.
- Link credit memo to original invoice and SO.
- Preserve original invoice lines and PDF as immutable historical records.

## Migration Rollback Plan

1. Stop API writes for OMS billing or put finance users into maintenance window.
2. Backup affected tables:
   - `oms.ar_invoices`
   - `oms.ar_invoice_lines`
   - `oms.invoice_events`
   - `document.generated_documents`
3. Run the paired down migration only after confirming no production invoice data relies on the new columns/constraints.
4. If rolling back duplicate invoice constraint, run duplicate audit SQL first and archive results.
5. Restart services and run the staging smoke test before re-opening billing access.

## Client Go-Live Support SOP

Before go-live:
- Run migration in staging with production-like data.
- Run order-to-cash smoke test.
- Confirm finance role permissions.
- Confirm PDF download works from approved invoice.
- Confirm mobile views for Sales Order, Billing AR/AP, and Invoice Detail.

During go-live:
- Monitor duplicate invoice attempt alerts.
- Monitor PDF failure alerts.
- Keep backend logs filtered by `ARInvoice` and tenant ID.
- Assign one finance support owner and one backend on-call owner.

After go-live:
- Review invoice events daily for the first week.
- Review stuck approved invoices daily for the first week.
- Archive smoke test output and sign-off notes.

