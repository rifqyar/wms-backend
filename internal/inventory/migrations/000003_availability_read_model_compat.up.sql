-- ============================================================
-- Inventory Module — Availability Read Model Compatibility
-- internal/inventory/migrations/000003_availability_read_model_compat.up.sql
-- Database: wms_core
-- ============================================================
--
-- Purpose:
-- Ensure projection.availability_read_model exists in environments that
-- were migrated before 000002_availability_projection.up.sql was introduced.
-- This migration is idempotent and safe to run repeatedly.

CREATE SCHEMA IF NOT EXISTS projection;

CREATE TABLE IF NOT EXISTS projection.availability_read_model (
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    total_qty_on_hand NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_qty_allocated NUMERIC(18,4) NOT NULL DEFAULT 0,
    allocatable_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    last_calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, warehouse_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_availability_lookup
ON projection.availability_read_model (
    tenant_id,
    warehouse_id,
    product_id
);

-- Backfill from legacy projection.inventory_availability if that table exists.
DO $$
BEGIN
    IF to_regclass('projection.inventory_availability') IS NOT NULL THEN
        INSERT INTO projection.availability_read_model (
            tenant_id,
            warehouse_id,
            product_id,
            total_qty_on_hand,
            total_qty_allocated,
            allocatable_qty,
            last_calculated_at
        )
        SELECT
            tenant_id,
            warehouse_id,
            product_id,
            COALESCE(qty_on_hand, 0),
            COALESCE(qty_allocated, 0),
            COALESCE(qty_available, 0),
            COALESCE(updated_at, NOW())
        FROM projection.inventory_availability
        ON CONFLICT (tenant_id, warehouse_id, product_id) DO NOTHING;
    END IF;
END $$;
