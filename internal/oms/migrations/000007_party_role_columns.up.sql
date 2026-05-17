-- ============================================================
-- OMS Module - Party role columns (Sold-To, Ship-To, Bill-To)
-- internal/oms/migrations/000007_party_role_columns.up.sql
-- Database: wms_core
--
-- Adds explicit party role references to the sales order header.
-- Sold-To:  the party placing the order (legal customer)
-- Ship-To:  the party receiving the shipment
-- Bill-To:  the party receiving the invoice
--
-- customer_id/customer_code are retained as the "general" customer
-- reference for backward compatibility; the explicit role columns
-- supersede them for enterprise workflows.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS oms;

ALTER TABLE oms.oms_sales_orders
    ADD COLUMN IF NOT EXISTS sold_to_id UUID,
    ADD COLUMN IF NOT EXISTS sold_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS ship_to_id UUID,
    ADD COLUMN IF NOT EXISTS ship_to_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS bill_to_id UUID,
    ADD COLUMN IF NOT EXISTS bill_to_code VARCHAR(50);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_sold_to
    ON oms.oms_sales_orders(tenant_id, sold_to_id);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_ship_to
    ON oms.oms_sales_orders(tenant_id, ship_to_id);

CREATE INDEX IF NOT EXISTS idx_oms_sales_orders_bill_to
    ON oms.oms_sales_orders(tenant_id, bill_to_id);