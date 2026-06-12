-- ============================================================
-- TMS Module - Yard & Dock Management Batch 1
-- Carrier, Vehicle, Driver, and Appointment foundation
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS tms;

CREATE TABLE IF NOT EXISTS tms.tms_carriers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    carrier_code VARCHAR(50) NOT NULL,
    carrier_name VARCHAR(150) NOT NULL,
    contact_name VARCHAR(100),
    phone VARCHAR(30),
    email VARCHAR(150),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, carrier_code)
);

CREATE TABLE IF NOT EXISTS tms.tms_vehicles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    carrier_id UUID NOT NULL REFERENCES tms.tms_carriers(id),
    plate_no VARCHAR(50) NOT NULL,
    vehicle_type VARCHAR(50),
    capacity_weight NUMERIC(14,3) NOT NULL DEFAULT 0,
    capacity_volume NUMERIC(14,3) NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (carrier_id, plate_no)
);

CREATE TABLE IF NOT EXISTS tms.tms_drivers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    carrier_id UUID NOT NULL REFERENCES tms.tms_carriers(id),
    driver_name VARCHAR(150) NOT NULL,
    phone VARCHAR(30),
    license_no VARCHAR(80),
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (carrier_id, license_no)
);

CREATE TABLE IF NOT EXISTS tms.tms_appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    appointment_no VARCHAR(50) NOT NULL,
    appointment_type VARCHAR(20) NOT NULL,
    carrier_id UUID NOT NULL REFERENCES tms.tms_carriers(id),
    vehicle_id UUID REFERENCES tms.tms_vehicles(id),
    driver_id UUID REFERENCES tms.tms_drivers(id),
    trailer_number VARCHAR(80),
    is_drop_and_hook BOOLEAN NOT NULL DEFAULT FALSE,
    inbound_seal_number VARCHAR(80),
    outbound_seal_number VARCHAR(80),
    scheduled_time TIMESTAMPTZ NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'PLANNED',
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, appointment_no)
);

CREATE INDEX IF NOT EXISTS idx_tms_carriers_tenant_active
ON tms.tms_carriers (tenant_id, is_active);

CREATE INDEX IF NOT EXISTS idx_tms_vehicles_carrier_status
ON tms.tms_vehicles (carrier_id, status);

CREATE INDEX IF NOT EXISTS idx_tms_drivers_carrier_status
ON tms.tms_drivers (carrier_id, status);

CREATE INDEX IF NOT EXISTS idx_tms_appointments_tenant_wh_status
ON tms.tms_appointments (tenant_id, warehouse_id, status);

CREATE INDEX IF NOT EXISTS idx_tms_appointments_schedule
ON tms.tms_appointments (tenant_id, warehouse_id, scheduled_time);
