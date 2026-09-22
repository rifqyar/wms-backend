# ERP Integration Mapping Checklist

Last reviewed: 2026-07-15

## Header Mapping

- Tenant.
- Warehouse.
- External object type.
- External document entry.
- External document number.
- Source document number.
- Target document number.
- Sync direction.
- Correlation ID.
- Idempotency key.

## Line Mapping

- External line number.
- Product code.
- UOM.
- Ordered quantity.
- Received or delivered quantity.
- Batch number where required.
- Serial number where required.
- Warehouse/bin mapping where required.

## Control Mapping

- ERP status to Avolex status.
- Cancellation policy.
- Reopen policy.
- Unknown-result handling.
- Retryable vs terminal error classification.

## Sign-Off

Each mapping must have business owner approval, integration owner approval, and test evidence from reconciliation or UAT.

