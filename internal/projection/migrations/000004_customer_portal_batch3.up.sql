CREATE SCHEMA IF NOT EXISTS projection;

CREATE TABLE IF NOT EXISTS projection.customer_inventory (
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    product_id UUID NOT NULL,
    inventory_status SMALLINT NOT NULL,
    status_name VARCHAR(50) NOT NULL DEFAULT '',
    qty_on_hand NUMERIC(18,4) NOT NULL DEFAULT 0,
    available_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    allocated_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    quarantine_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    oldest_expiry_date DATE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, customer_id, warehouse_id, product_id, inventory_status)
);

CREATE INDEX IF NOT EXISTS idx_customer_inventory_sku
ON projection.customer_inventory(tenant_id, customer_id, product_id);

CREATE TABLE IF NOT EXISTS projection.customer_billing (
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    invoice_id UUID NOT NULL,
    invoice_no VARCHAR(50) NOT NULL,
    order_no VARCHAR(50) NOT NULL,
    invoice_status VARCHAR(30) NOT NULL,
    currency_code VARCHAR(3) NOT NULL,
    total_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    outstanding_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    issued_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, customer_id, invoice_id)
);

CREATE INDEX IF NOT EXISTS idx_customer_billing_lookup
ON projection.customer_billing(tenant_id, customer_id, invoice_status, created_at DESC);
