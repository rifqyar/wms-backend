# ERP Integration Retry and Replay Guide

Last reviewed: 2026-07-15

## API

- `GET /api/v1/integration/erp/retry-queue`
- `POST /api/v1/integration/erp/retry-queue/:id/retry`
- `POST /api/v1/integration/erp/retry-queue/:id/replay`
- `POST /api/v1/integration/erp/errors/:id/retry`

## Permissions

- View retry queue: `integration.erp.view`
- Retry: `integration.erp.retry`
- Replay: `integration.erp.replay`

## Operating Rules

- Retry only after the root cause is fixed or confirmed transient.
- Replay requires a reason and creates replay audit evidence.
- Do not retry `UNKNOWN_RESULT` postings until external lookup and reconciliation confirm the ERP did not already accept the posting.
- Use document number, object type, and idempotency key when communicating retry status.

## Poison Message Handling

Messages that repeatedly fail should remain visible in DLQ with error context. Correct mapping, credential, or payload problems before replay.

