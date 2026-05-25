-- Enterprise LPN / Handling Unit lifecycle support.
-- Extends the existing QC handling-unit aggregate rather than duplicating containers.

ALTER TABLE wms.wms_handling_units
    ADD COLUMN IF NOT EXISTS hu_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS current_bin_id UUID,
    ADD COLUMN IF NOT EXISTS closed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS created_by UUID,
    ADD COLUMN IF NOT EXISTS updated_by UUID,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

UPDATE wms.wms_handling_units
SET hu_no = COALESCE(NULLIF(hu_no, ''), lpn_code)
WHERE hu_no IS NULL;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'wms'
          AND table_name = 'wms_handling_units'
          AND column_name = 'bin_id'
    ) THEN
        EXECUTE 'UPDATE wms.wms_handling_units SET current_bin_id = COALESCE(current_bin_id, bin_id) WHERE current_bin_id IS NULL';
    END IF;
END $$;

-- Prior releases used 1=consolidated, 2=split, 3=archived; each is terminal.
UPDATE wms.wms_handling_units
SET status = 9,
    closed_at = COALESCE(closed_at, updated_at, NOW())
WHERE status IN (1, 2, 3);

ALTER TABLE wms.wms_handling_units
    ALTER COLUMN hu_no SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_wms_hu_operational_lookup
    ON wms.wms_handling_units(tenant_id, warehouse_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_wms_hu_parent
    ON wms.wms_handling_units(tenant_id, warehouse_id, parent_hu_id)
    WHERE parent_hu_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS wms.wms_hu_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    hu_id UUID NOT NULL,
    event_type VARCHAR(40) NOT NULL,
    previous_status SMALLINT,
    new_status SMALLINT,
    related_hu_id UUID,
    previous_lpn_code VARCHAR(50),
    new_lpn_code VARCHAR(50),
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    performed_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_hu_events_timeline
    ON wms.wms_hu_events(tenant_id, warehouse_id, hu_id, created_at DESC);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_wms_hu_parent') THEN
        ALTER TABLE wms.wms_handling_units
            ADD CONSTRAINT fk_wms_hu_parent
            FOREIGN KEY (parent_hu_id)
            REFERENCES wms.wms_handling_units(id)
            ON DELETE SET NULL
            NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_wms_hu_events_hu') THEN
        ALTER TABLE wms.wms_hu_events
            ADD CONSTRAINT fk_wms_hu_events_hu
            FOREIGN KEY (hu_id)
            REFERENCES wms.wms_handling_units(id)
            ON DELETE CASCADE
            NOT VALID;
    END IF;
END $$;
