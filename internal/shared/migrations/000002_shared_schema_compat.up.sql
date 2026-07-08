-- Ensure shared master tables exist in the canonical shared schema.
-- Early migrations created some shared tables in public on fresh databases.

CREATE SCHEMA IF NOT EXISTS shared;

CREATE TABLE IF NOT EXISTS shared.shared_tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_code VARCHAR(30) NOT NULL,
    tenant_name VARCHAR(100) NOT NULL,
    tenant_type SMALLINT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
BEGIN
    IF to_regclass('public.shared_tenants') IS NOT NULL THEN
        EXECUTE 'INSERT INTO shared.shared_tenants SELECT * FROM public.shared_tenants ON CONFLICT (id) DO NOTHING';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_tenants_tenant_code
ON shared.shared_tenants(tenant_code);

CREATE TABLE IF NOT EXISTS shared.shared_warehouses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_code VARCHAR(30) NOT NULL,
    warehouse_name VARCHAR(100) NOT NULL,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    warehouse_type SMALLINT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
BEGIN
    IF to_regclass('public.shared_warehouses') IS NOT NULL THEN
        EXECUTE 'INSERT INTO shared.shared_warehouses SELECT * FROM public.shared_warehouses ON CONFLICT (id) DO NOTHING';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_warehouses_tenant_code
ON shared.shared_warehouses(tenant_id, warehouse_code);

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
    pick_sequence INT,
    putaway_priority INT,
    replenishment_priority INT
);

DO $$
BEGIN
    IF to_regclass('public.shared_bin_locations') IS NOT NULL THEN
        EXECUTE 'INSERT INTO shared.shared_bin_locations SELECT * FROM public.shared_bin_locations ON CONFLICT (id) DO NOTHING';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_shared_bin_locations_tenant_wh_code
ON shared.shared_bin_locations(tenant_id, warehouse_id, bin_code);
