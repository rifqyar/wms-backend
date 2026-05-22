ALTER TABLE wms.wms_shipments
    ADD COLUMN IF NOT EXISTS in_transit_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS receiver_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS delivery_notes TEXT,
    ADD COLUMN IF NOT EXISTS pod_reference VARCHAR(100),
    ADD COLUMN IF NOT EXISTS delivery_failed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS delivery_failure_reason TEXT,
    ADD COLUMN IF NOT EXISTS returned_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_inventory_goods_issue_by_shipment_line
    ON inventory.inv_inventory_movements(tenant_id, warehouse_id, reference_type, reference_id, product_id, source_bin_id, batch_no, serial_no, movement_type)
    WHERE movement_type = 9;
