# ERP Integration Reconciliation Guide

Last reviewed: 2026-07-15

## Supported Reconciliation Types

- ERP PO vs Avolex inbound.
- ERP PO line vs Avolex inbound line.
- Received quantity vs ERP GR posted quantity.
- ERP DO vs Avolex outbound.
- ERP DO line vs Avolex outbound line.
- Delivered quantity vs ERP POD posted quantity.
- External document mapping consistency.
- Orphaned Avolex documents.
- Orphaned ERP mappings.
- Unprocessed integration events.

## API

- `POST /api/v1/integration/erp/reconciliation/run`
- `POST /api/v1/integration/erp/reconciliation/documents/:id/run`
- `GET /api/v1/integration/erp/reconciliation`
- `GET /api/v1/integration/erp/reconciliation/:id`
- `POST /api/v1/integration/erp/reconciliation/:id/resolve`
- `POST /api/v1/integration/erp/reconciliation/:id/retry`

## Status Handling

- `MATCHED`: no action.
- `PARTIAL`: validate expected partial execution.
- `QUANTITY_MISMATCH`, `STATUS_MISMATCH`, `CONFLICT`: investigate before retry.
- `MAPPING_MISSING`, `SOURCE_MISSING`, `TARGET_MISSING`: fix source/mapping, then rerun.
- `DUPLICATE`: verify idempotency and duplicate-prevention evidence.
- `MANUAL_REVIEW`: requires business owner review.
- `RESOLVED`: retained as audit evidence.

