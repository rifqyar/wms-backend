ALTER TABLE wms.wms_asn
    ADD COLUMN IF NOT EXISTS extension_data JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_wms_asn_supplier_status
    ON wms.wms_asn(tenant_id, supplier_id, asn_status, created_at DESC)
    WHERE supplier_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_asn_po_extension
    ON wms.wms_asn(tenant_id, ((extension_data->>'purchase_order_id')));
