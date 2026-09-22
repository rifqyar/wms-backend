# ERP Integration Tenant Onboarding Guide

Last reviewed: 2026-07-15

## Prerequisites

- Tenant exists.
- Warehouse records exist.
- Products, UOMs, customer/supplier masters, batch, and serial rules are loaded.
- Tenant admins have ERP configuration permissions.
- Warehouse operators have only operational permissions required for their scope.

## Onboarding Steps

1. Enable the ERP feature flag for the tenant.
2. Configure the ERP adapter and connection.
3. Configure warehouse, product, UOM, customer, and supplier mappings.
4. Configure sync settings and overlap windows per object type.
5. Seed initial checkpoints from the agreed cutover timestamp.
6. Run test connection.
7. Run manual PO and DO pulls.
8. Run reconciliation and conflict detection.
9. Resolve all blocking mismatches.
10. Enable scheduler and retry worker processing.

## Acceptance Criteria

- Cross-tenant access is denied.
- A tenant admin cannot configure another tenant.
- Warehouse-scoped users see only authorized warehouse documents.
- Initial reconciliation is `MATCHED` or explicitly accepted by business sign-off.

