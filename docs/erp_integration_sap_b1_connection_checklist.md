# SAP Business One Connection Checklist

Last reviewed: 2026-07-15

## Network

- SAP B1 Service Layer URL is reachable from the backend runtime.
- DNS resolution is stable.
- TLS certificate chain is valid.
- Firewall allows outbound backend traffic to SAP B1.
- SAP B1 allows requests from backend source IPs.

## Authentication

- Company database is correct.
- Integration user is active.
- Password or token is stored through the approved secret path.
- Integration user has access only to required PO, GR, DO, and POD operations.

## Functional Validation

- Test connection succeeds.
- Pull purchase orders.
- Pull delivery orders.
- Push a test GR in staging.
- Push a test POD in staging.
- Confirm SAP B1 document numbers are captured as external document references.

## Failure Validation

- Invalid credentials produce `ERP_AUTH_FAILED`.
- Timeout produces retryable failure or `UNKNOWN_RESULT` for uncertain posting outcomes.
- Duplicate posting attempt does not create duplicate ERP documents.

