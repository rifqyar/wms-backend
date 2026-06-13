CREATE SCHEMA IF NOT EXISTS projection;

CREATE TABLE IF NOT EXISTS projection.customer_rma (
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    return_order_id UUID PRIMARY KEY,
    return_no VARCHAR(50) NOT NULL,
    return_status SMALLINT NOT NULL,
    sales_order_id UUID,
    shipment_id UUID,
    refund_status VARCHAR(30) NOT NULL DEFAULT 'NOT_STARTED',
    inspection_result VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projection_customer_rma_scope
    ON projection.customer_rma(tenant_id, customer_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS projection.supplier_dashboard (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    open_purchase_orders INT NOT NULL DEFAULT 0,
    pending_asn INT NOT NULL DEFAULT 0,
    inbound_schedule INT NOT NULL DEFAULT 0,
    supplier_returns INT NOT NULL DEFAULT 0,
    performance_score NUMERIC(8,4) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, supplier_id)
);

CREATE TABLE IF NOT EXISTS projection.supplier_po (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    purchase_order_id UUID PRIMARY KEY,
    po_no VARCHAR(50) NOT NULL,
    po_status SMALLINT NOT NULL,
    expected_arrival_date TIMESTAMPTZ,
    ordered_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    received_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projection_supplier_po_scope
    ON projection.supplier_po(tenant_id, supplier_id, po_status, updated_at DESC);

CREATE TABLE IF NOT EXISTS projection.supplier_asn (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    asn_id UUID PRIMARY KEY,
    asn_no VARCHAR(50) NOT NULL,
    purchase_order_id UUID,
    asn_status SMALLINT NOT NULL,
    expected_arrival TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projection_supplier_asn_scope
    ON projection.supplier_asn(tenant_id, supplier_id, asn_status, updated_at DESC);

CREATE TABLE IF NOT EXISTS projection.supplier_receiving (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    receiving_id UUID PRIMARY KEY,
    purchase_order_id UUID,
    receiving_status SMALLINT NOT NULL,
    accepted_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    rejected_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    pending_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projection_supplier_receiving_scope
    ON projection.supplier_receiving(tenant_id, supplier_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS projection.supplier_returns (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    return_order_id UUID PRIMARY KEY,
    return_no VARCHAR(50) NOT NULL,
    return_status SMALLINT NOT NULL,
    purchase_order_id UUID,
    disposition VARCHAR(80),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projection_supplier_returns_scope
    ON projection.supplier_returns(tenant_id, supplier_id, return_status, updated_at DESC);

CREATE TABLE IF NOT EXISTS projection.supplier_performance (
    tenant_id UUID NOT NULL,
    supplier_id UUID NOT NULL,
    on_time_delivery_pct NUMERIC(8,4) NOT NULL DEFAULT 0,
    asn_accuracy_pct NUMERIC(8,4) NOT NULL DEFAULT 0,
    fill_rate_pct NUMERIC(8,4) NOT NULL DEFAULT 0,
    defect_rate_pct NUMERIC(8,4) NOT NULL DEFAULT 0,
    avg_lead_time_days NUMERIC(12,4) NOT NULL DEFAULT 0,
    acceptance_rate_pct NUMERIC(8,4) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, supplier_id)
);

ALTER TABLE projection.alerts DROP CONSTRAINT IF EXISTS chk_projection_alerts_type;
ALTER TABLE projection.alerts
    ADD CONSTRAINT chk_projection_alerts_type CHECK (alert_type IN (
        'LOW_STOCK',
        'CRITICAL_STOCK',
        'NEGATIVE_INVENTORY',
        'EXPIRING_INVENTORY',
        'BACKORDER_CREATED',
        'BACKORDER_AGING',
        'SLA_BREACH_RISK',
        'SLA_BREACHED',
        'SHIPMENT_DELAY',
        'SHIPMENT_EXCEPTION',
        'REPLENISHMENT_REQUIRED',
        'WAVE_STUCK',
        'PICKING_STUCK',
        'PACKING_STUCK',
        'FAILED_INTEGRATION',
        'FAILED_EVENT',
        'DLQ_MESSAGE',
        'WORKER_OFFLINE',
        'INVOICE_OVERDUE',
        'PAYMENT_OVERDUE',
        'INVOICE_DUE',
        'RMA_APPROVED',
        'PO_CREATED',
        'PO_UPDATED',
        'ASN_REJECTED',
        'INSPECTION_FAILED',
        'SUPPLIER_RETURN_CREATED',
        'APPOINTMENT_UPDATED'
    ));
