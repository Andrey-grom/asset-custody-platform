# Asset Custody Platform

A custodial ledger for digital-asset wallets and transfers. The platform will record balances, move transfers through a status lifecycle, enforce access policies, and keep an audit trail.

This repository is a portfolio project and is under active development. Stage 1 is a runnable skeleton: two API services with health checks, a placeholder admin page, local databases, and CI. Domain behavior is not implemented yet.

## Architecture

| Part | Path | Role in this stage |
| --- | --- | --- |
| Custody API | `services/custody` | Go service. `GET /healthz` and `GET /readyz`. Readiness pings PostgreSQL. |
| Audit API | `services/audit` | Node.js, Express, and TypeScript. Same health endpoints. Readiness pings MongoDB. |
| Admin UI | `web/admin` | React, TypeScript, and Vite. Placeholder page. It does not call the APIs yet. |
| Decisions | `docs/adr` | Why the repo is split this way. |

The custody service is the future system of record (PostgreSQL, transactional outbox). The audit service is the future store for the audit log and reports (MongoDB). The admin UI is the future operator console. [ADR-0001](docs/adr/0001-monorepo-and-service-split.md) records that split.

```mermaid
flowchart LR
  admin["web/admin<br/>React, TypeScript, Vite"]
  custody["services/custody<br/>Go HTTP API"]
  audit["services/audit<br/>Node.js, Express, TypeScript"]
  postgres[("PostgreSQL")]
  mongo[("MongoDB")]

  admin -. planned HTTP .-> custody
  admin -. planned HTTP .-> audit
  custody -->|"readiness now, ledger later"| postgres
  audit -->|"readiness now, audit log later"| mongo
  custody -. planned domain events .-> audit
```

Inside `services/custody`, `cmd/custody` is the composition root, `internal/ledger` is reserved for the ledger bounded context, and `internal/platform` holds config, logging, HTTP, and PostgreSQL.

## Run locally

Install Docker with Compose v2. From the repository root:

```bash
make up
```

Compose uses the defaults in `.env.example` (local passwords only, not production secrets). Copy that file to `.env` to override them.

| URL | What it is |
| --- | --- |
| http://localhost:8080/healthz | Custody liveness |
| http://localhost:8080/readyz | Custody readiness (PostgreSQL) |
| http://localhost:8081/healthz | Audit liveness |
| http://localhost:8081/readyz | Audit readiness (MongoDB) |
| http://localhost:8082 | Admin placeholder |

```bash
make down
```

`make up` waits until every service health check passes.

## Tests and lint

The service unit tests do not need a running database. Readiness is tested with a stub checker.

Go 1.27 and Node.js 22 are the local toolchains. Install [golangci-lint](https://github.com/golangci/golangci-lint) v2.15.0 for the Go lint target. Then:

```bash
make install   # npm ci for the audit service and the admin app
make test
make lint
```

Run one part from its directory if you prefer: `go test -race ./...` in `services/custody`, or `npm test` in `services/audit` and `web/admin`.

To run an API on the host instead of in Compose, export `DATABASE_URL` for custody or `MONGODB_URI` for audit. Both variables are required. See `.env.example` for the other settings.

## Roadmap

- [x] Stage 1 — Monorepo skeleton, health checks, Docker Compose, CI
- [ ] Ledger domain model (DDD): wallets, balances, transfer status lifecycle
- [ ] PostgreSQL persistence and transactional outbox
- [ ] Event relay with retries, idempotency, and webhooks
- [ ] Audit service on MongoDB: audit log and reports
- [ ] RBAC and access policies
- [ ] Observability: Prometheus and OpenTelemetry
- [ ] Admin UI for wallets, transfers, and the audit trail

## License

[MIT](LICENSE)
