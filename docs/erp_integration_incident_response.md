# ERP Integration Incident Response Guide

Last reviewed: 2026-07-15

## Severity

- Critical: duplicate ERP posting, cross-tenant exposure, unresolved `UNKNOWN_RESULT`, or blocked warehouse operation.
- High: ERP connection down, retry limit exceeded, DLQ growing, checkpoint stalled, reconciliation mismatch.
- Medium: isolated mapping failure, single document conflict, delayed scheduler.

## First Response

1. Identify tenant, warehouse, adapter, object type, external document number, local document number, correlation ID, and idempotency key.
2. Check `/api/v1/integration/erp/metrics`.
3. Check `/api/v1/integration/erp/errors`.
4. Check `/api/v1/integration/erp/retry-queue`.
5. Check `/api/v1/integration/erp/reconciliation`.
6. Check `/api/v1/integration/erp/conflicts`.

## Do Not

- Do not blindly retry `UNKNOWN_RESULT`.
- Do not edit warehouse execution data to match ERP without business approval.
- Do not expose raw payloads to users without payload-view permission.
- Do not delete retry, DLQ, or payload evidence during an incident.

## Recovery

- For connection/auth failures, fix credentials or network and run test connection.
- For mapping failures, correct mapping and replay only the affected job.
- For reconciliation mismatch, resolve or retry the item after root cause correction.
- For conflict, use the conflict resolution endpoint with notes and strategy.

