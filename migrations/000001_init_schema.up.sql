-- ============================================================
-- WMS Backend — Initial Schema Migration
-- 000001_init_schema.up.sql
-- ============================================================
-- Run with: golang-migrate or GORM AutoMigrate
-- ============================================================

-- Enable UUID extension.
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================
-- IAM Schema (wms_iam database)
-- ============================================================

CREATE TABLE IF NOT EXISTS iam_permissions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(150) UNIQUE NOT NULL,
    module      VARCHAR(100) NOT NULL,
    action      VARCHAR(50)  NOT NULL,
    description TEXT
);

CREATE TABLE IF NOT EXISTS iam_roles (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID        NOT NULL,
    warehouse_id UUID,
    code         VARCHAR(100) NOT NULL,
    name         VARCHAR(255) NOT NULL,
    description  TEXT,
    is_system    BOOLEAN DEFAULT FALSE,
    version      BIGINT  DEFAULT 1,
    created_by   UUID,
    updated_by   UUID,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    updated_at   TIMESTAMPTZ DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ,
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS iam_users (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID,
    email            VARCHAR(255) NOT NULL,
    username         VARCHAR(100),
    password_hash    VARCHAR(255) NOT NULL,
    first_name       VARCHAR(100),
    last_name        VARCHAR(100),
    status           VARCHAR(20) DEFAULT 'active',
    failed_attempts  INT DEFAULT 0,
    locked_until     TIMESTAMPTZ,
    last_login_at    TIMESTAMPTZ,
    must_change_pass BOOLEAN DEFAULT FALSE,
    version          BIGINT DEFAULT 1,
    created_by       UUID,
    updated_by       UUID,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,
    UNIQUE (tenant_id, email),
    UNIQUE (tenant_id, username)
);
CREATE INDEX idx_iam_users_tenant ON iam_users (tenant_id);
CREATE INDEX idx_iam_users_status ON iam_users (status);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES iam_users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES iam_roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       UUID NOT NULL REFERENCES iam_roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES iam_permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS iam_sessions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID        NOT NULL,
    tenant_id           UUID        NOT NULL,
    refresh_token_hash  VARCHAR(64) NOT NULL UNIQUE,
    user_agent          VARCHAR(500),
    ip_address          VARCHAR(45),
    expires_at          TIMESTAMPTZ NOT NULL,
    revoked_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_iam_sessions_user   ON iam_sessions (user_id);
CREATE INDEX idx_iam_sessions_tenant ON iam_sessions (tenant_id);
CREATE INDEX idx_iam_sessions_expiry ON iam_sessions (expires_at);

-- ============================================================
-- Inventory Schema (wms_core database)
-- ============================================================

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
    uom              VARCHAR(20) NOT NULL,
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
CREATE INDEX idx_inv_stocks_tenant      ON inv_stocks (tenant_id);
CREATE INDEX idx_inv_stocks_warehouse   ON inv_stocks (warehouse_id);
CREATE INDEX idx_inv_stocks_sku         ON inv_stocks (sku);
CREATE INDEX idx_inv_stocks_location    ON inv_stocks (location_id);
CREATE INDEX idx_inv_stocks_status      ON inv_stocks (status);
CREATE INDEX idx_inv_stocks_lookup      ON inv_stocks (warehouse_id, sku, status);
CREATE INDEX idx_inv_stocks_fefo        ON inv_stocks (warehouse_id, sku, expiry_date) WHERE status = 'available';
CREATE UNIQUE INDEX uix_inv_serial ON inv_stocks (serial_number) WHERE serial_number IS NOT NULL;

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
    direction       VARCHAR(5)  NOT NULL,
    quantity        DECIMAL(18,6) NOT NULL,
    uom             VARCHAR(20) NOT NULL,
    balance_before  DECIMAL(18,6),
    balance_after   DECIMAL(18,6),
    reference_type  VARCHAR(50),
    reference_id    UUID,
    reason          VARCHAR(255),
    correlation_id  VARCHAR(100),
    created_by      UUID,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_inv_movements_tenant    ON inv_movements (tenant_id);
CREATE INDEX idx_inv_movements_stock     ON inv_movements (stock_id);
CREATE INDEX idx_inv_movements_sku       ON inv_movements (warehouse_id, sku);
CREATE INDEX idx_inv_movements_ref       ON inv_movements (reference_type, reference_id);
CREATE INDEX idx_inv_movements_created   ON inv_movements (created_at DESC);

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
CREATE INDEX idx_inv_reservations_tenant ON inv_reservations (tenant_id);
CREATE INDEX idx_inv_reservations_stock  ON inv_reservations (stock_id);
CREATE INDEX idx_inv_reservations_ref    ON inv_reservations (reference_type, reference_id);
CREATE INDEX idx_inv_reservations_status ON inv_reservations (status);
CREATE INDEX idx_inv_reservations_expiry ON inv_reservations (expires_at) WHERE status IN ('pending','confirmed');

CREATE TABLE IF NOT EXISTS inv_balance_projections (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL,
    warehouse_id    UUID        NOT NULL,
    sku             VARCHAR(100) NOT NULL,
    product_id      UUID        NOT NULL,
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

-- ============================================================
-- Outbox Table (wms_core database)
-- ============================================================

CREATE TABLE IF NOT EXISTS outbox_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID        NOT NULL,
    event_type      VARCHAR(150) NOT NULL,
    payload         JSONB       NOT NULL,
    correlation_id  VARCHAR(100),
    causation_id    VARCHAR(100),
    status          VARCHAR(20) DEFAULT 'pending',
    retry_count     INT DEFAULT 0,
    max_retries     INT DEFAULT 5,
    last_error      TEXT,
    published_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_outbox_status    ON outbox_records (status, retry_count);
CREATE INDEX idx_outbox_tenant    ON outbox_records (tenant_id);
CREATE INDEX idx_outbox_created   ON outbox_records (created_at);

-- ============================================================
-- OMS Schema (wms_core database)
-- ============================================================

CREATE TABLE IF NOT EXISTS oms_orders (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID,
    order_number     VARCHAR(50) NOT NULL,
    order_type       VARCHAR(20) NOT NULL,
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
CREATE INDEX idx_oms_orders_tenant ON oms_orders (tenant_id);
CREATE INDEX idx_oms_orders_status ON oms_orders (status);

CREATE TABLE IF NOT EXISTS oms_order_lines (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id      UUID        NOT NULL REFERENCES oms_orders(id) ON DELETE CASCADE,
    tenant_id     UUID        NOT NULL,
    line_number   INT         NOT NULL,
    sku           VARCHAR(100) NOT NULL,
    product_id    UUID        NOT NULL,
    product_name  VARCHAR(255),
    quantity      DECIMAL(18,6) NOT NULL,
    qty_fulfilled DECIMAL(18,6) DEFAULT 0,
    uom           VARCHAR(20) NOT NULL,
    unit_price    DECIMAL(18,4) NOT NULL,
    tax_rate      DECIMAL(5,4) DEFAULT 0,
    lot_number    VARCHAR(100),
    notes         TEXT,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_oms_lines_order ON oms_order_lines (order_id);

-- ============================================================
-- WMS Schema (wms_core database)
-- ============================================================

CREATE TABLE IF NOT EXISTS wms_inbounds (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID        NOT NULL,
    warehouse_id      UUID        NOT NULL,
    asn_number        VARCHAR(50) NOT NULL,
    status            VARCHAR(20) DEFAULT 'scheduled',
    supplier_id       UUID,
    supplier_name     VARCHAR(255),
    purchase_order_id UUID,
    expected_date     DATE,
    arrived_at        TIMESTAMPTZ,
    completed_at      TIMESTAMPTZ,
    dock_door         VARCHAR(20),
    notes             TEXT,
    extension_data    JSONB,
    version           BIGINT DEFAULT 1,
    created_by        UUID,
    updated_by        UUID,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ,
    UNIQUE (tenant_id, asn_number)
);
CREATE INDEX idx_wms_inbounds_tenant ON wms_inbounds (tenant_id);
CREATE INDEX idx_wms_inbounds_status ON wms_inbounds (status);

CREATE TABLE IF NOT EXISTS wms_inbound_lines (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    inbound_id        UUID        NOT NULL REFERENCES wms_inbounds(id) ON DELETE CASCADE,
    tenant_id         UUID        NOT NULL,
    line_number       INT         NOT NULL,
    sku               VARCHAR(100) NOT NULL,
    product_id        UUID        NOT NULL,
    product_name      VARCHAR(255),
    expected_qty      DECIMAL(18,6) NOT NULL,
    received_qty      DECIMAL(18,6) DEFAULT 0,
    damaged_qty       DECIMAL(18,6) DEFAULT 0,
    uom               VARCHAR(20) NOT NULL,
    lot_number        VARCHAR(100),
    serial_number     VARCHAR(100),
    expiry_date       DATE,
    putaway_location  VARCHAR(50),
    created_at        TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- Workflow, Rules, Forms Schema (wms_core database)
-- ============================================================

CREATE TABLE IF NOT EXISTS workflow_definitions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID        NOT NULL,
    code          VARCHAR(100) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    module        VARCHAR(50) NOT NULL,
    status        VARCHAR(20) DEFAULT 'active',
    initial_state VARCHAR(100) NOT NULL,
    states        JSONB,
    transitions   JSONB,
    version       INT DEFAULT 1,
    created_by    UUID,
    updated_by    UUID,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ,
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS business_rules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL,
    code        VARCHAR(100) NOT NULL,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    rule_type   VARCHAR(30) NOT NULL,
    status      VARCHAR(20) DEFAULT 'active',
    priority    INT DEFAULT 100,
    condition   JSONB,
    action      JSONB,
    applies_to  VARCHAR(100),
    version     BIGINT DEFAULT 1,
    created_by  UUID,
    updated_by  UUID,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ,
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS form_schemas (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID        NOT NULL,
    code           VARCHAR(100) NOT NULL,
    name           VARCHAR(255) NOT NULL,
    description    TEXT,
    module         VARCHAR(50) NOT NULL,
    schema_version INT DEFAULT 1,
    is_active      BOOLEAN DEFAULT TRUE,
    fields         JSONB NOT NULL,
    ui_layout      JSONB,
    version        BIGINT DEFAULT 1,
    created_by     UUID,
    updated_by     UUID,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ,
    UNIQUE (tenant_id, code, schema_version)
);

CREATE TABLE IF NOT EXISTS form_data (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID        NOT NULL,
    schema_id      UUID        NOT NULL,
    schema_code    VARCHAR(100) NOT NULL,
    schema_version INT NOT NULL,
    entity_type    VARCHAR(50) NOT NULL,
    entity_id      UUID        NOT NULL,
    data           JSONB NOT NULL,
    version        BIGINT DEFAULT 1,
    created_by     UUID,
    updated_by     UUID,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ
);
CREATE INDEX idx_form_data_entity ON form_data (entity_type, entity_id);

CREATE TABLE IF NOT EXISTS wms_tasks (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID        NOT NULL,
    task_number      VARCHAR(50) NOT NULL,
    task_type        VARCHAR(30) NOT NULL,
    status           VARCHAR(20) DEFAULT 'pending',
    priority         INT DEFAULT 3,
    assigned_to      UUID,
    assigned_at      TIMESTAMPTZ,
    started_at       TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ,
    due_at           TIMESTAMPTZ,
    reference_type   VARCHAR(50),
    reference_id     UUID,
    from_location_id UUID,
    to_location_id   UUID,
    required_qty     DECIMAL(18,6),
    completed_qty    DECIMAL(18,6) DEFAULT 0,
    sku              VARCHAR(100),
    uom              VARCHAR(20),
    lot_number       VARCHAR(100),
    instructions     TEXT,
    notes            TEXT,
    version          BIGINT DEFAULT 1,
    created_by       UUID,
    updated_by       UUID,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,
    UNIQUE (tenant_id, task_number)
);
CREATE INDEX idx_wms_tasks_tenant   ON wms_tasks (tenant_id);
CREATE INDEX idx_wms_tasks_status   ON wms_tasks (status);
CREATE INDEX idx_wms_tasks_priority ON wms_tasks (priority, created_at);
CREATE INDEX idx_wms_tasks_assignee ON wms_tasks (assigned_to);
