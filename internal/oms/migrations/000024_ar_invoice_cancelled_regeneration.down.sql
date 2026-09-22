DROP INDEX IF EXISTS oms.ux_oms_ar_invoice_one_active_idempotency;

ALTER TABLE oms.ar_invoices
    ADD CONSTRAINT ar_invoices_tenant_id_idempotency_key_key UNIQUE (tenant_id, idempotency_key);

