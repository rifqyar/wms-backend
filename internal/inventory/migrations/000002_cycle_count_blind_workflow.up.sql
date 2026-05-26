-- Enterprise cycle count workflow: blind execution, recount and posting audit.

ALTER TABLE inventory.inv_cycle_counts
    ADD COLUMN IF NOT EXISTS count_type VARCHAR(20) NOT NULL DEFAULT 'CYCLE',
    ADD COLUMN IF NOT EXISTS abc_class VARCHAR(1),
    ADD COLUMN IF NOT EXISTS frequency_days INT,
    ADD COLUMN IF NOT EXISTS next_count_due DATE,
    ADD COLUMN IF NOT EXISTS blind_count BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS variance_tolerance NUMERIC(18,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS released_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS posted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS created_by UUID;

ALTER TABLE inventory.inv_cycle_count_details
    ADD COLUMN IF NOT EXISTS batch_no VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS serial_no VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS inventory_status SMALLINT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS count_sequence INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS first_count_qty NUMERIC(18,4),
    ADD COLUMN IF NOT EXISTS variance_reason TEXT,
    ADD COLUMN IF NOT EXISTS counted_by UUID,
    ADD COLUMN IF NOT EXISTS counted_at TIMESTAMPTZ;

UPDATE inventory.inv_cycle_counts SET count_status = CASE count_status
    WHEN 1 THEN 2
    WHEN 2 THEN 4
    WHEN 3 THEN 4
    WHEN 4 THEN 9
    ELSE count_status
END
WHERE count_status IN (1, 2, 3, 4)
  AND released_at IS NULL
  AND approved_at IS NULL
  AND posted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_inv_cycle_counts_scope_status
    ON inventory.inv_cycle_counts(tenant_id, warehouse_id, count_status, scheduled_date);

CREATE INDEX IF NOT EXISTS idx_inv_cycle_count_details_header
    ON inventory.inv_cycle_count_details(tenant_id, cycle_count_id);
