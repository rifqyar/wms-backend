# ERP Integration Environment Variables

Last reviewed: 2026-07-15

## Required Runtime Settings

The ERP module shares the backend runtime configuration in `configs/config.yaml` and environment overrides described in `README.md`.

Required production controls:

- Database credentials for core, IAM, platform, and audit databases.
- JWT and CSRF secrets rotated from defaults.
- Redis configured for rate limiting, session/cache use, and worker coordination where enabled.
- JSON logging enabled for centralized log indexing.
- OpenTelemetry exporter configured when production tracing is required.

## ERP Connection Values

ERP connection values are stored per tenant through ERP connection APIs and migrations, not as global application environment variables. Production values include:

- ERP base URL.
- Company database or company code.
- Username or client ID.
- Encrypted password/API secret reference.
- Authentication mode.
- TLS requirement.
- Timeout seconds.
- Retry policy.

## Production Guardrails

- Production must reject insecure ERP connection configuration unless the adapter explicitly supports a secure custom CA path.
- Do not place ERP plaintext credentials in `.env`, migration files, seeders, logs, Insomnia exports, or docs.
- Use environment-specific secret stores for container and database credentials.

