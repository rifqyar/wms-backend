# ERP Integration Rollback Plan

Last reviewed: 2026-07-15

## Rollback Triggers

- Duplicate ERP financial or inventory posting.
- Persistent `UNKNOWN_RESULT` that cannot be resolved by external lookup.
- Cross-tenant data exposure.
- ERP outage beyond the approved cutover window.
- Reconciliation mismatch count above business tolerance.

## Rollback Procedure

1. Stop ERP schedulers and retry workers.
   This explicitly means stop ERP schedulers before any replay or retry processing resumes.
2. Disable the tenant ERP integration feature flag.
3. Preserve warehouse transactions; do not roll back completed receiving, picking, packing, shipment, or inventory movements.
   The rollback owner must preserve warehouse transactions even when ERP integration is disabled.
4. Preserve sync logs, payload logs, error logs, retry queue, DLQ entries, reconciliation items, and conflict audits.
5. Identify uncertain postings through `UNKNOWN_RESULT`, error logs, payload logs, and ERP external lookup.
6. Reconcile ERP documents against Avolex documents.
7. Resolve or waive conflicts with supervisor approval.
8. Correct mappings or connection settings.
9. Resume from safe checkpoints after correction.

## Post-Rollback Evidence

- Tenant feature flag status.
- Worker status.
- Reconciliation results.
- List of uncertain postings and resolutions.
- Business approval to resume or stay disabled.
