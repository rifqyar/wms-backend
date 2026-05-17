# OMS Sales Order E2E Scenarios

These scenarios use the master-data seeder and the Insomnia collections in this repository. All examples use business document numbers and master-data codes for the sales-order APIs; UUID placeholders remain only where the current PO/WMS APIs still require internal identifiers.

## Demo Credentials

- Platform super admin: `superadmin@wms.local` / `Password123!`
- Frozen tenant admin: `admin.tenant@FROZEN.wms.local` / `Password123!`
- Frozen tenant id: `11111111-1111-1111-1111-111111111111`

## Seeded Demo Records

- Allocatable sales order: `SO-DEMO-FROZEN-ALLOC`
- Held sales order: `SO-DEMO-FROZEN-HOLD`
- Intercompany buyer PO: `PO-DEMO-FROZEN-INTERCO`
- Intercompany seller SO: `SO-DEMO-INDO-INTERCO`
- Frozen warehouse: `WH-FROZEN-JKT`
- Frozen customer: `CUST-FROZEN-01`
- Frozen SKUs: `FRZ-AYAM-UTUH-001`, `FRZ-DAGING-SAPI-001`

## Scenario 1: Standard Sales Order Lifecycle

1. Login as `admin.tenant@FROZEN.wms.local`.
2. Create a sales order with `customer_code`, `warehouse_code`, and line `product_code`.
3. Submit the order: `POST /api/v1/oms/sales-orders/{order_no}/submit`.
4. Approve the order: `POST /api/v1/oms/sales-orders/{order_no}/approve`.
5. Soft allocate the order: `POST /api/v1/oms/sales-orders/{order_no}/allocate`.
6. Verify the response reports `hard_allocation=false` and includes any partial/backorder quantity by line.

## Scenario 2: Partial Allocation and Backorder

1. Fetch `SO-DEMO-FROZEN-ALLOC`.
2. Allocate it with `warehouse_code=WH-FROZEN-JKT` and `strategy=1` for FEFO.
3. Expected behavior: the chicken line can allocate from ATP, while the beef line demonstrates partial allocation/backorder because seeded ATP is lower than ordered demand.
4. Confirm an outbound demand document is linked, but no bin, batch, or serial is hard-reserved by OMS.

## Scenario 3: Order Hold Blocks Fulfillment

1. Fetch `SO-DEMO-FROZEN-HOLD`.
2. Attempt allocation and expect a conflict because the order is `ON_HOLD`.
3. Release hold: `POST /api/v1/oms/sales-orders/SO-DEMO-FROZEN-HOLD/release-hold`.
4. Re-fetch the order and confirm it returns to the previous workflow state and line statuses are restored from hold state.

## Scenario 4: Intercompany Traceability

1. Fetch buyer-side PO `PO-DEMO-FROZEN-INTERCO` from the Frozen tenant.
2. Fetch seller-side SO `SO-DEMO-INDO-INTERCO` from the Indofood tenant.
3. Confirm the seller SO has `source_document_type=PURCHASE_ORDER` and references the buyer PO.
4. Confirm the buyer PO has a linked sales-order reference back to the seller SO.

## Scenario 5: Async Intercompany Automation

1. Create a new Frozen purchase order for supplier `INT-INDOFOOD`.
2. The PO transaction commits independently and emits `PurchaseOrderCreated` through the transactional outbox.
3. Let the outbox worker process the event.
4. Confirm the consumer creates the linked Indofood sales order in a separate transaction.
5. Re-run or retry the event and confirm idempotency: no duplicate seller SO is created for the same source PO.
