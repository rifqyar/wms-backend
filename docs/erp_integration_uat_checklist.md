# ERP Integration UAT Checklist

Last reviewed: 2026-07-15

## Data Sources

- Mock ERP fixture: `internal/erp/adapter/mock.go`
- UAT scenario pack: `internal/erp/testdata/uat_scenarios.json`
- Insomnia collection: `insomnia_erp_uat_collection.json`
- Seeder: `cmd/seeder/erp_uat.go`

## P2P Scenarios

- Full PO receipt.
- Partial receipt.
- Multiple GR against one PO.
- Batch-controlled item.
- Serial-controlled item.
- PO changed before receiving.
- PO cancelled before receiving.
- Mapping failure and retry.
- Duplicate PO pull.
- ERP timeout during GR push.

## O2C Scenarios

- Full delivery.
- Partial delivery.
- Multiple shipments against one DO.
- Failed delivery.
- POD with attachment.
- DO changed before allocation.
- DO cancelled before picking.
- Duplicate DO pull.
- Duplicate POD event.
- ERP timeout during POD push.

## Security Scenarios

- Cross-tenant access denied.
- cross-tenant API access denied in automated evidence.
- Unauthorized retry denied.
- Unauthorized payload access denied.
- Secrets never exposed.

## Required Evidence

- API response body or screenshot.
- Sync log ID and human document number.
- Reconciliation run ID and status.
- Conflict ID and resolution audit when applicable.
- Retry/replay audit when applicable.
- Business signer and timestamp.
