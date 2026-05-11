-- ============================================================
-- Inventory Module — Availability Projection Migration
-- internal/inventory/migrations/000002_availability_projection.up.sql
-- Database: wms_core
-- ============================================================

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
