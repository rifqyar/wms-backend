-- Allow a cancelled AR invoice to be regenerated for the same Sales Order.
-- The original schema used a full UNIQUE(tenant_id, idempotency_key), while
-- the business rule is one active invoice per SO/idempotency scope.

ALTER TABLE oms.ar_invoices
    DROP CONSTRAINT IF EXISTS ar_invoices_tenant_id_idempotency_key_key;

DROP INDEX IF EXISTS oms.ar_invoices_tenant_id_idempotency_key_key;

CREATE UNIQUE INDEX IF NOT EXISTS ux_oms_ar_invoice_one_active_idempotency
    ON oms.ar_invoices(tenant_id, idempotency_key)
    WHERE invoice_status <> 'CANCELLED';

