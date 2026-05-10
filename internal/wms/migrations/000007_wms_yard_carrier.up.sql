-- ============================================================
-- WMS Module — Yard Management & Carrier Integration Migration
-- internal/wms/migrations/000007_wms_yard_carrier.up.sql
-- Database: wms_core
-- ============================================================

-- Yard Slots: Physical parking spaces in the warehouse yard
CREATE TABLE IF NOT EXISTS wms.wms_yard_slots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    slot_code VARCHAR(50) NOT NULL,
    slot_type SMALLINT NOT NULL DEFAULT 1, -- 1=Inbound, 2=Outbound, 3=General
    is_occupied BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_yard_slots_code ON wms.wms_yard_slots(tenant_id, warehouse_id, slot_code);

-- Trailer Tracking: Links trailers to yard slots and dock doors
CREATE TABLE IF NOT EXISTS wms.wms_trailer_tracking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    trailer_no VARCHAR(50) NOT NULL,
    carrier_name VARCHAR(100),
    yard_slot_id UUID,
    dock_id UUID,
    checkin_id UUID,
    status SMALLINT NOT NULL DEFAULT 0, -- 0=InYard, 1=AtDock, 2=Loading, 3=Departed
    arrived_at TIMESTAMPTZ DEFAULT NOW(),
    docked_at TIMESTAMPTZ,
    departed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_trailer_tracking_wh ON wms.wms_trailer_tracking(tenant_id, warehouse_id, status);

-- Inbound Transports: Carrier-level transport visibility & ETA tracking
CREATE TABLE IF NOT EXISTS wms.wms_inbound_transports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    appointment_id UUID,
    carrier_code VARCHAR(50),
    carrier_name VARCHAR(100),
    tracking_no VARCHAR(100),
    vehicle_no VARCHAR(50),
    eta TIMESTAMPTZ,
    actual_arrival TIMESTAMPTZ,
    status SMALLINT NOT NULL DEFAULT 0, -- 0=InTransit, 1=Arrived, 2=Completed
    last_location_lat FLOAT,
    last_location_lon FLOAT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_inbound_transports_apt ON wms.wms_inbound_transports(tenant_id, appointment_id);
