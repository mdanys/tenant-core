# TenantCore

[![CI](https://github.com/mdanys/tenant-core/actions/workflows/ci.yml/badge.svg)](https://github.com/mdanys/tenant-core/actions/workflows/ci.yml)
![Go Version](https://img.shields.io/badge/Go-1.24.2-00ADD8?logo=go)

TenantCore is a production-oriented B2B SaaS backend scaffold built with Go, Fiber, MySQL, and Redis/Valkey. It models a multi-tenant system with clean architecture, JWT auth, refresh tokens, RBAC, audit logs, per-tenant rate limiting, feature flags, subscription abstraction, invitations, and a background worker for email jobs.

## Architecture

The codebase follows a clean architecture flow:

- `handler`: Fiber HTTP delivery, request parsing, response serialization
- `service`: Business use cases, validation, transaction boundaries, audit behavior
- `repository`: MySQL and Redis persistence implementations behind interfaces
- `platform`: Cross-cutting infrastructure such as auth, billing, cache, jobs, logger, database
- `cmd`: Executable entrypoints for the API server and background worker

Tenant isolation is enforced by organization-scoped membership checks and tenant IDs embedded in access tokens. Every tenant-owned resource stores `organization_id`.

## Folder Structure

```text
.
├── cmd/
│   ├── api/
│   └── worker/
├── db/
│   ├── migrations/
│   └── queries/
├── docs/
├── internal/
│   ├── app/
│   ├── config/
│   ├── domain/
│   ├── handler/http/
│   ├── middleware/
│   ├── platform/
│   ├── repository/
│   ├── service/
│   ├── store/sqlc/
│   └── transport/http/
├── .github/workflows/
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── sqlc.yaml
```

## Core Capabilities

- Multi-tenant organization model with isolated tenant data
- JWT access tokens plus Redis-backed refresh token sessions
- RBAC roles: `ADMIN`, `STAFF`, `VIEWER`
- Tenant-aware rate limiting in Redis
- Invitation workflow with opaque email token and background email job
- Mock subscription/billing abstraction
- Audit logging for sensitive actions
- Per-tenant feature flags
- Webhook endpoint registration scaffold
- OpenAPI contract in [docs/openapi.yaml](/C:/Users/perin/Documents/SaaS/docs/openapi.yaml)

## Running Locally

1. Copy `.env.example` to `.env` and adjust secrets if needed.
2. Start infrastructure and app stack:

```bash
make docker-up
```

3. Run migrations:

```bash
make migrate-up
```

4. For local process-based development instead of Docker:

```bash
make run-api
make run-worker
```

## Example Endpoints

### Register a new tenant owner

`POST /api/v1/auth/register`

Request:

```json
{
  "organization_name": "Acme Inc",
  "organization_slug": "acme",
  "full_name": "Jane Founder",
  "email": "jane@acme.test",
  "password": "Str0ngPass!"
}
```

Response:

```json
{
  "data": {
    "user": {
      "id": "4d683d7d-7a0c-42bf-b0c4-dc03f68f1dd1",
      "email": "jane@acme.test",
      "full_name": "Jane Founder",
      "status": "active",
      "created_at": "2026-05-04T03:00:00Z",
      "updated_at": "2026-05-04T03:00:00Z"
    },
    "organization": {
      "id": "cba57fdb-20d9-47f1-8ce4-67b2f9d51828",
      "name": "Acme Inc",
      "slug": "acme",
      "status": "active",
      "created_at": "2026-05-04T03:00:00Z",
      "updated_at": "2026-05-04T03:00:00Z"
    },
    "role": "ADMIN",
    "permissions": [
      "audit_logs:read",
      "billing:read",
      "billing:write",
      "feature_flags:read",
      "feature_flags:write",
      "invitations:write",
      "organization:read",
      "organization:write",
      "users:read",
      "users:write",
      "webhooks:write"
    ],
    "tokens": {
      "access_token": "<jwt>",
      "refresh_token": "<jwt>",
      "access_token_expires_in": 900000000000,
      "refresh_token_expires_in": 2592000000000000
    }
  }
}
```

### Invite a user

`POST /api/v1/invitations`

```json
{
  "email": "ops@acme.test",
  "role": "STAFF"
}
```

### Update subscription

`PUT /api/v1/billing/subscription`

```json
{
  "plan": "growth",
  "seats": 25
}
```

## Middleware Included

- Request ID propagation
- Structured request logging with `log/slog`
- Panic recovery
- JWT authentication
- Permission-based RBAC authorization
- Redis-backed tenant rate limiting
- Centralized JSON error handling

## Testing

Service-layer unit tests live in `internal/service/*_test.go`.

```bash
make test
```

## SQLC

This repo includes `sqlc.yaml` and query files in `db/queries`. The repository layer is currently handwritten so the scaffold remains usable without code generation in constrained environments. In a normal development environment, run:

```bash
make sqlc
```

and migrate repository implementations to the generated package in `internal/store/sqlc`.

## CI/CD

A GitHub Actions pipeline is included at [.github/workflows/ci.yml](/C:/Users/perin/Documents/SaaS/.github/workflows/ci.yml). It runs formatting, `go vet`, and `go test`.
