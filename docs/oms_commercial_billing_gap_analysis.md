# OMS Commercial Billing - Batch 1 Gap Analysis

## Existing Schema Findings

The existing platform SaaS billing schema is under `billing.*` and contains tenant subscription, platform invoice, invoice item, payment, and usage meter tables. It is intentionally not reused for OMS commercial goods billing.

The existing OMS schema supports commercial source documents:

- `oms.oms_sales_orders`
- `oms.oms_sales_order_details`
- `oms.oms_purchase_orders`
- `oms.oms_purchase_order_details`
- `oms.oms_shipments`
- `oms.oms_shipment_details`
- `wms.wms_inbound_headers`
- `wms.wms_inbound_details`

Existing OMS sales orders include coarse `invoice_status` and `payment_status` flags. These are useful as order-level lifecycle indicators, but they do not represent invoice documents or invoice lines.

## Gap Matrix

| Capability | Existing Support | Batch 1 Action |
| --- | --- | --- |
| AR sales invoice header | Missing | Added `oms.ar_invoices` |
| AR invoice lines | Missing | Added `oms.ar_invoice_lines` |
| AP vendor bill header | Missing | Added `oms.ap_vendor_bills` |
| AP vendor bill lines | Missing | Added `oms.ap_vendor_bill_lines` |
| Tax rules | Missing | Added `oms.tax_rules` |
| Discount rules | Missing | Added `oms.discount_rules` |
| Invoice status lifecycle | Partial order flags only | Added document statuses on AR/AP headers |
| Invoice numbering | Missing | Added unique `invoice_no` / `bill_no` columns and `oms.invoice_number_sequences` |
| Duplicate invoice prevention | Missing | Added AR `idempotency_key` unique constraint and line source uniqueness |
| 3-way matching records | Missing | Added `oms.invoice_matching_results` |
| Invoice events | Missing | Added `oms.invoice_events` |
| Invoice approvals | Missing document-level approval history | Added header audit fields and `oms.invoice_approvals` |
| Partial shipment invoicing | Shipment lines exist, no invoice link | Added `shipment_detail_id` support on AR invoice lines |

## Migration Added

`internal/oms/migrations/000009_oms_commercial_billing.up.sql`

This migration keeps OMS commercial billing in the `oms` schema and does not duplicate or modify the SaaS billing tables in `billing.*`.

## Batch 1 Tables Added

- `oms.invoice_number_sequences`
- `oms.ar_invoices`
- `oms.ar_invoice_lines`
- `oms.ap_vendor_bills`
- `oms.ap_vendor_bill_lines`
- `oms.invoice_matching_results`
- `oms.invoice_approvals`
- `oms.tax_rules`
- `oms.discount_rules`
- `oms.invoice_events`
