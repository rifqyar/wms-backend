-- Repair schema drift for the sales order create path.
-- Some environments may have marked earlier OMS migrations as applied while
-- missing later columns that the GORM aggregate writes during Create().

CREATE SCHEMA IF NOT EXISTS oms;

ALTER TABLE oms.oms_sales_orders
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS customer_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS sold_to_id UUID,
    ADD COLUMN IF NOT EXISTS sold_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS ship_to_id UUID,
    ADD COLUMN IF NOT EXISTS ship_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS bill_to_id UUID,
    ADD COLUMN IF NOT EXISTS bill_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS delivery_address JSONB,
    ADD COLUMN IF NOT EXISTS billing_address JSONB,
    ADD COLUMN IF NOT EXISTS invoice_status SMALLINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS payment_status SMALLINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS sla_deadline TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS order_type SMALLINT,
    ADD COLUMN IF NOT EXISTS source_document_type VARCHAR(30),
    ADD COLUMN IF NOT EXISTS source_document_id UUID,
    ADD COLUMN IF NOT EXISTS source_document_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS linked_purchase_order_id UUID,
    ADD COLUMN IF NOT EXISTS linked_document_type VARCHAR(30),
    ADD COLUMN IF NOT EXISTS linked_document_id UUID,
    ADD COLUMN IF NOT EXISTS linked_document_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS intercompany BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS buying_tenant_id UUID,
    ADD COLUMN IF NOT EXISTS selling_tenant_id UUID,
    ADD COLUMN IF NOT EXISTS approval_status SMALLINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_by UUID,
    ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_by UUID,
    ADD COLUMN IF NOT EXISTS cancel_reason TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ;

ALTER TABLE oms.oms_sales_order_details
    ADD COLUMN IF NOT EXISTS allocated_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS shipped_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS delivered_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cancelled_qty NUMERIC(18,4) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS backorder_qty NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS line_status SMALLINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS product_snapshot JSONB,
    ADD COLUMN IF NOT EXISTS unit_price NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS tax_amount NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS discount_amount NUMERIC(18,4) DEFAULT 0,
    ADD COLUMN IF NOT EXISTS extension_data JSONB,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_customer_code
    ON oms.oms_sales_orders(tenant_id, customer_code);

CREATE INDEX IF NOT EXISTS idx_oms_sales_order_details_line_lookup
    ON oms.oms_sales_order_details(tenant_id, sales_order_id, line_no);
