-- ============================================================
-- OMS Module — Order Management Schema Migration
-- internal/oms/migrations/000001_oms_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

-- ---- oms_orders (sales_orders) ---------------------------------------
CREATE TABLE IF NOT EXISTS oms_orders (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID,
    order_number     VARCHAR(50) NOT NULL,
    order_type       VARCHAR(20) NOT NULL,  -- 'sales', 'purchase', 'return'
    status           VARCHAR(20) DEFAULT 'draft',
    customer_id      UUID,
    customer_name    VARCHAR(255),
    supplier_id      UUID,
    supplier_name    VARCHAR(255),
    ship_to          JSONB,
    bill_to          JSONB,
    currency         VARCHAR(3) DEFAULT 'USD',
    total_amount     DECIMAL(18,4) DEFAULT 0,
    tax_amount       DECIMAL(18,4) DEFAULT 0,
    notes            TEXT,
    required_date    DATE,
    confirmed_at     TIMESTAMPTZ,
    shipped_at       TIMESTAMPTZ,
    delivered_at     TIMESTAMPTZ,
    cancelled_at     TIMESTAMPTZ,
    external_ref     VARCHAR(100),
    extension_data   JSONB,
    version          BIGINT DEFAULT 1,
    created_by       UUID,
    updated_by       UUID,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,
    UNIQUE (tenant_id, order_number)
);
CREATE INDEX idx_oms_orders_tenant   ON oms_orders (tenant_id);
CREATE INDEX idx_oms_orders_status   ON oms_orders (status);
CREATE INDEX idx_oms_orders_customer ON oms_orders (customer_id);

-- ---- oms_order_lines (sales/purchase order details) ------------------
CREATE TABLE IF NOT EXISTS oms_order_lines (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id      UUID         NOT NULL,
    tenant_id     UUID         NOT NULL,
    line_number   INT          NOT NULL,
    sku           VARCHAR(100) NOT NULL,
    product_id    UUID         NOT NULL,
    product_name  VARCHAR(255),
    quantity      DECIMAL(18,6) NOT NULL,
    qty_fulfilled DECIMAL(18,6) DEFAULT 0,
    uom           VARCHAR(20)  NOT NULL,
    unit_price    DECIMAL(18,4) NOT NULL,
    tax_rate      DECIMAL(5,4) DEFAULT 0,
    lot_number    VARCHAR(100),
    notes         TEXT,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_oms_lines_order ON oms_order_lines (order_id);

-- ---- allocations (order-inventory reservation links) ------------------
CREATE TABLE IF NOT EXISTS oms_allocations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL,
    order_id        UUID        NOT NULL,
    order_line_id   UUID        NOT NULL,
    reservation_id  UUID,
    sku             VARCHAR(100) NOT NULL,
    allocated_qty   DECIMAL(18,6) NOT NULL,
    status          VARCHAR(20) DEFAULT 'pending',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    released_at     TIMESTAMPTZ
);
CREATE INDEX idx_oms_allocations_order ON oms_allocations (order_id);

-- ---- return orders ---------------------------------------------------
CREATE TABLE IF NOT EXISTS oms_return_orders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL,
    return_number   VARCHAR(50) NOT NULL,
    original_order_id UUID,
    status          VARCHAR(20) DEFAULT 'draft',
    reason          TEXT,
    total_amount    DECIMAL(18,4) DEFAULT 0,
    created_by      UUID,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE (tenant_id, return_number)
);

CREATE TABLE IF NOT EXISTS oms_return_order_details (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    return_order_id UUID NOT NULL,
    sku            VARCHAR(100) NOT NULL,
    quantity       DECIMAL(18,6) NOT NULL,
    uom            VARCHAR(20)  NOT NULL,
    lot_number     VARCHAR(100),
    reason         TEXT,
    created_at     TIMESTAMPTZ DEFAULT NOW()
);
