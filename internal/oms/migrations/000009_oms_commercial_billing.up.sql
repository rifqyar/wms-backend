-- OMS Commercial Billing: AR invoices, AP vendor bills, 3-way matching,
-- and tenant-scoped tax/discount rule configuration.

CREATE SCHEMA IF NOT EXISTS oms;

CREATE TABLE IF NOT EXISTS oms.invoice_number_sequences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    document_type VARCHAR(20) NOT NULL,
    prefix VARCHAR(20) NOT NULL,
    fiscal_year INT NOT NULL,
    next_number BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, document_type, fiscal_year)
);

CREATE TABLE IF NOT EXISTS oms.ar_invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    invoice_no VARCHAR(50) NOT NULL,
    sales_order_id UUID NOT NULL,
    order_no VARCHAR(50) NOT NULL,
    shipment_id UUID,
    shipment_no VARCHAR(50),
    bill_to_id UUID,
    bill_to_code VARCHAR(50),
    customer_id UUID NOT NULL,
    customer_code VARCHAR(50),
    invoice_status VARCHAR(30) NOT NULL DEFAULT 'GENERATED',
    currency_code VARCHAR(3) NOT NULL DEFAULT 'IDR',
    subtotal_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    calculation_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb,
    idempotency_key VARCHAR(150) NOT NULL,
    issued_at TIMESTAMPTZ DEFAULT NOW(),
    approved_at TIMESTAMPTZ,
    approved_by UUID,
    cancelled_at TIMESTAMPTZ,
    cancelled_by UUID,
    cancel_reason TEXT,
    paid_at TIMESTAMPTZ,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, invoice_no),
    UNIQUE(tenant_id, idempotency_key)
);

CREATE TABLE IF NOT EXISTS oms.ar_invoice_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    ar_invoice_id UUID NOT NULL REFERENCES oms.ar_invoices(id) ON DELETE CASCADE,
    sales_order_detail_id UUID NOT NULL,
    shipment_detail_id UUID,
    line_no INT NOT NULL,
    product_id UUID NOT NULL,
    product_code VARCHAR(80),
    description TEXT,
    shipped_qty NUMERIC(18,4) NOT NULL,
    invoiced_qty NUMERIC(18,4) NOT NULL,
    unit_price NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    line_total NUMERIC(18,4) NOT NULL DEFAULT 0,
    calculation_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, ar_invoice_id, line_no),
    UNIQUE(tenant_id, sales_order_detail_id, shipment_detail_id)
);

CREATE TABLE IF NOT EXISTS oms.ap_vendor_bills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    bill_no VARCHAR(50) NOT NULL,
    supplier_invoice_no VARCHAR(80) NOT NULL,
    purchase_order_id UUID NOT NULL,
    po_no VARCHAR(50) NOT NULL,
    inbound_header_id UUID,
    inbound_no VARCHAR(50),
    supplier_id UUID NOT NULL,
    supplier_code VARCHAR(50),
    bill_status VARCHAR(30) NOT NULL DEFAULT 'RECEIVED',
    matching_status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    currency_code VARCHAR(3) NOT NULL DEFAULT 'IDR',
    subtotal_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    qty_tolerance NUMERIC(18,4) NOT NULL DEFAULT 0,
    price_tolerance_pct NUMERIC(9,4) NOT NULL DEFAULT 0,
    calculation_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb,
    received_at TIMESTAMPTZ DEFAULT NOW(),
    approved_at TIMESTAMPTZ,
    approved_by UUID,
    rejected_at TIMESTAMPTZ,
    rejected_by UUID,
    reject_reason TEXT,
    paid_at TIMESTAMPTZ,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, bill_no),
    UNIQUE(tenant_id, supplier_id, supplier_invoice_no)
);

CREATE TABLE IF NOT EXISTS oms.ap_vendor_bill_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    ap_vendor_bill_id UUID NOT NULL REFERENCES oms.ap_vendor_bills(id) ON DELETE CASCADE,
    purchase_order_detail_id UUID,
    line_no INT NOT NULL,
    product_id UUID NOT NULL,
    product_code VARCHAR(80),
    description TEXT,
    po_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    received_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    invoice_qty NUMERIC(18,4) NOT NULL,
    po_unit_price NUMERIC(18,4) NOT NULL DEFAULT 0,
    invoice_unit_price NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    line_total NUMERIC(18,4) NOT NULL DEFAULT 0,
    calculation_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, ap_vendor_bill_id, line_no)
);

CREATE TABLE IF NOT EXISTS oms.invoice_matching_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    ap_vendor_bill_id UUID NOT NULL REFERENCES oms.ap_vendor_bills(id) ON DELETE CASCADE,
    ap_vendor_bill_line_id UUID,
    matching_status VARCHAR(30) NOT NULL,
    result_code VARCHAR(40) NOT NULL,
    severity VARCHAR(20) NOT NULL DEFAULT 'INFO',
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    tolerance_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS oms.invoice_approvals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    invoice_type VARCHAR(10) NOT NULL,
    invoice_id UUID NOT NULL,
    approval_status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    approval_level INT NOT NULL DEFAULT 1,
    approver_id UUID,
    decision_reason TEXT,
    decision_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    decided_at TIMESTAMPTZ,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS oms.tax_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    rule_code VARCHAR(50) NOT NULL,
    rule_name VARCHAR(150) NOT NULL,
    tax_type VARCHAR(30) NOT NULL DEFAULT 'VAT',
    rate NUMERIC(9,4) NOT NULL DEFAULT 0,
    is_tax_exempt BOOLEAN NOT NULL DEFAULT FALSE,
    customer_code VARCHAR(50),
    product_code VARCHAR(80),
    category_code VARCHAR(80),
    warehouse_code VARCHAR(50),
    priority INT NOT NULL DEFAULT 100,
    effective_from DATE NOT NULL DEFAULT CURRENT_DATE,
    effective_to DATE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, rule_code)
);

