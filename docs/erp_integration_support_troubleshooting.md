# ERP Integration Support Troubleshooting Guide

Last reviewed: 2026-07-15

## Quick Checks

- Health: `GET /api/v1/integration/erp/health`
- Metrics: `GET /api/v1/integration/erp/metrics`
- Checkpoints: `GET /api/v1/integration/erp/checkpoints`
- Errors: `GET /api/v1/integration/erp/errors`
- Payload logs: `GET /api/v1/integration/erp/payload-logs`
- Reconciliation: `GET /api/v1/integration/erp/reconciliation`
- Conflicts: `GET /api/v1/integration/erp/conflicts`

## Common Symptoms

- ERP connection down: validate network, TLS, credentials, and adapter config.
- Auth failed: rotate or re-enter credentials and run test connection.
- Sync lag: inspect checkpoints, scheduler health, queue depth, and oldest queued job age.
- DLQ growing: identify common error type and fix root cause before replay.
- Mapping missing: update mapping, rerun reconciliation, replay failed job.
- Duplicate input: verify idempotency key and imported document mapping.

## Escalation Bundle

Include tenant code, warehouse code, adapter type, object type, external document number, local document number, correlation ID, idempotency key, sync log, retry job, reconciliation item, conflict item, and sanitized payload sample.

