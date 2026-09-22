# ERP Integration Architecture

Last reviewed: 2026-07-15

## Scope

This document describes the production ERP integration architecture implemented under `internal/erp`. It covers SAP Business One, Generic REST, and Mock ERP adapters for P2P and O2C flows.

## Components

- HTTP API: `internal/erp/delivery/http/handler.go`
- Use cases and orchestration: `internal/erp/usecase/service.go`
- Adapter abstraction: `internal/erp/adapter/adapter.go`
- SAP Business One adapter: `internal/erp/adapter/sap_b1.go`
- Generic REST adapter: `internal/erp/adapter/generic_rest.go`
- Mock ERP adapter and UAT fixtures: `internal/erp/adapter/mock.go`
- Repository and reconciliation logic: `internal/erp/repository/repository.go`
- Retry worker: `internal/erp/worker/worker.go`
- Schema migrations: `internal/erp/migrations/000001` through `000011`
- RBAC grants: `internal/iam/migrations/000014_erp_permissions.up.sql` and `000017_erp_security_permissions.up.sql`
- Alert integration: `internal/alerts/usecase/alert_engine.go`

## Data Flow

P2P:

1. ERP PO is pulled through an adapter.
2. Imported document rows are written with tenant, warehouse, source/target document numbers, external object, line, direction, correlation ID, idempotency key, status, timestamps, and error fields.
3. Avolex inbound/receiving execution proceeds independently of ERP availability.
4. GR posting is pushed to ERP with duplicate protection.
5. Sync logs, payload logs, retry jobs, error logs, alerts, and reconciliation items record the operational state.

O2C:

1. ERP DO is pulled through an adapter.
2. Imported document rows are linked to outbound execution.
3. Allocation, wave, picking, packing, shipment, and POD remain warehouse-owned execution records.
4. POD posting is pushed to ERP with duplicate protection.
5. Reconciliation and conflict detection compare ERP intent with Avolex execution before operators resolve discrepancies.

## Production Invariants

- Tenant scope is mandatory for all ERP endpoints.
- Warehouse scope is preserved when provided by request context or imported document mapping.
- Warehouse execution data is never silently overwritten by ERP changes.
- `UNKNOWN_RESULT` requires external lookup and reconciliation before financial or inventory posting retry.
- Checkpoints advance only after successful page processing.
- Retry and replay paths are RBAC-controlled and audited.

