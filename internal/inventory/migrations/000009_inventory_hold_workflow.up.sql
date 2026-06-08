-- Enterprise inventory hold / quarantine workflow support.
ALTER TABLE wms.wms_inventory_holds
    ADD COLUMN IF NOT EXISTS bin_location_id UUID,
    ADD COLUMN IF NOT EXISTS hold_type VARCHAR(30) NOT NULL DEFAULT 'manual',
    ADD COLUMN IF NOT EXISTS source_status SMALLINT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS target_status SMALLINT NOT NULL DEFAULT 4,
    ADD COLUMN IF NOT EXISTS created_by UUID,
    ADD COLUMN IF NOT EXISTS released_by UUID,
    ADD COLUMN IF NOT EXISTS released_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS release_reason TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

UPDATE wms.wms_inventory_holds
SET bin_location_id = COALESCE(bin_location_id, '00000000-0000-0000-0000-000000000000'::uuid)
WHERE bin_location_id IS NULL;

ALTER TABLE wms.wms_inventory_holds
    ALTER COLUMN bin_location_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_inventory_holds_scope_status
    ON wms.wms_inventory_holds(tenant_id, warehouse_id, hold_status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_wms_inventory_holds_stock_line
    ON wms.wms_inventory_holds(tenant_id, warehouse_id, product_id, bin_location_id, target_status, batch_no, serial_no);

INSERT INTO inventory.inv_inventory_statuses (id, status_code, status_name, is_available)
VALUES
    (4, 'ON_HOLD', 'On Hold', FALSE),
    (5, 'DAMAGED', 'Damaged', FALSE),
    (9, 'BLOCKED', 'Blocked', FALSE),
    (10, 'QC_HOLD', 'QC Hold', FALSE),
    (11, 'QUARANTINE', 'Quarantine', FALSE)
ON CONFLICT (id) DO UPDATE SET
    status_code = EXCLUDED.status_code,
    status_name = EXCLUDED.status_name,
    is_available = EXCLUDED.is_available;
