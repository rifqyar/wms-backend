-- ============================================================
-- RMA Financial Actions — AR Credit Memo tables
-- internal/oms/migrations/000015_ar_credit_memo.up.sql
-- Database: wms_core
-- ============================================================

CREATE TABLE IF NOT EXISTS oms.ar_credit_memos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    credit_memo_no VARCHAR(50) NOT NULL,
    return_order_id UUID NOT NULL,
    return_no VARCHAR(50) NOT NULL,
    sales_order_id UUID,
    customer_id UUID NOT NULL,
    customer_code VARCHAR(50),
    credit_memo_status VARCHAR(30) NOT NULL DEFAULT 'GENERATED',
    currency_code VARCHAR(3) NOT NULL DEFAULT 'IDR',
    subtotal_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    calculation_breakdown JSONB NOT NULL DEFAULT '{}',
    idempotency_key VARCHAR(150) NOT NULL,
    approved_at TIMESTAMPTZ,
    approved_by UUID,
    applied_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    cancel_reason TEXT,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, credit_memo_no),
    UNIQUE(tenant_id, idempotency_key)
);

CREATE TABLE IF NOT EXISTS oms.ar_credit_memo_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    ar_credit_memo_id UUID NOT NULL,
    return_order_detail_id UUID,
    sales_order_detail_id UUID,
    product_id UUID NOT NULL,
    line_no INT NOT NULL,
    credited_qty NUMERIC(18,4) NOT NULL,
    unit_price NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(18,4) NOT NULL DEFAULT 0,
    line_total NUMERIC(18,4) NOT NULL DEFAULT 0,
    calculation_breakdown JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ar_credit_memos_tenant_status
    ON oms.ar_credit_memos(tenant_id, credit_memo_status);
CREATE INDEX IF NOT EXISTS idx_ar_credit_memos_tenant_return
    ON oms.ar_credit_memos(tenant_id, return_order_id);
CREATE INDEX IF NOT EXISTS idx_ar_credit_memo_lines_credit_memo
    ON oms.ar_credit_memo_lines(tenant_id, ar_credit_memo_id);