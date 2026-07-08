# WMS Backend

> **Enterprise-Grade SaaS Warehouse & Order Management System**  
> Built with Go · PostgreSQL · Redis · Clean Architecture · DDD · CQRS

[![Go Version](https://img.shields.io/badge/Go-1.22-blue)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Architecture](https://img.shields.io/badge/Architecture-Modular%20Monolith-orange)](docs/)
[![Swagger](https://img.shields.io/badge/Swagger-OpenAPI%202.0-brightgreen)](http://localhost:8080/swagger/index.html)

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Quick Start](#quick-start)
- [API Reference](#api-reference)
- [Configuration](#configuration)
- [Database Strategy](#database-strategy)
- [Inventory Engine](#inventory-engine)
- [Security](#security)
- [Observability](#observability)
- [Deployment](#deployment)
- [Development Guide](#development-guide)

---

## Overview

A production-ready, multi-tenant SaaS **Warehouse Management System (WMS)** and **Order Management System (OMS)** backend platform designed for:

- **Frozen food**, **steel**, **manufacturing**, and configurable industry verticals
- **Enterprise-scale** inventory consistency with sub-second allocation
- **Multi-tenant SaaS** with strict tenant isolation at every layer
- **Future microservice decomposition** from a modular monolith foundation

### Key Capabilities

| Capability | Implementation |
|---|---|
| **Inventory Consistency** | Pessimistic locking (SELECT FOR UPDATE), optimistic versioning |
| **Allocation Strategy** | FEFO / FIFO / LIFO configurable per SKU |
| **Multi-tenancy** | Tenant-scoped repositories, JWT claims, context propagation |
| **Strict Identity** | Strict `uuid.UUID` identities replacing generic strings globally |
| **Event-Driven** | In-process event bus + transactional outbox pattern |
| **CQRS Analytics** | High-performance dashboard projections powered by background cron jobs |
| **Schema-Driven Forms** | JSONB form engine — no hardcoded business forms |
| **Dynamic Rules** | Configurable allocation, routing, and validation rules |
| **Workflow Engine** | Data-driven state machine with approval flows |
| **Task Orchestration** | SAP EWM-class queue-based routing, interleaving, and congestion avoidance |
| **Resilience & DLQ** | Automatic error retries, dead-letter queues, and Saga compensation |

---

## Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                    Gin HTTP Server                           │
│   Security Middleware Stack (JWT · RBAC · CSRF · Rate Limit) │
├────────┬────────────┬────────┬─────────┬───────┬────────────┤
│  IAM   │ Inventory  │  OMS   │   WMS   │ Forms │  Workflow  │
│        │  Engine    │        │         │       │   + Rules  │
│        │  (FEFO/    │        │         │       │   + Tasks  │
│        │   FIFO)    │        │         │       │            │
├────────┴────────────┴────────┴─────────┴───────┴────────────┤
│              Shared Platform Services                        │
│   RBAC Engine │ Tenant Context │ Event Bus │ Outbox Pattern  │
├─────────────────────────────────────────────────────────────┤
│                  Infrastructure Layer                        │
│  PostgreSQL ×4 │ Redis │ OpenTelemetry │ Prometheus          │
└─────────────────────────────────────────────────────────────┘
```

### Clean Architecture Dependency Flow

```
delivery (HTTP) → usecase → service → repository → infrastructure
                    ↓
                  domain (framework-free)
```

**Rules:**
- Business logic lives **only** in `usecase/` and `service/` layers
- `domain/` has **zero** framework dependencies
- `delivery/` (handlers) handles **only** HTTP concerns
- Repositories are **always** accessed via interfaces

### Schema-Isolated Database Strategy

| Database Schema | Purpose | Tables |
|---|---|---|
| `wms_core.inventory` | Inventory, stock balance, reservations | `inv_*` |
| `wms_core.oms` | Order management | `oms_*` |
| `wms_core.wms` | Warehouse management | `wms_*` |
| `wms_core.integration` | Outbox and messaging | `outbox_*` |
| `wms_iam.identity` | Core User identities | `users`, `user_profiles` |
| `wms_iam.authentication` | Credentials and secure hashes | `credentials` |
| `wms_iam.session` | Active tokens and sessions | `user_sessions` |

---

## Project Structure

```
wms-backend/
├── cmd/api/main.go                    # Entry point
├── configs/                           # Viper config (YAML + env)
├── internal/
│   ├── bootstrap/app.go               # Dependency injection / composition root
│   ├── shared/                        # Cross-cutting types & context
│   │   ├── types.go                   # TenantID, WarehouseID, BaseAggregate
│   │   ├── context.go                 # Context propagation helpers
│   │   ├── base_repository.go         # Tenant-scoped GORM base
│   │   └── event/                     # Domain event abstractions
│   ├── infrastructure/
│   │   ├── database/manager.go        # Multi-DB connection manager
│   │   ├── transaction/manager.go     # Unit of Work + row locking
│   │   ├── cache/redis.go             # Redis cache abstraction
│   │   ├── messaging/outbox/          # Transactional outbox pattern
│   │   ├── tracing/otel.go            # OpenTelemetry setup
│   │   └── security/hash.go           # Bcrypt + secure compare
│   ├── iam/                           # Identity & Access Management
│   │   ├── domain/user.go             # User aggregate (brute-force lockout)
│   │   ├── repository/                # User, Session repositories
│   │   ├── usecase/                   # Login, Refresh, Logout
│   │   └── delivery/http/handler.go   # IAM HTTP handlers
│   ├── inventory/                     # Core Inventory Engine
│   │   ├── domain/stock.go            # Stock aggregate (FEFO/FIFO/lot/serial)
│   │   ├── domain/movement.go         # Append-only movement ledger
│   │   ├── domain/reservation.go      # Reservation + Balance projection
│   │   ├── repository/                # Stock, Movement, Reservation repos
│   │   ├── service/allocation_service.go  # SELECT FOR UPDATE allocation engine
│   │   ├── service/validation_service.go  # Pre-mutation consistency checks
│   │   ├── usecase/                   # GetBalance, ReserveStock
│   │   ├── delivery/http/handler.go   # Inventory HTTP handlers
│   │   ├── event/stock_events.go      # StockReserved, StockMoved events
│   │   ├── projection/                # CQRS balance projection updater
│   │   └── worker/projection_worker.go # Background projection + expiry workers
│   ├── oms/                           # Order Management System
│   ├── wms/                           # Warehouse Management System
│   ├── workflow/                      # Configurable workflow engine
│   ├── rules/                         # Dynamic business rule engine
│   ├── forms/                         # Schema-driven dynamic form engine
│   ├── task/                          # Warehouse task orchestration
│   └── observability/health.go        # Prometheus metrics + health checks
├── docs/                              # Auto-generated Swagger OpenAPI specifications
├── pkg/
│   ├── errors/errors.go               # Centralized domain errors + HTTP mapping
│   ├── response/response.go           # Standard JSON response envelope
│   ├── logger/logger.go               # Zap structured logger + context
│   ├── jwtutil/jwt.go                 # JWT manager (access + refresh + rotation)
│   ├── csrf/csrf.go                   # Double-Submit Cookie CSRF
│   ├── rbac/rbac.go                   # RBAC engine (wildcards, warehouse scope)
│   ├── validator/validator.go         # go-playground/validator + custom rules
│   ├── pagination/pagination.go       # Offset + cursor pagination
│   ├── concurrency/worker_pool.go     # Worker pool + semaphore + retry
│   ├── utils/utils.go                 # UUID, time, pointer, token helpers
│   └── middleware/                    # Full security middleware stack
│       ├── auth.go                    # JWT Bearer authentication
│       ├── rbac.go                    # Permission + role enforcement
│       ├── tenant.go                  # Tenant + warehouse context injection
│       ├── csrf.go                    # CSRF Double-Submit validation
│       ├── security.go                # Headers, CORS, rate limiter, IP whitelist
│       ├── request_id.go              # Correlation ID injection
│       ├── recovery.go                # Panic recovery with stack trace logging
│       ├── audit.go                   # Request + audit logging
│       └── timeout.go                 # Request timeout enforcement
├── migrations/                        # SQL migration files (golang-migrate format)
├── deployments/
│   └── kubernetes/                    # K8s manifests (Deployment, Service, HPA, PDB)
├── Dockerfile                         # Multi-stage distroless production image
├── docker-compose.yml                 # Full local stack (4 PG + Redis + App)
├── Makefile                           # Build, test, migrate, docker targets
└── .env                               # Example environment configuration
```

---

## Quick Start

### Prerequisites

- Go 1.22+
- Docker + Docker Compose
- Make

### 1. Clone & Configure

```bash
git clone https://github.com/rifqyar/wms-backend.git
cd wms-backend
cp .env .env.local   # Edit secrets as needed
```

### 2. Start Full Stack

```bash
make docker-up
```

This starts:
- **4 PostgreSQL** instances (core, iam, platform, auditlog)
- **Redis** for caching and sessions
- **WMS Backend** API on `http://localhost:8080`

### 3. Run Migrations And Base Seed

```bash
make seed-base
```

`seed-base` applies all pending SQL migrations and then upserts production-safe base data: reference tables, demo tenants, warehouses, roles, permissions, forms, and workflow data. It does not create users.

Seed login users only when you intentionally need demo accounts:

```bash
make seed-users
```

Seed transactional demo data only when needed:

```bash
make seed-demo
```

### 4. Verify Health

```bash
curl http://localhost:8080/health/ready
# {"status":"ok","checks":{"db_core":"ok","db_iam":"ok",...}}

curl http://localhost:8080/metrics
# Prometheus metrics output
```

### 5. Development (with hot reload)

```bash
make install-tools
make run-air
```

---

## API Reference

### Base URL: `http://localhost:8080/api/v1`

> **Interactive API Docs:** Navigate to `http://localhost:8080/swagger/index.html` after starting the server to explore and test the endpoints via Swagger UI.

### Authentication (IAM)

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/iam/login` | Authenticate and receive JWT token pair |
| `POST` | `/iam/refresh` | Rotate refresh token |
| `POST` | `/iam/logout` | Revoke session |

**Login Request:**
```json
POST /api/v1/iam/login
{
  "email": "superadmin@wms.rekayasadigital.com",
  "password": "securepassword",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response:**
```json
{
  "success": true,
  "message": "login successful",
  "data": {
    "access_token": "eyJhbGci...",
    "refresh_token": "a3f8b2c1...",
    "expires_at": "2026-05-08T16:15:00Z",
    "user": { "id": "...", "email": "superadmin@wms.rekayasadigital.com" }
  },
  "trace_id": "req-uuid-here"
}
```

### Inventory

| Method | Endpoint | Permission | Description |
|---|---|---|---|
| `GET` | `/inventory/balance` | `inventory:read` | Get stock balance for SKU |
| `POST` | `/inventory/reserve` | `inventory:create` | Reserve stock (FEFO/FIFO) |

**Reserve Stock (FEFO):**
```json
POST /api/v1/inventory/reserve
Authorization: Bearer <access_token>

{
  "warehouse_id": "...",
  "sku": "COLD-BEEF-001",
  "quantity": 50.0,
  "strategy": "FEFO",
  "reference_type": "order",
  "reference_id": "..."
}
```

### Orders (OMS)

| Method | Endpoint | Permission | Description |
|---|---|---|---|
| `GET` | `/oms/orders` | `oms:read` | List orders (paginated) |
| `POST` | `/oms/orders` | `oms:create` | Create sales/purchase order |

### Warehouse (WMS)

| Method | Endpoint | Permission | Description |
|---|---|---|---|
| `GET` | `/wms/inbound` | `wms:read` | List inbound shipments |
| `POST` | `/wms/inbound` | `wms:create` | Create ASN (inbound) |

### Analytics & Reporting (CQRS Projections)

| Method | Endpoint | Permission | Description |
|---|---|---|---|
| `GET` | `/analytics/worker-productivity` | `reports:read` | Real-time worker performance metrics |
| `GET` | `/analytics/bin-heatmap` | `reports:read` | Warehouse traffic / heat scoring |
| `GET` | `/analytics/abc-analysis` | `reports:read` | Product movement turnover categorization |

### Tasks & Orchestration

| Method | Endpoint | Permission | Description |
|---|---|---|---|
| `GET` | `/tasks/queue` | `task:read` | List tasks by dynamic priority |
| `POST` | `/tasks/{id}/start` | `task:execute` | Claim and start a task |
| `POST` | `/tasks/{id}/complete` | `task:execute` | Finish a task, immediately triggering AI reprioritization hook |

### Standard Response Envelope

```json
{
  "success": true | false,
  "message": "human-readable message",
  "data": { ... },
  "errors": { "field": "error message" },
  "meta": { "page": 1, "limit": 20, "total": 150 },
  "trace_id": "request-correlation-id"
}
```

---

## Configuration

Configuration is loaded from `configs/config.yaml` with environment variable override.

**Override format:** `DB_CORE_HOST` → `databases.core.host`

See [`.env`](.env) for the full list of supported environment variables.

### Critical Secrets (must be changed in production)

```bash
JWT_ACCESS_SECRET=<256-bit random string>
JWT_REFRESH_SECRET=<256-bit random string>
CSRF_SECRET=<256-bit random string>
DB_CORE_PASSWORD=<strong password>
```

Generate secure secrets:
```bash
openssl rand -hex 32
```

---

## Database Strategy

### Transaction Manager

All domain writes use the `transaction.Manager` interface:

```go
err := txManager.WithTransaction(ctx, func(txCtx context.Context) error {
    // All repository calls use txCtx — automatically participate in the transaction.
    stock, _ := stockRepo.FindForUpdateByID(txCtx, stockID)
    stock.Reserve(qty)
    stockRepo.Update(txCtx, stock)
    movementRepo.Append(txCtx, movement)
    outboxRepo.Save(txCtx, outboxRecord)
    return nil
})
```

### Row Locking

```go
// Pessimistic lock — blocks concurrent reads:
stock, _ := stockRepo.FindForUpdateByID(ctx, id)  // SELECT FOR UPDATE

// Skip-locked batch processing (outbox, expiry workers):
records, _ := outboxRepo.FetchPending(ctx, 50)     // FOR UPDATE SKIP LOCKED
```

---

## Inventory Engine

The inventory consistency engine is the most critical component.

### Reservation-First Allocation Flow

```
1. Pre-check availability (non-locking read — fast fail)
2. BEGIN TRANSACTION
3. SELECT available stocks ORDER BY expiry_date ASC (FEFO)
4. FOR each stock record:
   a. SELECT FOR UPDATE (exclusive row lock)
   b. stock.Reserve(qty) → moves available → reserved
   c. Append movement ledger entry (immutable)
   d. Create reservation record
5. Validate full quantity fulfilled
6. COMMIT
7. Emit StockReserved domain event
```

### Concurrency Safety

- **Pessimistic locking:** `SELECT FOR UPDATE` on every stock mutation
- **Optimistic versioning:** Version column incremented on every update
- **SKIP LOCKED:** Worker queues never fight over the same records
- **Deadlock prevention:** Always lock in consistent order (by ID ASC)
- **Retry strategy:** Exponential backoff on serialization failures

---

## Security

### Middleware Stack (applied globally)

```
RequestID → Recovery → RequestLogger → SecurityHeaders → CORS
→ BodySizeLimiter → RateLimiter → [Route Handlers]
```

### Per-Route Security

```
Auth (JWT) → TenantScope → RequirePermission → [Handler]
```

### CSRF Protection

Double-Submit Cookie pattern:
1. Server sets `csrf_token` cookie (HMAC-signed, readable by JS)
2. JS reads cookie and sends in `X-CSRF-Token` header
3. Server validates: cookie == header && HMAC signature valid
4. Safe methods (GET, HEAD, OPTIONS) are exempt

### JWT Claims

```json
{
  "user_id": "uuid",
  "tenant_id": "uuid",
  "warehouse_ids": ["uuid1", "uuid2"],
  "roles": ["warehouse_manager"],
  "permissions": ["inventory:read", "inventory:create", "wms:*"],
  "session_id": "uuid",
  "exp": 1234567890
}
```

---

## Observability

### Prometheus Metrics

| Metric | Type | Labels |
|---|---|---|
| `wms_http_requests_total` | Counter | method, path, status |
| `wms_http_request_duration_seconds` | Histogram | method, path |
| `wms_inventory_reservations_total` | Counter | status, sku |
| `wms_outbox_pending_records` | Gauge | — |
| `wms_active_sessions_total` | Gauge | — |

### Health Endpoints

```
GET /health/live   → Kubernetes liveness probe  (always 200 if running)
GET /health/ready  → Kubernetes readiness probe (checks all DB connections)
GET /metrics       → Prometheus metrics scrape endpoint
```

### Structured Logging

All logs include:
- `request_id` — HTTP correlation ID
- `tenant_id` — Multi-tenant context
- `trace_id` — OpenTelemetry trace
- `user_id` — Authenticated user
- `latency` — Request duration

---

## Deployment

### Docker Compose (Local / Staging)

```bash
make docker-up      # Start full stack
make docker-logs    # Follow app logs
make docker-down    # Stop stack
make docker-clean   # Remove volumes (DESTRUCTIVE)
```

### Migrations And Seeders

The API runs all pending migrations automatically during startup. The production GitHub Action also runs `/wms-seeder` with `SEED_MODE=base` before restarting the API, so new migration files and new role/permission seed data are applied on every deployment.

Seeder modes:

| Mode | Command | Includes Users | Includes Transactional Demo Data |
|---|---|---:|---:|
| `base` | `make seed-base` | No | No |
| `users` | `make seed-users` | Yes | No |
| `demo` | `make seed-demo` | No | Yes |
| `all` | `make seed-master` | Yes | Yes |

Production base seed keeps only these demo tenants:

| Tenant | Purpose |
|---|---|
| `PLATFORM` | Platform administration tenant |
| `FROZEN` | Cold-chain / frozen goods demo tenant |
| `STEEL` | Manufacturing / steel demo tenant |

All seeders are idempotent. Permissions, roles, tenants, warehouses, products, forms, and workflow rows use natural keys plus upserts, so rerunning the same seed does not duplicate existing data.

For a one-time cleanup of a database that still contains development rows, run this manually before production cutover:

```bash
SEED_RESET=true SEED_MODE=base go run ./cmd/seeder/
```

Then create only the demo login accounts you want:

```bash
SEED_MODE=users go run ./cmd/seeder/
```

### Kubernetes (Production)

```bash
# Create namespace and apply manifests
kubectl apply -f deployments/kubernetes/configmap.yaml
kubectl apply -f deployments/kubernetes/deployment.yaml
kubectl apply -f deployments/kubernetes/service.yaml

# Create secrets (use external secret manager in production)
kubectl create secret generic wms-db-secrets \
  --from-literal=core-password=<password> \
  --from-literal=iam-password=<password> \
  -n wms

kubectl create secret generic wms-jwt-secrets \
  --from-literal=access-secret=$(openssl rand -hex 32) \
  --from-literal=refresh-secret=$(openssl rand -hex 32) \
  -n wms
```

### Production Checklist

- [ ] All JWT/CSRF secrets rotated from defaults
- [ ] PostgreSQL SSL mode set to `require`
- [ ] Redis password set
- [ ] Rate limiter backed by Redis (not in-memory)
- [ ] CORS origins restricted to production frontend domain
- [ ] OpenTelemetry exporter pointed to production collector
- [ ] `LOG_FORMAT=json` for log aggregation
- [ ] Database connection pool tuned for load
- [ ] HPA min/max replicas reviewed

---

## Development Guide

```bash
make help           # Show all available targets
make build          # Compile binary
make test           # Run tests with race detector
make test-cover     # Tests + HTML coverage report
make lint           # golangci-lint
make fmt            # gofmt + goimports
make tidy           # go mod tidy + verify
make mock           # Generate mocks with mockery
make swagger        # Generate swagger docs (swag init -g cmd/api/main.go -d .)
```

### Adding a New Domain Module

1. Create `internal/<module>/domain/` — pure Go, no frameworks
2. Create `internal/<module>/repository/interfaces.go` — define the contract
3. Create `internal/<module>/repository/<module>_repository.go` — GORM impl
4. Create `internal/<module>/usecase/` — business logic
5. Create `internal/<module>/delivery/http/handler.go` — HTTP only
6. Wire it up in `internal/bootstrap/app.go`
7. Add SQL migration in `migrations/`

### Contribution Guidelines

- All usecase methods must receive `context.Context` as first argument
- All repository methods must use `shared.BaseRepository.DB(ctx)` for tenant scoping
- Domain events must embed `event.BaseEvent`
- No business logic in HTTP handlers
- All public functions and types must have GoDoc comments

---

## License

MIT License — Copyright (c) 2026 rifqyar

---

*Built with ❤️ using Go, PostgreSQL, and Clean Architecture principles.*
