-- ============================================================
-- TMS Module - Yard & Dock Management Batch 3
-- Gate check-in / check-out movement tracking
-- ============================================================

CREATE TABLE IF NOT EXISTS tms.tms_yard_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    appointment_id UUID NOT NULL REFERENCES tms.tms_appointments(id),
    yard_slot_id UUID REFERENCES tms.tms_yard_slots(id),
    dock_id UUID REFERENCES tms.tms_dock_doors(id),
    trailer_number VARCHAR(80),
    is_drop_and_hook BOOLEAN NOT NULL DEFAULT FALSE,
    inbound_seal_number VARCHAR(80),
    outbound_seal_number VARCHAR(80),
    checkin_time TIMESTAMPTZ,
    dock_arrival_time TIMESTAMPTZ,
    loading_start_time TIMESTAMPTZ,
    loading_end_time TIMESTAMPTZ,
    checkout_time TIMESTAMPTZ,
    status VARCHAR(30) NOT NULL DEFAULT 'CHECKED_IN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tms_yard_movements_appointment
ON tms.tms_yard_movements (tenant_id, appointment_id);

CREATE INDEX IF NOT EXISTS idx_tms_yard_movements_wh_status
ON tms.tms_yard_movements (tenant_id, warehouse_id, status);

CREATE UNIQUE INDEX IF NOT EXISTS ux_tms_yard_movements_active_appointment
ON tms.tms_yard_movements (appointment_id)
WHERE status NOT IN ('CHECKED_OUT', 'DEPARTED');
