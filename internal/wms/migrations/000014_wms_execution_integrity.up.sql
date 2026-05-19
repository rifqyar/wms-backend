-- Enterprise WMS execution integrity and supervisor queue indexes.

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_wms_outbound_details_non_negative_qty') THEN
        ALTER TABLE wms.wms_outbound_details
            ADD CONSTRAINT chk_wms_outbound_details_non_negative_qty
            CHECK (ordered_qty > 0 AND picked_qty >= 0 AND shipped_qty >= 0) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_wms_receiving_details_qty') THEN
        ALTER TABLE wms.wms_receiving_details
            ADD CONSTRAINT chk_wms_receiving_details_qty
            CHECK (
                received_qty > 0
                AND damaged_qty >= 0
                AND rejected_qty >= 0
                AND damaged_qty + rejected_qty <= received_qty
            ) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_wms_receiving_details_header') THEN
        ALTER TABLE wms.wms_receiving_details
            ADD CONSTRAINT fk_wms_receiving_details_header
            FOREIGN KEY (receiving_id)
            REFERENCES wms.wms_receiving(id)
            ON DELETE CASCADE
            NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_wms_outbound_details_header') THEN
        ALTER TABLE wms.wms_outbound_details
            ADD CONSTRAINT fk_wms_outbound_details_header
            FOREIGN KEY (outbound_header_id)
            REFERENCES wms.wms_outbound_headers(id)
            ON DELETE CASCADE
            NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_wms_outbound_approvals_header') THEN
        ALTER TABLE wms.wms_outbound_approvals
            ADD CONSTRAINT fk_wms_outbound_approvals_header
            FOREIGN KEY (outbound_header_id)
            REFERENCES wms.wms_outbound_headers(id)
            ON DELETE CASCADE
            NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_wms_outbound_details_line_lookup
    ON wms.wms_outbound_details(tenant_id, outbound_header_id, line_no);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_supervisor_queue
    ON wms.wms_outbound_headers(tenant_id, warehouse_id, outbound_status, approval_status, shipment_date);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_approval_worklist
    ON wms.wms_outbound_approvals(tenant_id, approval_status, requested_at DESC);

CREATE INDEX IF NOT EXISTS idx_wms_receiving_open_by_inbound
    ON wms.wms_receiving(tenant_id, warehouse_id, inbound_header_id, receiving_status);