CREATE TABLE IF NOT EXISTS oms.discount_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    rule_code VARCHAR(50) NOT NULL,
    rule_name VARCHAR(150) NOT NULL,
    discount_type VARCHAR(30) NOT NULL,
    discount_scope VARCHAR(30) NOT NULL,
    rate NUMERIC(9,4) NOT NULL DEFAULT 0,
    amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    min_qty NUMERIC(18,4),
    min_amount NUMERIC(18,4),
    customer_code VARCHAR(50),
    product_code VARCHAR(80),
    category_code VARCHAR(80),
    promo_code VARCHAR(50),
    priority INT NOT NULL DEFAULT 100,
    effective_from DATE NOT NULL DEFAULT CURRENT_DATE,
    effective_to DATE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, rule_code)
);

CREATE TABLE IF NOT EXISTS oms.invoice_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    invoice_type VARCHAR(10) NOT NULL,
    invoice_id UUID NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    event_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ar_invoices_tenant_status
    ON oms.ar_invoices(tenant_id, invoice_status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ar_invoices_order
    ON oms.ar_invoices(tenant_id, sales_order_id);
CREATE INDEX IF NOT EXISTS idx_ar_invoice_lines_source
    ON oms.ar_invoice_lines(tenant_id, sales_order_detail_id, shipment_detail_id);
CREATE INDEX IF NOT EXISTS idx_ap_vendor_bills_tenant_status
    ON oms.ap_vendor_bills(tenant_id, bill_status, matching_status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ap_vendor_bills_po
    ON oms.ap_vendor_bills(tenant_id, purchase_order_id);
CREATE INDEX IF NOT EXISTS idx_invoice_matching_bill
    ON oms.invoice_matching_results(tenant_id, ap_vendor_bill_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_invoice_approvals_invoice
    ON oms.invoice_approvals(tenant_id, invoice_type, invoice_id, approval_status);
CREATE INDEX IF NOT EXISTS idx_tax_rules_lookup
    ON oms.tax_rules(tenant_id, is_active, priority, customer_code, product_code, category_code, warehouse_code);
CREATE INDEX IF NOT EXISTS idx_discount_rules_lookup
    ON oms.discount_rules(tenant_id, is_active, priority, discount_scope, customer_code, product_code, category_code);
CREATE INDEX IF NOT EXISTS idx_invoice_events_invoice
    ON oms.invoice_events(tenant_id, invoice_type, invoice_id, created_at DESC);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_ar_invoice_status') THEN
        ALTER TABLE oms.ar_invoices
            ADD CONSTRAINT chk_oms_ar_invoice_status
            CHECK (invoice_status IN ('DRAFT', 'GENERATED', 'APPROVED', 'SENT', 'PARTIALLY_PAID', 'PAID', 'CANCELLED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_vendor_bill_status') THEN
        ALTER TABLE oms.ap_vendor_bills
            ADD CONSTRAINT chk_oms_vendor_bill_status
            CHECK (bill_status IN ('DRAFT', 'RECEIVED', 'MATCHING', 'MATCHED', 'MISMATCH', 'APPROVED', 'REJECTED', 'PAID', 'CANCELLED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_vendor_bill_matching_status') THEN
        ALTER TABLE oms.ap_vendor_bills
            ADD CONSTRAINT chk_oms_vendor_bill_matching_status
            CHECK (matching_status IN ('PENDING', 'MATCHED', 'MISMATCH', 'APPROVED_WITH_EXCEPTION', 'REJECTED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_invoice_matching_status') THEN
        ALTER TABLE oms.invoice_matching_results
            ADD CONSTRAINT chk_oms_invoice_matching_status
            CHECK (matching_status IN ('PENDING', 'MATCHED', 'MISMATCH', 'APPROVED_WITH_EXCEPTION', 'REJECTED')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_invoice_matching_result_code') THEN
        ALTER TABLE oms.invoice_matching_results
            ADD CONSTRAINT chk_oms_invoice_matching_result_code
            CHECK (result_code IN ('MATCHED', 'QTY_MISMATCH', 'PRICE_MISMATCH', 'OVER_BILLED', 'UNDER_RECEIVED', 'TAX_MISMATCH')) NOT VALID;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_oms_invoice_approval_status') THEN
        ALTER TABLE oms.invoice_approvals
            ADD CONSTRAINT chk_oms_invoice_approval_status
            CHECK (approval_status IN ('PENDING', 'APPROVED', 'REJECTED', 'APPROVED_WITH_EXCEPTION')) NOT VALID;
    END IF;
END $$;
