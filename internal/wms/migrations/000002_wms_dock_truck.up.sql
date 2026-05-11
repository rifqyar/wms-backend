-- ============================================================
-- WMS Module — Dock Appointments & Truck Checkins Migration
-- internal/wms/migrations/000002_wms_dock_truck.up.sql
-- Database: wms_core
-- ============================================================

-- Dock Appointments: scheduling inbound/outbound dock reservations.
-- Linked to a dock and optionally to an inbound header.
CREATE TABLE IF NOT EXISTS wms.wms_dock_appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    dock_id UUID NOT NULL,
    inbound_header_id UUID,
    appointment_no VARCHAR(50) NOT NULL,
    appointment_status SMALLINT NOT NULL DEFAULT 0,
    appointment_type SMALLINT NOT NULL DEFAULT 1,
    scheduled_start TIMESTAMPTZ NOT NULL,
    scheduled_end TIMESTAMPTZ NOT NULL,
    carrier_name VARCHAR(100),
    vehicle_no VARCHAR(50),
    driver_name VARCHAR(100),
    driver_phone VARCHAR(30),
    notes TEXT,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, appointment_no),
    CONSTRAINT fk_dock FOREIGN KEY (dock_id) REFERENCES wms.wms_docks(id),
    CONSTRAINT chk_schedule CHECK (scheduled_end > scheduled_start)
);

CREATE INDEX IF NOT EXISTS idx_dock_appointments_schedule
    ON wms.wms_dock_appointments (tenant_id, warehouse_id, dock_id, scheduled_start, scheduled_end);

CREATE INDEX IF NOT EXISTS idx_dock_appointments_inbound
    ON wms.wms_dock_appointments (tenant_id, inbound_header_id)
    WHERE inbound_header_id IS NOT NULL;

-- Truck Checkins: recording physical arrival of trucks at the warehouse.
CREATE TABLE IF NOT EXISTS wms.wms_truck_checkins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    appointment_id UUID,
    inbound_header_id UUID,
    checkin_no VARCHAR(50) NOT NULL,
    checkin_status SMALLINT NOT NULL DEFAULT 0,
    vehicle_no VARCHAR(50),
    driver_name VARCHAR(100),
    driver_license VARCHAR(50),
    seal_no VARCHAR(50),
    checkin_time TIMESTAMPTZ,
    checkout_time TIMESTAMPTZ,
    dock_id UUID,
    notes TEXT,
    checked_in_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, checkin_no)
);

CREATE INDEX IF NOT EXISTS idx_truck_checkins_warehouse
    ON wms.wms_truck_checkins (tenant_id, warehouse_id, checkin_status);

CREATE INDEX IF NOT EXISTS idx_truck_checkins_appointment
    ON wms.wms_truck_checkins (tenant_id, appointment_id)
    WHERE appointment_id IS NOT NULL;
