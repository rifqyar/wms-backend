-- ============================================================
-- OMS Module - Enterprise Sales Order orchestration gaps
-- internal/oms/migrations/000003_sales_order_enterprise_gaps.up.sql
-- Database: wms_core
--
-- Migration SQL is the source of truth. This migration extends
-- existing canonical tables only; it does not create duplicate order
-- tables.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;
CREATE SCHEMA IF NOT EXISTS master;
CREATE SCHEMA IF NOT EXISTS wms;

-- Sales order header ownership, approval, and linked-document traceability.
ALTER TABLE oms.oms_sales_orders
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS customer_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS source_document_type VARCHAR(30),
    ADD COLUMN IF NOT EXISTS source_document_id UUID,
    ADD COLUMN IF NOT EXISTS source_document_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS linked_purchase_order_id UUID,
    ADD COLUMN IF NOT EXISTS intercompany BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS buying_tenant_id UUID,
    ADD COLUMN IF NOT EXISTS selling_tenant_id UUID,
    ADD COLUMN IF NOT EXISTS approval_status SMALLINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_by UUID,
    ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_by UUID,
    ADD COLUMN IF NOT EXISTS cancel_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_tenant_warehouse
ON oms.oms_sales_orders(tenant_id, warehouse_id);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_customer_code
ON oms.oms_sales_orders(tenant_id, customer_code);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_linked_po
ON oms.oms_sales_orders(tenant_id, linked_purchase_order_id);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_intercompany
ON oms.oms_sales_orders(intercompany, buying_tenant_id, selling_tenant_id);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_source_doc
ON oms.oms_sales_orders(tenant_id, source_document_type, source_document_no);

-- Purchase order header ownership, approval, and linked-document traceability.
ALTER TABLE oms.oms_purchase_orders
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS supplier_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS source_document_type VARCHAR(30),
    ADD COLUMN IF NOT EXISTS source_document_id UUID,
    ADD COLUMN IF NOT EXISTS source_document_no VARCHAR(50),
    ADD COLUMN IF NOT EXISTS linked_sales_order_id UUID,
    ADD COLUMN IF NOT EXISTS intercompany BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS buying_tenant_id UUID,
    ADD COLUMN IF NOT EXISTS selling_tenant_id UUID,
    ADD COLUMN IF NOT EXISTS approval_status SMALLINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_by UUID,
    ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_by UUID,
    ADD COLUMN IF NOT EXISTS cancel_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_oms_purchase_orders_tenant_warehouse
ON oms.oms_purchase_orders(tenant_id, warehouse_id);

CREATE INDEX IF NOT EXISTS idx_oms_purchase_orders_supplier_code
ON oms.oms_purchase_orders(tenant_id, supplier_code);

CREATE INDEX IF NOT EXISTS idx_oms_purchase_orders_linked_so
ON oms.oms_purchase_orders(tenant_id, linked_sales_order_id);

CREATE INDEX IF NOT EXISTS idx_oms_purchase_orders_intercompany
ON oms.oms_purchase_orders(intercompany, buying_tenant_id, selling_tenant_id);

CREATE INDEX IF NOT EXISTS idx_oms_purchase_orders_source_doc
ON oms.oms_purchase_orders(tenant_id, source_document_type, source_document_no);

-- Party master can explicitly identify another tenant as an internal party.
ALTER TABLE master.ms_suppliers
    ADD COLUMN IF NOT EXISTS internal_tenant_id UUID;

ALTER TABLE master.ms_customers
    ADD COLUMN IF NOT EXISTS internal_tenant_id UUID;

CREATE INDEX IF NOT EXISTS idx_ms_suppliers_internal_tenant
ON master.ms_suppliers(tenant_id, internal_tenant_id);

CREATE INDEX IF NOT EXISTS idx_ms_customers_internal_tenant
ON master.ms_customers(tenant_id, internal_tenant_id);

-- WMS outbound documents can be generated from sales orders without relying
-- on unstructured extension_data.
ALTER TABLE wms.wms_outbound_headers
    ADD COLUMN IF NOT EXISTS sales_order_id UUID;

ALTER TABLE wms.wms_outbound_details
    ADD COLUMN IF NOT EXISTS sales_order_detail_id UUID;

CREATE INDEX IF NOT EXISTS idx_wms_outbound_headers_sales_order
ON wms.wms_outbound_headers(tenant_id, sales_order_id);

CREATE INDEX IF NOT EXISTS idx_wms_outbound_details_sales_order_detail
ON wms.wms_outbound_details(tenant_id, sales_order_detail_id);
