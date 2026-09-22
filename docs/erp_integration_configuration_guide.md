# ERP Integration Configuration Guide

Last reviewed: 2026-07-15

## Configure A Tenant

1. Confirm the tenant exists and has the ERP feature flag enabled.
2. Grant only the required ERP permissions:
   - `integration.erp.view`
   - `integration.erp.configure`
   - `integration.erp.sync`
   - `integration.erp.retry`
   - `integration.erp.replay`
   - `integration.erp.reconcile`
   - `integration.erp.conflict.resolve`
   - `integration.erp.payload.view`
   - `integration.erp.health.view`
3. Create one connection per tenant and adapter through `PUT /api/v1/integration/erp/sync-settings` and connection endpoints.
4. Configure object mappings for purchase orders, delivery orders, GR, POD, warehouses, products, UOM, batch, and serial fields.
5. Set checkpoint settings by object type:
   - `sync_batch_size`
   - `sync_overlap_minutes`
   - `sync_timeout_seconds`
   - `sync_max_pages`
   - `sync_object_enabled`
   - `cancellation_sync_policy`
   - `manual_full_resync_allowed`

## Adapter Notes

- SAP B1 uses service-layer style authentication and SAP document numbers.
- Generic REST uses configured endpoint and field mappings.
- Mock ERP is the UAT adapter and must not be used for production tenant traffic.

## Validation

Before enabling workers:

1. Run `POST /api/v1/integration/erp/test-connection`.
2. Run a manual PO pull and DO pull.
3. Run reconciliation.
4. Confirm no unresolved conflicts or `UNKNOWN_RESULT` rows.
5. Confirm payload logs mask sensitive values before granting payload access.

