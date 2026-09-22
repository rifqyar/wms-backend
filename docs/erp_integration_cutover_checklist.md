# ERP Integration Cutover Checklist

Last reviewed: 2026-07-15

## Cutover Plan

1. Freeze window: stop ERP-side master/document edits outside the approved cutover team.
2. Configuration validation: verify tenant feature flags, adapter connections, sync settings, and permissions.
3. Mapping validation: confirm warehouse, product, UOM, customer, supplier, batch, and serial mappings.
4. Initial checkpoint setup: set per-object high-water marks from the agreed cutover timestamp.
5. Initial delta sync: pull PO and DO deltas with overlap enabled.
6. Reconciliation: run tenant-level and document-level reconciliation.
7. Worker enablement: enable scheduler and retry worker after reconciliation is clean or business-waived.
8. Alert validation: confirm ERP connectivity, queue, DLQ, reconciliation, unknown-result, and checkpoint alerts.
9. Business sign-off: capture operations, finance, warehouse, and tenant admin acceptance.
10. Hypercare monitoring: monitor metrics, logs, alerts, retry queue, DLQ, and business exceptions.

## Go/No-Go Conditions

Go requires:

- Backend and frontend builds pass.
- ERP migrations applied.
- UAT mandatory scenarios signed off.
- No unresolved critical reconciliation mismatch.
- No unresolved `UNKNOWN_RESULT`.
- Rollback owner and communication channel are active.

No-go if any critical ERP posting has uncertain outcome, duplicate risk, failed tenant isolation test, missing mapping, or unavailable ERP connectivity.

