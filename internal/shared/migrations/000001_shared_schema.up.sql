-- ============================================================
-- Rules Module — Dynamic Business Rule Engine Migration
-- internal/rules/migrations/000001_rules_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS shared;

CREATE TABLE IF NOT EXISTS shared.shared_tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_code VARCHAR(30) NOT NULL UNIQUE,
    tenant_name VARCHAR(100) NOT NULL,
    tenant_type SMALLINT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS shared.shared_warehouses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_code VARCHAR(30) NOT NULL,
    warehouse_name VARCHAR(100) NOT NULL,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    warehouse_type SMALLINT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, warehouse_code)
);

CREATE TABLE IF NOT EXISTS shared.shared_bin_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    bin_code VARCHAR(50) NOT NULL,
    aisle VARCHAR(20),
    rack VARCHAR(20),
    level_no VARCHAR(20),
    position_no VARCHAR(20),
    bin_type SMALLINT NOT NULL,
    capacity_volume NUMERIC(18,4),
    capacity_weight NUMERIC(18,4),
    is_pickable BOOLEAN DEFAULT TRUE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, warehouse_id, bin_code)
);
ALTER TABLE shared.shared_bin_locations
add column if not EXISTS pick_sequence INT,
add column if not EXISTS putaway_priority INT,
add column if not EXISTS replenishment_priority INT;

CREATE TABLE IF NOT EXISTS shared.shared_uoms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    uom_code VARCHAR(20) NOT NULL UNIQUE,
    uom_name VARCHAR(50) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
