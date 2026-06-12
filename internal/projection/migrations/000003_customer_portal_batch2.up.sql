CREATE SCHEMA IF NOT EXISTS projection;

CREATE TABLE IF NOT EXISTS projection.customer_dashboard (
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    open_orders BIGINT NOT NULL DEFAULT 0,
    pending_shipments BIGINT NOT NULL DEFAULT 0,
    delivered_orders BIGINT NOT NULL DEFAULT 0,
    backorders BIGINT NOT NULL DEFAULT 0,
    recent_activity JSONB NOT NULL DEFAULT '[]'::jsonb,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, customer_id)
);

CREATE TABLE IF NOT EXISTS projection.customer_orders (
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    order_id UUID NOT NULL,
    order_no VARCHAR(50) NOT NULL,
    order_status SMALLINT NOT NULL,
    order_status_name VARCHAR(40) NOT NULL,
    order_date TIMESTAMPTZ NOT NULL,
    requested_ship_date TIMESTAMPTZ,
    warehouse_id UUID,
    total_lines INT NOT NULL DEFAULT 0,
    ordered_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    allocated_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    shipped_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    delivered_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    backorder_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    order_value NUMERIC(18,4) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, customer_id, order_id)
);

CREATE INDEX IF NOT EXISTS idx_customer_orders_lookup
ON projection.customer_orders(tenant_id, customer_id, order_status, order_date DESC);

CREATE TABLE IF NOT EXISTS projection.customer_shipments (
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    shipment_id UUID NOT NULL,
    shipment_no VARCHAR(50) NOT NULL,
    sales_order_id UUID,
    order_no VARCHAR(50),
    carrier_id UUID,
    carrier_name VARCHAR(100),
    tracking_number VARCHAR(100),
    tracking_url VARCHAR(500),
    current_status SMALLINT NOT NULL,
    current_status_name VARCHAR(40) NOT NULL,
    eta TIMESTAMPTZ,
    delivery_history JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, customer_id, shipment_id)
);

CREATE INDEX IF NOT EXISTS idx_customer_shipments_lookup
ON projection.customer_shipments(tenant_id, customer_id, current_status, created_at DESC);
