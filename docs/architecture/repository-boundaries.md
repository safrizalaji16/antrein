# Repository Boundaries

This document turns DESIGN §5–§6 and AGENTS §8 into enforceable ownership and dependency rules. `scripts/validate-repository-boundaries.py` checks them against the code.

## Physical repository boundaries

The repository has these durable roots:

```text
.
├── backend/                 # Go modular monolith: API, worker, operator command
├── frontend/                # Next.js App Router/Tailwind application
├── api/                     # OpenAPI contract
├── tests/e2e/               # Cross-process browser journeys
├── deploy/                  # Local infrastructure definitions
├── docs/architecture/       # Cross-cutting architecture guidance
├── docs/adr/                # Immutable architecture decisions
├── docs/policies/           # Approved organizational policies
├── docs/product-decisions/  # Approved product/operations decisions
├── docs/runbooks/           # Operator procedures
├── docs/guides/             # Indonesian user guides
├── docs/security/           # Threat model and data inventory
└── scripts/                 # Repository validation tools
```

The implemented shape is:

- `backend/cmd/api`, `backend/cmd/worker` and `backend/cmd/antreinctl`: thin entry points.
- `backend/internal/<module>/<layer>`: the modules below. `backend/internal/platform/bootstrap` is the only composition root.
- `backend/migrations`: embedded SQL migrations.
- `backend/test/harness`, `backend/test/integration`, `backend/test/concurrency` and `backend/test/load`: tests over HTTP against real PostgreSQL.
- `frontend/app`, `frontend/src/features`, `frontend/src/components`, `frontend/src/lib/api`, `frontend/src/lib/auth`, `frontend/src/styles` and `frontend/public`. Unit tests sit next to the code they test, so `frontend/tests` is not used; browser journeys live in `tests/e2e`.
- `api/openapi.yaml`: the HTTP contract.

Top-level boundaries must be real directories, not symlinks escaping the repository. Runtime dependencies may not reach across these roots by relative filesystem tricks.

## Backend modules and layer ownership

| Module | Owns | Layers |
|---|---|---|
| `auth` | Internal sessions, credentials, CSRF/session policy integration | domain, app, repository, transport |
| `users` | Users, roles/RBAC assignments and scope | domain, app, repository, transport |
| `locations` | Organization/location configuration and timezone identity | domain, app, repository, transport |
| `services` | Queueable service definitions and capacity inputs | domain, app, repository, transport |
| `schedules` | Weekly hours, exceptions, closures and service dates | domain, app, repository, transport |
| `counters` | Counters and exclusive counter sessions | domain, app, repository, transport |
| `queues` | Tickets, capacity, numbering, eligibility and transitions | domain, app, repository, transport |
| `notifications` | Durable near-turn and called alerts, preferences and acknowledgement | domain, app, repository, transport |
| `reports` | Authorized read/report use cases, queries and CSV | domain, app, repository, transport |
| `audit` | Immutable audit intent, persistence and authorized reads | domain, app, repository, transport |
| `realtime` | SSE hints, replay and reconciliation | domain, app, repository, transport |
| `retention` | Deletion, anonymization, legal holds and daily aggregates under `PRIVACY_POLICY_V1` | domain, app, repository |
| `platform` | Narrow technical adapters | bootstrap, clock, config, db, fault, httpserver, idempotency, ids, logging, metrics, outbox, process, ratelimit, reqctx, secure |

The folder name `app` means the application/service layer from AGENTS §8; in the ownership vocabulary below this is **application (`app`)**. It is not a frontend or generic utility folder. `platform/fault` is a shared kernel: it holds only typed errors with a stable code, imports only the standard library, and may therefore be used by every layer including `domain`.

## Backend dependency direction

The governing direction is:

```text
HTTP/SSE transport -> application service -> domain
                                   |          ^
                                   v          |
                         repository interfaces
                                   ^
                                   |
                      PostgreSQL/provider adapters
```

**Dependencies point inward** toward business policy:

