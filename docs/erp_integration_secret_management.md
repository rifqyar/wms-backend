# ERP Integration Secret Management Guide

Last reviewed: 2026-07-15

## Rules

- Store ERP credentials encrypted at rest.
- Never return `password_secret` in API responses.
- Mask secrets in payload logs, error logs, structured logs, and exported evidence.
- Rotate ERP credentials before production cutover and after any suspected exposure.
- Restrict payload viewing with `integration.erp.payload.view`.

## Rotation Procedure

1. Create the new ERP credential in the enterprise secret store.
2. Update the tenant ERP connection using the configuration API.
3. Run `POST /api/v1/integration/erp/test-connection`.
4. Run a no-op or low-risk pull against Mock/staging first, then production during the approved window.
5. Confirm no auth failures in `/api/v1/integration/erp/errors`.
6. Revoke the old ERP credential after successful validation.

## Incident Procedure

1. Disable scheduler and retry workers for the affected tenant.
2. Rotate the ERP credential.
3. Review payload-log access audit records.
4. Review exported Insomnia collections and support bundles.
5. Re-enable integration only after tenant admin and platform security sign-off.

