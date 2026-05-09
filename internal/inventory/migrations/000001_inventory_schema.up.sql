-- ============================================================
-- Inventory Module — Inventory Schema Migration
-- internal/inventory/migrations/000001_inventory_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS inventory;
CREATE SCHEMA IF NOT EXISTS projection;

-- ---- inv_stocks (inventory.inventory_balance) -------------------------
-- NOTE: GORM model references this as inv_stocks (TableName).
CREATE TABLE IF NOT EXISTS inv_stocks (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL,
    warehouse_id     UUID NOT NULL,
    sku              VARCHAR(100) NOT NULL,
    product_id       UUID NOT NULL,
    location_id      UUID NOT NULL,
    lot_number       VARCHAR(100),
    serial_number    VARCHAR(100),
    batch_number     VARCHAR(100),
    tracking_type    VARCHAR(20) DEFAULT 'NONE',
    status           VARCHAR(20) DEFAULT 'available',
    strategy         VARCHAR(10) DEFAULT 'FEFO',
    qty_on_hand      DECIMAL(18,6) DEFAULT 0,
    qty_available    DECIMAL(18,6) DEFAULT 0,
    qty_reserved     DECIMAL(18,6) DEFAULT 0,
    qty_allocated    DECIMAL(18,6) DEFAULT 0,
    qty_damaged      DECIMAL(18,6) DEFAULT 0,
    uom              VARCHAR(20)  NOT NULL,
    expiry_date      DATE,
    manufacture_date DATE,
    received_at      TIMESTAMPTZ DEFAULT NOW(),
    supplier_id      UUID,
    purchase_ref     VARCHAR(100),
    unit_cost        DECIMAL(18,4) DEFAULT 0,
    currency         VARCHAR(3) DEFAULT 'USD',
    version          BIGINT DEFAULT 1,
    created_by       UUID,
    updated_by       UUID,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);
CREATE INDEX idx_inv_stocks_tenant    ON inv_stocks (tenant_id);
CREATE INDEX idx_inv_stocks_warehouse ON inv_stocks (warehouse_id);
CREATE INDEX idx_inv_stocks_sku       ON inv_stocks (sku);
CREATE INDEX idx_inv_stocks_status    ON inv_stocks (status);
CREATE INDEX idx_inv_stocks_lookup    ON inv_stocks (warehouse_id, sku, status);
-- Composite index for FEFO strategy (lock target rows efficiently)
CREATE INDEX idx_inv_stocks_fefo      ON inv_stocks (warehouse_id, sku, expiry_date ASC NULLS LAST) WHERE status = 'available';
CREATE UNIQUE INDEX uix_inv_serial    ON inv_stocks (serial_number) WHERE serial_number IS NOT NULL AND serial_number != '';

-- ---- inv_movements (append-only ledger) -------------------------------
CREATE TABLE IF NOT EXISTS inv_movements (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL,
    warehouse_id    UUID        NOT NULL,
    stock_id        UUID        NOT NULL,
    sku             VARCHAR(100) NOT NULL,
    product_id      UUID        NOT NULL,
    location_id     UUID        NOT NULL,
    lot_number      VARCHAR(100),
    serial_number   VARCHAR(100),
    movement_type   VARCHAR(30) NOT NULL,
    direction       VARCHAR(5)  NOT NULL CHECK (direction IN ('in', 'out')),
    quantity        DECIMAL(18,6) NOT NULL CHECK (quantity > 0),
    uom             VARCHAR(20) NOT NULL,
    balance_before  DECIMAL(18,6),
    balance_after   DECIMAL(18,6),
    reference_type  VARCHAR(50),
    reference_id    UUID,
    reason          VARCHAR(255),
    correlation_id  VARCHAR(100),
    created_by      UUID,
    created_at      TIMESTAMPTZ DEFAULT NOW()
    -- NO updated_at — append-only, immutable ledger
);
CREATE INDEX idx_inv_movements_tenant  ON inv_movements (tenant_id);
CREATE INDEX idx_inv_movements_stock   ON inv_movements (stock_id);
CREATE INDEX idx_inv_movements_sku     ON inv_movements (warehouse_id, sku);
CREATE INDEX idx_inv_movements_ref     ON inv_movements (reference_type, reference_id);
CREATE INDEX idx_inv_movements_created ON inv_movements (created_at DESC);

-- ---- inv_reservations ------------------------------------------------
CREATE TABLE IF NOT EXISTS inv_reservations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL,
    warehouse_id    UUID        NOT NULL,
    stock_id        UUID        NOT NULL,
    sku             VARCHAR(100) NOT NULL,
    product_id      UUID        NOT NULL,
    location_id     UUID,
    lot_number      VARCHAR(100),
    quantity        DECIMAL(18,6) NOT NULL,
    uom             VARCHAR(20) NOT NULL,
    status          VARCHAR(20) DEFAULT 'pending',
    reference_type  VARCHAR(50),
    reference_id    UUID,
    expires_at      TIMESTAMPTZ,
    confirmed_at    TIMESTAMPTZ,
    allocated_at    TIMESTAMPTZ,
    released_at     TIMESTAMPTZ,
    created_by      UUID,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_inv_res_tenant  ON inv_reservations (tenant_id);
CREATE INDEX idx_inv_res_stock   ON inv_reservations (stock_id);
CREATE INDEX idx_inv_res_ref     ON inv_reservations (reference_type, reference_id);
CREATE INDEX idx_inv_res_status  ON inv_reservations (status);
CREATE INDEX idx_inv_res_expiry  ON inv_reservations (expires_at) WHERE status IN ('pending', 'confirmed');

-- ---- inventory adjustments -------------------------------------------
CREATE TABLE IF NOT EXISTS inventory_adjustments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID         NOT NULL,
    warehouse_id  UUID         NOT NULL,
    stock_id      UUID         NOT NULL,
    adjustment_type VARCHAR(30) NOT NULL,
    quantity      DECIMAL(18,6) NOT NULL,
    uom           VARCHAR(20)  NOT NULL,
    reason        VARCHAR(255),
    approved_by   UUID,
    created_by    UUID,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

-- ---- cycle counts ---------------------------------------------------
CREATE TABLE IF NOT EXISTS cycle_counts (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID         NOT NULL,
    warehouse_id  UUID         NOT NULL,
    location_id   UUID,
    status        VARCHAR(20) DEFAULT 'pending',
    counted_by    UUID,
    counted_at    TIMESTAMPTZ,
    approved_by   UUID,
    approved_at   TIMESTAMPTZ,
    discrepancy   JSONB,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

-- ---- CQRS Projections ------------------------------------------------
CREATE TABLE IF NOT EXISTS inv_balance_projections (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID         NOT NULL,
    warehouse_id    UUID         NOT NULL,
    sku             VARCHAR(100) NOT NULL,
    product_id      UUID         NOT NULL,
    location_id     UUID,
    lot_number      VARCHAR(100),
    qty_on_hand     DECIMAL(18,6) DEFAULT 0,
    qty_available   DECIMAL(18,6) DEFAULT 0,
    qty_reserved    DECIMAL(18,6) DEFAULT 0,
    qty_allocated   DECIMAL(18,6) DEFAULT 0,
    uom             VARCHAR(20),
    last_movement_id UUID,
    projected_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (tenant_id, warehouse_id, sku)
);