| Layer | Owns | May depend on | Must not depend on |
|---|---|---|---|
| `domain` | Entities, value objects, policies, transitions, repository interfaces and domain events | Go standard library and same-module pure domain types | app, repository implementations, transport, worker, SQL/pgx, Redis, HTTP or provider SDKs |
| `app` | Use cases, authorization-independent orchestration and transaction boundaries | same-module domain and narrow platform interfaces | HTTP DTOs, concrete PostgreSQL repositories, delivery SDKs or worker scheduling |
| `repository` | PostgreSQL implementations, mappings and SQL | inward-owned domain interfaces/types plus narrow DB platform adapter | transport DTOs, UI models, worker scheduling or cross-module table mutation |
| `transport` | HTTP/SSE handlers, request/response DTOs, auth context, middleware and OpenAPI mapping | app use cases and safe domain value types | SQL/pgx, concrete repositories, worker/provider implementations or business decisions |
| `worker` | Background trigger/consumer and delivery-provider adapter entry points | app use cases, durable event contracts and narrow provider interfaces | HTTP transport, direct queue-table business decisions or bypassing app/domain policy |
| `frontend feature` | Route-specific UI state, validation presentation and API use | typed API/auth clients and presentation components | backend/internal, PostgreSQL, server repository models or another feature's private state |

Repository/provider adapters satisfy interfaces owned inward. Constructors at process composition roots wire implementations; domain packages never import adapters. Business rules remain in `domain`/`app`, never controllers, serializers, SQL mapping, worker loops, SSE code, or React components.

## Cross-module communication

Modules communicate through **explicit application interfaces** and **durable domain events**, with clear ownership of transaction boundaries. They use no direct table mutation of another module, no import of another module's repository implementation, and no shared mutable global state.

A cross-module use case either:

1. invokes an explicitly exported application interface while one application service owns orchestration/transaction semantics; or
2. commits authoritative state plus an outbox event and lets another module consume it idempotently.

Realtime and notifications only present/deliver committed state. Failure of those adapters cannot erase or redefine queue truth. Shared platform packages remain narrow technical mechanisms and cannot become a dumping ground for business rules.

## Frontend ownership and dependency direction

- `frontend/app` owns App Router route composition, layouts and route-level loading/error boundaries.
- `frontend/src/features/<feature>` owns customer, staff, admin or display behavior and feature-local state.
- `frontend/src/components` owns reusable presentation-only UI. Shared UI remains presentation-only and contains no ticket transition, authorization or API-fetch policy.
- `frontend/src/lib/api` owns typed transport, envelope/error mapping, request IDs and reconciliation helpers.
- `frontend/src/lib/auth` owns browser session/auth presentation integration, not authorization truth.
- `frontend/src/styles` owns Tailwind/global styling boundaries.
- Feature code may use public `lib/api`, `lib/auth` and components. It must not deep-import another feature's internals, backend source, persistence models or server-only secrets.
- Backend authorization and domain validation remain mandatory regardless of UI guards.

## API, end-to-end, deployment, and documentation ownership

- `api/openapi.yaml` is the versioned external HTTP contract. `api` does not own handler implementation or database models.
- `tests/e2e` owns journeys against a deployed API, frontend and PostgreSQL test instance; backend integration/concurrency tests remain under `backend/test`.
- `deploy` owns Compose/cloud/deployment definitions and environment wiring, never application business policy or secret values.
- `docs/architecture` owns cross-cutting boundary guidance; accepted decisions remain immutable ADRs, organizational rules remain policies, and product choices remain product decisions.
- `scripts` owns executable repository quality gates. A validator may inspect code structure but cannot redefine architecture silently.

## Bootstrap deferrals

- `SETUP-009` created the Go processes and `SETUP-010` the frontend; the MVP modules now fill both.
- `SETUP-004` owns `api/openapi.yaml`. The integration tests check every exchange against it.
- `SETUP-005` owns the local stack in `deploy`. Redis is not part of it: ADR-0004 launches with one realtime replica.
- Staging and production infrastructure stay deferred while ARCH-005 is Blocked.

Directory READMEs are ownership markers, not proof that a staging environment or production deployment exists.

## Automated boundary check

Run:

```bash
python3 scripts/validate-repository-boundaries.py
```

This persistent check verifies the physical roots, ownership documentation and known Go inward-dependency violations. SETUP-001 additionally runs:

```bash
python3 scripts/validate-repository-boundaries.py --setup-only
```

The one-time flag rejects premature Go/TypeScript/JavaScript/SQL, manifests, OpenAPI, or Compose artifacts. Later bootstrap tasks run the normal command and extend it alongside real module/import tooling rather than deleting the ownership rules.
