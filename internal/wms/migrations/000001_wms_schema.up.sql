-- ============================================================
-- WMS Module — Warehouse Execution Schema Migration
-- internal/wms/migrations/000001_wms_schema.up.sql
-- Database: wms_core
-- ============================================================

CREATE SCHEMA IF NOT EXISTS wms;

-- ---- wms_inbounds (inbound_headers) ----------------------------------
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

-- ---- wms_inbound_lines (inbound_details) -----------------------------
CREATE TABLE IF NOT EXISTS wms_inbound_lines (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    inbound_id       UUID         NOT NULL,
    tenant_id        UUID         NOT NULL,
    line_number      INT          NOT NULL,
    sku              VARCHAR(100) NOT NULL,
    product_id       UUID         NOT NULL,
    product_name     VARCHAR(255),
    expected_qty     DECIMAL(18,6) NOT NULL,
    received_qty     DECIMAL(18,6) DEFAULT 0,
    damaged_qty      DECIMAL(18,6) DEFAULT 0,
    uom              VARCHAR(20)  NOT NULL,
    lot_number       VARCHAR(100),
    serial_number    VARCHAR(100),
    expiry_date      DATE,
    putaway_location VARCHAR(50),
    created_at       TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_wms_inbound_lines_header ON wms_inbound_lines (inbound_id);

-- ---- outbound_headers ------------------------------------------------
CREATE TABLE IF NOT EXISTS wms_outbound_headers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID        NOT NULL,
    outbound_number  VARCHAR(50) NOT NULL,
    order_id         UUID,
    status           VARCHAR(20) DEFAULT 'pending',
    priority         INT DEFAULT 3,
    due_date         DATE,
    ship_date        TIMESTAMPTZ,
    carrier_id       UUID,
    extension_data   JSONB,
    version          BIGINT DEFAULT 1,
    created_by       UUID,
    updated_by       UUID,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,
    UNIQUE (tenant_id, outbound_number)
);
CREATE INDEX idx_wms_outbound_tenant ON wms_outbound_headers (tenant_id);
CREATE INDEX idx_wms_outbound_status ON wms_outbound_headers (status);

-- ---- outbound_details ------------------------------------------------
CREATE TABLE IF NOT EXISTS wms_outbound_details (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    outbound_id     UUID         NOT NULL,
    tenant_id       UUID         NOT NULL,
    line_number     INT          NOT NULL,
    sku             VARCHAR(100) NOT NULL,
    product_id      UUID         NOT NULL,
    required_qty    DECIMAL(18,6) NOT NULL,
    picked_qty      DECIMAL(18,6) DEFAULT 0,
    packed_qty      DECIMAL(18,6) DEFAULT 0,
    uom             VARCHAR(20)  NOT NULL,
    lot_number      VARCHAR(100),
    location_id     UUID,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_wms_outbound_detail_header ON wms_outbound_details (outbound_id);

-- ---- wms_tasks (used for wms_tasks GORM model) -----------------------
CREATE TABLE IF NOT EXISTS wms_tasks (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID        NOT NULL,
    task_number      VARCHAR(50) NOT NULL,
    task_type        VARCHAR(30) NOT NULL,  -- receiving, putaway, picking, packing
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
CREATE INDEX idx_wms_tasks_ref      ON wms_tasks (reference_type, reference_id);
