# ADR-0001: Monorepo and service split

- Status: Accepted
- Date: 2026-12-07

## Context

The platform is a custodial ledger of digital-asset wallets and transfers. It needs a transfer status lifecycle, access policies, and an audit trail. Those concerns do not belong in one database or one process:

- Wallet balances and transfers are the system of record. A transfer and the event that announces it have to commit together, which means a relational database and a transactional outbox.
- The audit trail is an append-only history of heterogeneous events, plus reports over that history. That read model should not sit on the ledger transaction path.
- Operators need a UI. The UI is not an authority for balances or policy.

The repository is a portfolio project with one owner. It will grow in stages, and each stage has to stay runnable.

## Decision

Keep one repository with three independently buildable parts and a root Compose file.

```
services/custody/   Go HTTP API. System of record. PostgreSQL.
services/audit/     Node.js, Express, TypeScript. Audit log and reports. MongoDB.
web/admin/          React, TypeScript, Vite. Operator UI. No domain authority.
docs/adr/           Architecture decisions.
docker-compose.yml  Local stack: both databases, both APIs, and the admin UI.
```

`services/custody` is laid out for domain-driven design without implementing the domain yet:

- `cmd/custody` is the composition root. It loads config, opens infrastructure, and starts the process.
- `internal/ledger` is reserved for the ledger bounded context (wallets, balances, transfer lifecycle). It must not import `internal/platform`.
- `internal/platform` holds adapters: configuration, logging, HTTP, and PostgreSQL.

Later bounded contexts get their own package under `internal/`. Access policy is one candidate. It is not created until there is code for it.

The audit service and the admin app are separate toolchains (`package.json`, Dockerfile, CI job). There is no shared library. A shared contract can wait until an event or HTTP payload actually exists in two places.

Compose lives at the repository root because `docker compose up` is the local entrypoint. A `deploy/` tree is the right place for environment-specific manifests once those exist. An empty directory would not help stage 1.

Stage 1 only proves the skeleton. Each API exposes `GET /healthz` (process is up) and `GET /readyz` (its database accepts a connection). The admin app renders a placeholder page and does not call the APIs. Compose still starts the admin container after both APIs are healthy, so one `up` means the whole local stack is ready.

## Consequences

- CI can test and build each part on its own. A Go change does not install Node dependencies, and the reverse.
- Local development is one command, with named volumes and health checks for Postgres and MongoDB.
- The ledger can later commit state and outbox rows in one PostgreSQL transaction. A separate process can relay those events to the audit service. The audit service can store them as documents without sharing the ledger schema.
- The admin UI can gain wallet, transfer, and audit screens without becoming a backend.
- Splitting early costs three Dockerfiles and three CI jobs. That cost is smaller than untangling a single process once the outbox, the audit store, and the UI exist.
- Nothing in stage 1 implements transfers, the outbox, RBAC, metrics, or tracing. Those stay on the roadmap until a later stage adds them for real.

## Stage 1 notes

These are implementation choices for the skeleton, not extra product scope.

- The custody HTTP router is the standard library `net/http` ServeMux. Two routes do not need another router. Middleware can wrap the handler when request identity or tracing arrives.
- Configuration is environment variables read in one place, with defaults only for values that are safe locally (`HTTP_ADDR`, log level, shutdown timeout). Database URLs are required and are not logged.
- Readiness checks use a two-second timeout. Failures are logged and the response body stays `{"status":"not_ready"}`.
- Service images are multi-stage. The Go binary is static and runs as uid 65532 on Alpine, which is there so the Compose health check can run `wget`. The audit image runs as the `node` user. The admin image is nginx unprivileged (uid 101).
- CI runs formatting, `go vet`, golangci-lint, and `go test -race` for custody; lint, typecheck, and Vitest for the audit service; lint, typecheck, Vitest, and a production build for the admin app; and a separate job that builds the three images with GitHub Actions layer cache. Image builds do not push.
