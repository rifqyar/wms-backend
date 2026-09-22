-- Sprint 5: harden WMS execution quantity lifecycle invariants.
-- Constraints are NOT VALID to support staged cleanup before validation.

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_wms_inbound_details_qty_lifecycle'
          AND conrelid = 'wms.wms_inbound_details'::regclass
    ) THEN
        ALTER TABLE wms.wms_inbound_details
            ADD CONSTRAINT chk_wms_inbound_details_qty_lifecycle
            CHECK (
                expected_qty > 0
                AND COALESCE(received_qty, 0) >= 0
                AND COALESCE(received_qty, 0) <= expected_qty
            ) NOT VALID;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_wms_outbound_details_qty_lifecycle'
          AND conrelid = 'wms.wms_outbound_details'::regclass
    ) THEN
        ALTER TABLE wms.wms_outbound_details
            ADD CONSTRAINT chk_wms_outbound_details_qty_lifecycle
            CHECK (
                ordered_qty > 0
                AND COALESCE(picked_qty, 0) >= 0
                AND COALESCE(shipped_qty, 0) >= 0
                AND COALESCE(picked_qty, 0) <= ordered_qty
                AND COALESCE(shipped_qty, 0) <= ordered_qty
            ) NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_wms_outbound_headers_stuck_monitor
    ON wms.wms_outbound_headers (
        tenant_id,
        warehouse_id,
        outbound_status,
        created_at
    )
    WHERE outbound_status IN (1, 2, 3, 4, 6, 7);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_details_qty_anomaly
    ON wms.wms_outbound_details (
        tenant_id,
        outbound_header_id
    )
    WHERE COALESCE(picked_qty, 0) > ordered_qty
       OR COALESCE(shipped_qty, 0) > ordered_qty;
