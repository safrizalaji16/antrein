# Antrein Implementation Backlog

> This plan is executable one task at a time. `PRD.md` is authoritative for product behavior, `AGENTS.md` for engineering rules, and `DESIGN.md` for approved or explicitly labeled proposed technical design. An unchecked task is not evidence that implementation exists.

## 1. Repository Assessment

Updated on 2026-12-26 against the working tree.

| Area | Verified current state |
|---|---|
| Backend framework and version | Go 1.26.12 (ADR-0006), standard library HTTP server, pgx 5.10.0, golang-migrate 4.19.1. Processes: `cmd/api`, `cmd/worker`, and the operator tool `cmd/antreinctl`. |
| Frontend framework and version | Node.js 24.24.0, Next.js 16.5.3 App Router, React 19.2.9, Tailwind CSS 4.3.3, strict TypeScript 6.0.3 (ADR-0006). |
| Package managers | `backend/go.mod` and `frontend/pnpm-lock.yaml` pin every version. No npm package may run an install script. |
| Repository organization | Modular monolith: `backend/internal/<module>/<layer>` with inward dependencies, `frontend/app` for routes and `frontend/src` for features, checked by `scripts/validate-repository-boundaries.py`. |
| Database and migrations | PostgreSQL 18, five reversible migrations in `backend/migrations`, separate roles for schema owner, API and worker, synthetic seed data. |
| Existing modules | `auth`, `users`, `locations`, `services`, `schedules`, `counters`, `queues`, `notifications`, `realtime`, `reports`, `audit`, and shared `platform` packages. |
| Routes and API endpoints | `/api/v1` as described in `api/openapi.yaml`. A test keeps the served and documented routes identical. |
| Frontend pages | Customer booking, digital ticket and check-in; staff counter, queue list, walk-in and check-in QR; administration, live operations, reports and audit; public display. |
| Authentication | Opaque rotating sessions in PostgreSQL, host-only cookies, CSRF and origin checks, capabilities with location scope (ADR-0003). |
| Realtime | SSE hints from a transactional outbox, replay, REST reconciliation and polling fallback (ADR-0004). One realtime replica. |
| Test frameworks | Go unit, PostgreSQL integration, concurrency and load tests; Vitest component tests; Playwright browser tests against the full stack. |
| Deployment | Local only, by ADR-0005: Compose stack with Caddy at `https://antrein.localhost`. Production is blocked by ARCH-005. |
| Implemented features | Every MVP workflow of the PRD. `docs/architecture/as-built.md` describes the result. |
| Partially implemented features | See the tasks with status `In Progress`; each one states what remains. |
| Missing components | A production environment, monitoring and alert delivery, an independent security review, and tests on browsers other than Chrome. |
| Conflicts with `DESIGN.md` | None known. Points that the PRD and the policies leave open are listed in `docs/architecture/as-built.md` and need the owner. |

Additional verified findings:

- `README.md` links the authoritative documents, ADR-0001 through ADR-0006, the policies and the guides. ADR-0006 is implemented and still needs the approval of the owner.
- The state model must use only `BOOKED`, `CHECKED_IN`, `CALLED`, `SERVING`, `COMPLETED`, `SKIPPED`, `CANCELLED`, `NO_SHOW`, and `EXPIRED`. Requested planning labels such as `PENDING`, `WAITING_FOR_CHECK_IN`, and `NEAR_TURN` are not queue statuses in the PRD. `near_turn` is a notification event, not persisted ticket state.
- `SKIPPED -> CHECKED_IN` is not an approved transition. The documented restoration path is policy-controlled `SKIPPED -> CALLED`.

## 2. Working Procedure

1. Read `PRD.md`, `AGENTS.md`, `DESIGN.md`, and `TASK.md`.
2. Inspect the relevant implementation before editing.
3. Select the highest-priority unblocked task whose dependencies are complete.
4. Change its status to `In Progress`.
5. Implement the smallest coherent change.
6. Add or update relevant tests.
7. Run the required validation commands.
8. Update documentation when behavior or architecture changes.
9. Change the task to `Completed` only when all acceptance criteria pass.
10. Record blockers, assumptions, and remaining risks.
11. Do not include unrelated changes in the same task.
12. Never bypass authorization, validation, database transactions, audit logging, or queue-state transition rules.

When a listed validation command does not yet exist, complete the task that establishes it first. Never replace a missing command with a claim of success.

## 3. Task Format

All backlog entries use this structure:

```markdown
- [ ] **TASK-ID — Task title**
  - **Workstream:** Backend / Frontend / Database / Realtime / Infrastructure / Quality
  - **Priority:** Must / Should / Could
  - **Status:** Not Started / In Progress / Blocked / Completed
  - **Depends on:** TASK-ID or None
  - **Requirement references:** PRD section, DESIGN section
  - **Scope:**
    - Specific implementation work.
  - **Acceptance criteria:**
    - Verifiable expected behavior.
  - **Validation:**
    - Commands, automated tests, or manual checks.
  - **Affected areas:**
    - Expected directories, modules, routes, tables, or components.
```

Stable prefixes are `SETUP`, `ARCH`, `DB`, `AUTH`, `RBAC`, `LOC`, `SVC`, `SCHED`, `COUNTER`, `QUEUE`, `CHECKIN`, `NOTIFY`, `RT`, `API`, `PUBLIC`, `STAFF`, `SUP`, `ADMIN`, `REPORT`, `AUDIT`, `SEC`, `OBS`, `TEST`, `PERF`, `DEPLOY`, `DOC`, and `RELEASE`.

## 4. Task Sizing Rules

- Each task must produce one independently verifiable result and be reviewable separately.
- Keep schema, repository, service/use-case, transport/API, frontend, and cross-cutting validation work separate unless one cannot provide value without the other.
- Add or update tests in the same task when behavior changes; dedicated quality tasks add broader boundary, regression, concurrency, or end-to-end coverage rather than postponing all testing.
- Include a migration for every schema change and OpenAPI updates for every contract change.
- Include loading, empty, validation, disconnected/offline, error, and confirmed-success states in user-visible tasks where relevant.
- Do not combine unrelated modules or perform opportunistic refactors.
- Do not add post-MVP integrations unless their prerequisite decision explicitly approves scope.
- Do not create pseudo-statuses to mirror screen copy. UI labels map to canonical PRD statuses.
- Queue-number allocation must never use `COUNT(*) + 1`, `MAX(number) + 1`, process memory, or Redis; use the approved PostgreSQL sequence-row transaction and unique constraints.
- A task blocked on product policy remains `Blocked`; do not hard-code an illustrative value from the PRD.

## 5. Status Summary

> This table is generated from the task entries below and must be updated whenever task status changes.

| Workstream | Total | Completed | In Progress | Blocked | Not Started |
|---|---:|---:|---:|---:|---:|
| Foundation | 30 | 24 | 5 | 1 | 0 |
| Database | 10 | 9 | 0 | 0 | 1 |
| Authentication and RBAC | 11 | 11 | 0 | 0 | 0 |
| Master Data | 6 | 6 | 0 | 0 | 0 |
| Queue Domain | 35 | 35 | 0 | 0 | 0 |
| Customer Frontend | 19 | 18 | 1 | 0 | 0 |
| Staff and Admin Frontend | 22 | 21 | 0 | 1 | 0 |
| Realtime and Notifications | 18 | 16 | 1 | 1 | 0 |
| Reports and Audit | 14 | 14 | 0 | 0 | 0 |
| Quality and Security | 51 | 21 | 12 | 1 | 17 |
| Deployment | 13 | 4 | 4 | 0 | 5 |

## 6. Implementation Phases

### Phase 0 — Repository Audit

The repository inspection is complete and recorded in Section 1. The tasks below address verified gaps and unresolved decisions; there is no redundant inspection task.

- [x] **ARCH-001 — Select and record the Go backend toolchain**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** AGENTS §8–9; DESIGN §1, §6, §42
  - **Scope:**
    - Approve the Go version, HTTP router/framework, PostgreSQL access approach, migration tool, validation library, logging library, UUID implementation, and backend test libraries in an ADR.
    - Prefer the standard library and minimal dependencies; record rejected alternatives and compatibility requirements.
  - **Acceptance criteria:**
    - Every backend bootstrap choice has an approved version and rationale.
    - Later backend tasks can use stable commands without guessing dependencies.
  - **Validation:**
    - Review the ADR against `AGENTS.md` and `DESIGN.md`; verify proposed versions from official release sources before approval.
  - **Affected areas:**
    - `docs/adr/`, future `backend/go.mod`, `README.md`

- [x] **ARCH-002 — Select and record the frontend toolchain**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** AGENTS §8, §10; DESIGN §1, §6, §25, §42
  - **Scope:**
    - Approve Node.js, Next.js, Tailwind CSS, package manager, App Router decision, TypeScript, linting, unit/component test, and end-to-end test versions.
    - Define lockfile ownership and browser-support policy without mixing routing conventions.
  - **Acceptance criteria:**
    - One package manager and one Next.js routing convention are approved.
    - Frontend setup and validation commands are unambiguous.
  - **Validation:**
    - Review the ADR and verify selected versions against official compatibility matrices.
  - **Affected areas:**
    - `docs/adr/`, future `frontend/package.json`, `README.md`

- [x] **ARCH-003 — Approve the browser authentication and session topology**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ARCH-001, ARCH-002
  - **Requirement references:** PRD §13.2; AGENTS §13; DESIGN §19, §28, §39, §42
  - **Scope:**
    - Confirm or amend the recommended opaque access/refresh sessions, cookie domains, same-site deployment, CSRF controls, expiration, rotation, and revocation behavior.
    - Record how Next.js and the Go API share authentication across development and deployed origins.
  - **Acceptance criteria:**
    - Cookie/token transport, CSRF, CORS, refresh, logout, and revocation behavior are approved.
    - No browser-readable long-lived credential is introduced without security review.
  - **Validation:**
    - Perform an architecture/security review with explicit local, staging, and production origin examples.
  - **Affected areas:**
    - `docs/adr/`, future `backend/internal/auth`, `frontend/src/lib/auth`

- [x] **ARCH-004 — Approve SSE and optional Redis usage**
  - **Workstream:** Realtime
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ARCH-001
  - **Requirement references:** PRD §13.1, §21; AGENTS §7, §12; DESIGN §21, §24, §39, §42
  - **Scope:**
    - Confirm SSE as the MVP realtime transport, polling fallback, event replay limits, and whether Redis is required at launch or only for horizontal fan-out.
    - Record failure behavior proving PostgreSQL remains authoritative.
  - **Acceptance criteria:**
    - Realtime transport and Redis launch scope are approved.
    - Reconnect/refetch and Redis-outage behavior are explicit.
  - **Validation:**
    - Review the decision against the five-second update target and expected topology.
  - **Affected areas:**
    - `docs/adr/`, future `backend/internal/realtime`, `frontend/src/lib/realtime`

- [x] **DOC-001 — Resolve queue operating policies**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** PRD §10, §22 Phase 0, §23; AGENTS §5–6; DESIGN §9, §12, §14, §42
  - **Scope:**
    - Obtain approval for booking horizon/cutoff, check-in mechanism/window, lateness, recall limit/timing, skip/no-show/expiry, priority eligibility, cancellation capacity restoration, and shared-versus-source capacity.
    - Record configuration ownership, defaults, override permissions, and mandatory reasons without treating PRD examples as defaults.
  - **Acceptance criteria:**
    - Every policy-dependent queue transition and validation rule has an approved, testable decision.
    - Unsupported statuses or transitions are not added.
  - **Validation:**
    - Product owner and operations stakeholder review the decision matrix against PRD open questions and acceptance criteria.
  - **Affected areas:**
    - `docs/product-decisions/queue-policies.md`, `DESIGN.md` after approval

- [x] **DOC-002 — Approve privacy and retention policy**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** PRD §13.2, §14, §23; AGENTS §13–14; DESIGN §20, §30, §32, §42
  - **Scope:**
    - Define customer PII, ticket, audit, report, export, idempotency, outbox, notification, and backup retention; anonymization; legal hold; deletion; and support-access rules.
    - Confirm phone encryption/masking and public-token expiration/rotation requirements.
  - **Acceptance criteria:**
    - Legal/organizational owners approve retention and masking rules.
    - Data jobs and schemas can be implemented without inventing legal periods.
  - **Validation:**
    - Complete privacy and security review; map each retained data class to owner, purpose, period, and deletion/anonymization action.
  - **Affected areas:**
    - `docs/policies/data-retention.md`, future migrations and retention jobs

- [x] **DOC-003 — Decide optional launch channels and display capabilities**
  - **Workstream:** Quality
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** PRD §11, §20, §23, Appendix A; DESIGN §23, §42
  - **Scope:**
    - Decide browser notification thresholds, customer OTP recovery, QR check-in, public-display voice calls, and whether any external email/WhatsApp/SMS channel is approved.
    - Record providers, consent, credentials, costs, and fallback behavior for each approved option.
  - **Acceptance criteria:**
    - Must/Should/Could launch scope is explicit for every optional channel.
    - Post-MVP integrations remain excluded unless explicitly approved.
  - **Validation:**
    - Product, operations, privacy, and procurement stakeholders sign off the channel matrix.
  - **Affected areas:**
    - `docs/product-decisions/channels.md`, future notification and display modules

- [ ] **ARCH-005 — Select deployment, backup, and observability providers**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Blocked
  - **Depends on:** ARCH-001, ARCH-002, ARCH-004
  - **Requirement references:** PRD §13, §18, §21; DESIGN §31, §34, §42
  - **Scope:**
    - Select hosting, managed PostgreSQL, optional Redis, TLS/load balancer, secret manager, logs, metrics, error tracking, and encrypted backup storage for development, staging, and production.
    - Record regions, availability assumptions, restore objectives, cost limits, and operational ownership.
  - **Acceptance criteria:**
    - All deployment dependencies have approved providers and environment boundaries.
    - Backup and restore testing is possible before pilot.
  - **Validation:**
    - Architecture and operations review the provider matrix against 99.5% availability and recovery requirements.
  - **Affected areas:**
    - `docs/adr/`, future `deploy/`, CI environment configuration

### Phase 1 — Project Foundation

- [x] **SETUP-001 — Create the modular-monolith repository structure**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ARCH-001, ARCH-002
  - **Requirement references:** DESIGN §5–§6, §41; AGENTS §8
  - **Scope:**
    - Create the approved `backend`, `frontend`, `api`, `tests/e2e`, `deploy`, and documentation directory boundaries without feature code.
    - Document dependency direction and ownership for domain, application, repository, transport, worker, and frontend feature layers.
  - **Acceptance criteria:**
    - The repository tree matches DESIGN §6 and contains no cross-layer circular dependency.
    - Backend and frontend bootstrap work is delegated to their separate tasks.
  - **Validation:**
    - Inspect the tree and run the documented module-boundary check.
  - **Affected areas:**
    - Repository root, backend, frontend, build manifests

- [x] **SETUP-002 — Implement validated runtime configuration and graceful process lifecycle**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-001, ARCH-003, ARCH-004, ARCH-005, ARCH-001
  - **Requirement references:** DESIGN §33–§35; AGENTS §9, §15
  - **Scope:**
    - Add typed environment configuration, secret redaction, UTC process convention, startup validation, API/worker lifecycle, timeouts, and graceful HTTP/SSE shutdown hooks.
  - **Acceptance criteria:**
    - Missing mandatory database/auth/public-URL configuration fails startup with a safe actionable error.
    - Secrets are never printed, and optional Redis/provider settings follow documented degradation behavior.
    - SIGTERM stops accepting work, drains bounded requests, and exits within configured grace time.
  - **Validation:**
    - Unit-test configuration combinations; process tests for startup failure and graceful termination; verify logs contain no configured secret values.
  - **Affected areas:**
    - Backend platform/config, API main, worker main, deployment configuration

- [x] **SETUP-003 — Establish the shared HTTP contract, request context, and error envelope**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-001, ARCH-003, ARCH-004, ARCH-005, ARCH-001
  - **Requirement references:** PRD §15; DESIGN §16–§17; AGENTS §9, §11
  - **Scope:**
    - Implement `/api/v1` routing, JSON conventions, request ID propagation, safe error mapping, bounded body handling, recovery middleware, and the `{data}` / `{error}` envelopes without feature routes.
  - **Acceptance criteria:**
    - Every response has `X-Request-ID`; safe client request IDs are accepted and otherwise generated.
    - Validation, unauthenticated, forbidden, conflict, rate-limit, and internal failures map to stable documented codes without stack traces or SQL details.
    - Panic recovery logs one redacted root error and returns `INTERNAL_ERROR` with request ID.
  - **Validation:**
    - Middleware/API tests for all error classes, malformed JSON, oversized payload, panic recovery, and request-ID behavior.
  - **Affected areas:**
    - Backend HTTP platform, API conventions, OpenAPI components

- [ ] **SETUP-004 — Create the OpenAPI skeleton and contract quality gate**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `TestEveryRouteIsDocumented` and `TestReadModelsMatchTheContract` tie the contract to the code. An automatic check for breaking changes is missing, because no version is published to compare with.
  - **Depends on:** SETUP-003, ARCH-001, ARCH-002
  - **Requirement references:** PRD §15; DESIGN §16–§17; AGENTS §11
  - **Scope:**
    - Create versioned OpenAPI metadata, shared error/page/request-ID/idempotency components, security schemes, critical route placeholders, linting, and compatibility checks.
  - **Acceptance criteria:**
    - The contract uses the approved queue-resource naming and declares the five critical templates in DESIGN §16.
    - Shared schemas match the implemented envelope and do not expose persistence models.
    - CI rejects invalid OpenAPI and undocumented breaking changes under the selected policy.
  - **Validation:**
    - Run OpenAPI lint/validation and a generated-client or schema-conformance smoke test.
  - **Affected areas:**
    - `api/openapi.yaml`, CI, backend DTO mapping, frontend API typing

- [x] **SETUP-005 — Provide local PostgreSQL and optional Redis development infrastructure**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-001, ARCH-003, ARCH-004, ARCH-005, ARCH-001
  - **Requirement references:** PRD §21; DESIGN §24, §34–§36; AGENTS §7
  - **Scope:**
    - Add reproducible local services, health checks, isolated test database setup, documented environment templates, and reset/cleanup commands. Redis remains optional and non-authoritative.
  - **Acceptance criteria:**
    - A clean checkout can start PostgreSQL, run a connection smoke test, and create an isolated integration-test database.
    - Redis can be disabled without preventing PostgreSQL-backed startup or tests.
    - No credentials or generated data are committed.
  - **Validation:**
    - Start/stop from a clean environment; exercise database and optional-Redis failure paths.
  - **Affected areas:**
    - Local infrastructure, deploy configuration, developer documentation, test setup

- [x] **SETUP-006 — Establish structured logging, health/readiness, and baseline metrics**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-002, SETUP-005
  - **Requirement references:** PRD §13.4, MVP AC 15; DESIGN §31; AGENTS §15
  - **Scope:**
    - Add structured JSON logs, correlation context, `/healthz`, `/readyz`, HTTP metrics, database-pool metrics hooks, and redaction rules.
  - **Acceptance criteria:**
    - `/healthz` reports process liveness without dependency checks; `/readyz` fails when PostgreSQL or migration compatibility is unavailable.
    - Logs include request ID, route template, duration, outcome, and safe actor/location context where known, but exclude secrets and PII.
    - Request rate, latency, and error metrics are exposed using the approved stack.
  - **Validation:**
    - API tests for endpoint semantics; dependency-failure test; automated secret/PII log assertions.
  - **Affected areas:**
    - API, worker, logging, metrics, deployment probes

- [x] **SETUP-007 — Establish backend, frontend, integration, and end-to-end test harnesses**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-001, SETUP-005, ARCH-001, ARCH-002
  - **Requirement references:** PRD §24; DESIGN §37; AGENTS §16–§17
  - **Scope:**
    - Configure Go unit/integration/concurrency test helpers, real PostgreSQL fixtures, frontend component tests, browser E2E runner, deterministic clock/ID seams, and test data cleanup.
  - **Acceptance criteria:**
    - Example unit, PostgreSQL integration, frontend, and browser smoke tests pass locally and in CI.
    - PostgreSQL-locking tests cannot silently substitute mocks or an in-memory database.
    - Test suites support deterministic parallel execution with isolated data.
  - **Validation:**
    - Run all four example suites twice, including parallel/race options selected by ARCH-001 and ARCH-002.
  - **Affected areas:**
    - Backend tests, frontend tests, E2E tests, local database, CI

- [ ] **SETUP-008 — Implement CI quality, security, and artifact gates**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `.github/workflows/ci.yml` contains the gates. They run on GitHub for pull request 1 (see Section 12). `main` has no required checks, the gates were not proven with failing examples, and no versioned artifact is published.
  - **Depends on:** SETUP-004, SETUP-007, ARCH-001, ARCH-002
  - **Requirement references:** DESIGN §28, §36–§37; AGENTS §17, §19
  - **Scope:**
    - Run formatting, linting, type checks, builds, unit tests, OpenAPI checks, migration-from-zero checks, PostgreSQL integration tests, dependency/container/secret scanning, and publish versioned build artifacts.
  - **Acceptance criteria:**
    - Pull requests cannot pass when a required gate fails, and each failure is attributable to one command.
    - CI applies all migrations to a fresh PostgreSQL database before integration tests.
    - Artifacts are immutable/versioned and contain no development secrets.
  - **Validation:**
    - Introduce controlled failing examples on a temporary branch/job to prove each gate blocks; restore green pipeline.
  - **Affected areas:**
    - CI configuration, backend, frontend, OpenAPI, migrations, security tooling

- [x] **SETUP-009 — Bootstrap the Go API and worker applications**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ARCH-001
  - **Requirement references:** AGENTS §8–9; DESIGN §5–6, §41
  - **Scope:**
    - Initialize the Go module, API and worker entry points, modular package boundaries, and graceful no-op startup without domain behavior.
  - **Acceptance criteria:**
    - API and worker compile and start from a clean checkout using pinned Go tooling.
    - Domain packages do not import transport or infrastructure adapters.
  - **Validation:**
    - Run `cd backend && go test ./...` and `go build ./cmd/api ./cmd/worker`.
  - **Affected areas:**
    - backend/go.mod
    - backend/cmd/api
    - backend/cmd/worker
    - backend/internal

- [x] **SETUP-010 — Bootstrap the Next.js and Tailwind frontend**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ARCH-002
  - **Requirement references:** AGENTS §8, §10; DESIGN §6, §25–27, §41
  - **Scope:**
    - Initialize the approved Next.js routing convention with TypeScript, Tailwind CSS, Indonesian base shell, and customer/staff/admin/display route groups.
  - **Acceptance criteria:**
    - A clean install, type check, lint, test, and production build succeed.
    - The shell renders at 320 px and uses one routing convention.
  - **Validation:**
    - Run the package-manager install, lint, type-check, test, and build commands selected by ARCH-002.
  - **Affected areas:**
    - frontend/package.json
    - frontend/app
    - frontend/src
    - frontend/tailwind.config.*

### Phase 2 — Database Foundation

- [x] **DB-001 — Establish migration lifecycle and least-privilege database roles**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-005, SETUP-008, ARCH-001, ARCH-002
  - **Requirement references:** DESIGN §10, §28, §36; AGENTS §7, §9
  - **Scope:**
    - Configure ordered migrations, schema version compatibility checks, migration/runtime/worker/reporting roles, forward-fix notes, and fresh-database verification.
  - **Acceptance criteria:**
    - Runtime roles cannot perform schema changes; ordinary application roles cannot update/delete append-only audit/event history.
    - Migrations apply from zero transactionally where safe and document mitigation for irreversible operations.
    - Readiness detects unsupported migration versions.
  - **Validation:**
    - Apply migrations to a fresh database, inspect grants, test denied writes, and run rollback/forward-fix procedure for the sample migration.
  - **Affected areas:**
    - Backend migrations, database grants, readiness, CI

- [x] **DB-002 — Add organization, location, user, role, permission, and session schema**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-001
  - **Requirement references:** PRD §12, §14; DESIGN §8, §10, §19
  - **Scope:**
    - Migrate organizations, locations, users, roles, permissions, user-role, role-permission, user-location, and auth-session tables with UUID IDs, statuses, normalized unique logins, token hashes, timestamps, and foreign keys.
    - Define every primary key, foreign key and delete action, unique constraint, check constraint, query index, and safe down migration; when rollback is unsafe, document the forward-fix and recovery procedure in the migration.
  - **Acceptance criteria:**
    - Location stores a required IANA timezone and unique public code; user grants can express global versus location scope without relying on UI labels.
    - Session records contain only hashed credentials and support expiry/revocation.
    - Foreign keys and uniqueness constraints reject orphan grants and duplicate assignments.
  - **Validation:**
    - PostgreSQL migration/constraint tests covering duplicate login/code, invalid statuses, orphan joins, expiry, and revocation fields.
  - **Affected areas:**
    - Database schema, auth, RBAC, locations

- [x] **DB-003 — Add service, schedule, holiday, counter, and counter-session schema**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-001, DB-002
  - **Requirement references:** PRD §14; DESIGN §8, §10, §12, §14
  - **Scope:**
    - Migrate services and configurable fields/policies, recurring schedules, date exceptions/holidays, counters, counter-service compatibility, and counter sessions with local calendar values and status/positive-range checks.
    - Define every primary key, foreign key and delete action, unique constraint, check constraint, query index, and safe down migration; when rollback is unsafe, document the forward-fix and recovery procedure in the migration.
  - **Acceptance criteria:**
    - Service code is unique per location; duration/capacity and schedule ranges reject invalid values.
    - Counter compatibility cannot link entities from different locations through the approved constraint/application strategy.
    - A partial unique index prevents overlapping active sessions for one counter.
  - **Validation:**
    - Fresh migration plus constraint tests for invalid ranges, duplicate service/counter codes, cross-location compatibility, and concurrent active-session insertion.
  - **Affected areas:**
    - Database schema, services, schedules, counters, sessions

- [x] **DB-004 — Add queue sequence, ticket, call, and event schema**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-001, DB-002, DB-003
  - **Requirement references:** PRD §8, §10, §14; DESIGN §8–§11; AGENTS §5–§7
  - **Scope:**
    - Migrate queue sequences, tickets, calls, and append-only events, including source, canonical status, public ID, booking code, sequence/prefix snapshots, service date, protected identity/hash, policy snapshot, capacity markers, assignment, version, and lifecycle timestamps.
    - Define every primary key, foreign key and delete action, unique constraint, check constraint, query index, and safe down migration; when rollback is unsafe, document the forward-fix and recovery procedure in the migration.
  - **Acceptance criteria:**
    - Status checks admit exactly the nine canonical statuses and terminal records are retained rather than cascade-deleted.
    - Unique constraints prevent duplicate public ID, booking code, and location/service/date sequence/number.
    - Call number is unique per ticket, and event history captures previous/new status, event type, actor/system identity, reason, and occurrence time.
  - **Validation:**
    - Migration and constraint tests for each allowed/rejected status, duplicate key, foreign key, lifecycle check, and append-only grant.
  - **Affected areas:**
    - Database schema, queue domain, privacy, reporting

- [x] **DB-005 — Add idempotency, outbox, audit, and notification schema**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-001, DB-002, DB-004
  - **Requirement references:** PRD §11, §13–§14; DESIGN §10, §18, §22–§23, §30
  - **Scope:**
    - Migrate hashed idempotency keys with fingerprints/responses, transactional outbox, immutable audit logs, and notification intents/attempts with dedupe and retry metadata.
    - Define every primary key, foreign key and delete action, unique constraint, check constraint, query index, and safe down migration; when rollback is unsafe, document the forward-fix and recovery procedure in the migration.
  - **Acceptance criteria:**
    - Unique scopes prevent duplicate idempotency execution, event publication identity, and notification intent.
    - Audit and queue events cannot be updated/deleted by ordinary runtime roles.
    - Stored response/error metadata excludes raw tokens, secrets, and unnecessary PII.
  - **Validation:**
    - Constraint/grant tests, idempotency conflict fixture, outbox claim fixture, and redaction review of representative rows.
  - **Affected areas:**
    - Database schema, idempotency, worker, audit, notifications

- [x] **DB-006 — Add queue integrity indexes and assignment constraints**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-004
  - **Requirement references:** PRD §10, §13.1; DESIGN §10–§13; AGENTS §7
  - **Scope:**
    - Add active-phone duplicate enforcement, next-ticket selection index, one active ticket per counter, active-assignment consistency, reporting/public-token indexes, and the approved cross-service duplicate lock strategy.
    - Record the affected primary/foreign keys, unique and check constraints, index predicates, rollback behavior, and forward-fix procedure for production data that violates a new invariant.
  - **Acceptance criteria:**
    - The partial duplicate index covers all active statuses and excludes terminal statuses exactly as approved.
    - `CALLED` and `SERVING` require both assigned counter and session; no counter can own multiple active called/serving tickets.
    - Query plans use intended indexes for public lookup, capacity/duplicate lookup, and FIFO next selection at representative volume.
  - **Validation:**
    - Real PostgreSQL constraint and `EXPLAIN` tests; synchronized concurrent inserts for duplicate identity and active counter ownership.
  - **Affected areas:**
    - Migrations, queue repository, performance, concurrency tests

- [x] **DB-007 — Provide schema fixtures and migration compatibility verification**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-002, DB-006
  - **Requirement references:** DESIGN §36–§38; AGENTS §16–§17
  - **Scope:**
    - Create deterministic seed/fixture builders for organization, roles, locations, services, schedules, counters, users, and queue history; verify migration-from-zero and supported upgrade paths without production seed assumptions.
  - **Acceptance criteria:**
    - Tests can construct minimal valid and deliberately invalid data without bypassing constraints.
    - Fresh and supported previous-version migrations produce equivalent expected schema.
    - Fixtures contain synthetic data only and are safe for logs/screenshots.
  - **Validation:**
    - Schema snapshot/introspection comparison, migration smoke test, and full integration fixture setup/teardown under parallel execution.
  - **Affected areas:**
    - Database tests, CI, integration fixtures, developer tooling

- [x] **DB-008 — Implement PostgreSQL connection pooling and transaction foundation**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-001, SETUP-002, ARCH-001
  - **Requirement references:** AGENTS §7, §9; DESIGN §5, §33, §38
  - **Scope:**
    - Implement context-aware PostgreSQL pool creation, bounded pool settings, statement/transaction timeouts, health checks, transaction runner, error classification, and graceful shutdown for API and worker processes.
  - **Acceptance criteria:**
    - Pool exhaustion and database outage return bounded, observable failures without falling back to memory or Redis.
    - Transaction callbacks commit once on success, roll back on every error or panic, preserve causes, and retry only approved serialization/deadlock failures.
  - **Validation:**
    - Run real-PostgreSQL tests for failure, timeout, cancellation, commit, rollback, retry classification, pool saturation, and shutdown.
  - **Affected areas:**
    - `backend/internal/platform/db`
    - `backend/cmd/api`
    - `backend/cmd/worker`

- [x] **DB-009 — Provide safe development seed data**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007
  - **Requirement references:** DESIGN §36–§37; AGENTS §9, §16
  - **Scope:**
    - Add an idempotent development-only seed command for synthetic roles, permissions, locations, services, schedules, counters, and non-production users.
  - **Acceptance criteria:**
    - Seed data contains no real PII or credentials, cannot run silently in production, and can be applied repeatedly without duplicates.
    - Seed identifiers and passwords are documented as development-only and reset deterministically.
  - **Validation:**
    - Apply the seed twice to fresh PostgreSQL, verify stable counts and constraints, then prove production configuration rejects it.
  - **Affected areas:**
    - `backend/cmd/seed`
    - `backend/internal/platform/seed`
    - development documentation

### Phase 3 — Authentication and Authorization

- [x] **RBAC-001 — Implement capability catalog and canonical role mapping**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-002, ARCH-003
  - **Requirement references:** PRD §5, §12; DESIGN §7, §19; AGENTS §4
  - **Scope:**
    - Define versioned permission codes and seed/map PRD `OFFICER`, `SUPERVISOR`, and `ADMIN` semantics to Staff, Supervisor, Location Admin, and Super Admin scopes without granting privileges from display labels.
  - **Acceptance criteria:**
    - Every protected phase 3–8 operation maps to an explicit capability and location/global scope.
    - Public display/Viewer grants no implicit internal queue/report/audit permission.
    - Seed changes are migration/version controlled and audited when modified through administration.
  - **Validation:**
    - Table-driven permission tests against the PRD RBAC matrix, including deny-by-default and cross-location cases.
  - **Affected areas:**
    - Auth domain, permission seeds, middleware contracts, admin UI capabilities

- [x] **AUTH-001 — Implement internal user credential and lifecycle service**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-001, ARCH-001, ARCH-002, ARCH-003
  - **Requirement references:** PRD FR-ADM-05, §13.2; DESIGN §19; AGENTS §9, §13
  - **Scope:**
    - Add normalized login handling, approved adaptive password hashing, create/activate/deactivate/password-reset use cases, status checks, password parameter upgrade, and session revocation hooks.
  - **Acceptance criteria:**
    - Plaintext passwords are never persisted or logged; hashes use reviewed library parameters.
    - Inactive users cannot authenticate, and password/status changes revoke applicable sessions.
    - User lifecycle changes enforce actor authority/location scope and append redacted audit records transactionally.
  - **Validation:**
    - Unit and PostgreSQL integration tests for normalization, hash verification/upgrade, deactivation, revocation, authorization, and audit rollback.
  - **Affected areas:**
    - Users domain/app/repository, auth sessions, audit

- [x] **AUTH-002 — Implement login, refresh, logout, and revocable cookie sessions**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-001, SETUP-003, ARCH-003, ARCH-004, ARCH-005
  - **Requirement references:** PRD FR-OFF-01, §13.2, MVP AC 13; DESIGN §16, §19
  - **Scope:**
    - Implement opaque access/refresh session issuance, hashed storage, rotation, expiry, logout/current-session revocation, all-session revocation, generic credential errors, and secure cookie settings.
  - **Acceptance criteria:**
    - Successful login creates no reusable raw token in storage; refresh rotation invalidates the prior credential.
    - Expired, revoked, inactive-user, malformed, and replayed rotated credentials are rejected consistently.
    - Login success/failure/logout/revocation emit safe metrics and audit records without credential leakage.
  - **Validation:**
    - API/integration tests for lifecycle, concurrent refresh replay, cookie flags, restart persistence, and generic failure response.
  - **Affected areas:**
    - Auth domain/app/repository/transport, cookies, audit, OpenAPI

- [x] **AUTH-003 — Enforce authenticated request, CSRF, and security-boundary middleware**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-001, SETUP-003, ARCH-003, ARCH-004, ARCH-005
  - **Requirement references:** PRD §13.2; DESIGN §19, §28; AGENTS §9, §13
  - **Scope:**
    - Add session authentication context, origin validation, CSRF token enforcement for cookie-authenticated mutations, explicit CORS, security headers, and safe unauthorized/forbidden behavior.
  - **Acceptance criteria:**
    - Every internal mutation fails closed for missing/invalid session, origin, or CSRF proof.
    - CORS never combines credentials with wildcard origin; configured security headers are present.
    - Public capability routes remain distinct and cannot acquire internal authority from cookies or client role claims.
  - **Validation:**
    - API security matrix covering allowed/denied origins, missing/stale CSRF, expired sessions, preflight, and public-route isolation.
  - **Affected areas:**
    - HTTP middleware, deployment domains, frontend auth client, OpenAPI security schemes

- [x] **RBAC-002 — Enforce capability, organization, location, resource, and field scope**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-001, AUTH-002, ARCH-003
  - **Requirement references:** PRD §12, MVP AC 13; DESIGN §19–§20; AGENTS §4, §13
  - **Scope:**
    - Implement reusable authorization policies and scoped repository/application lookups, with PII masking/full-view capabilities and concealed not-found behavior where appropriate.
  - **Acceptance criteria:**
    - Protected use cases authorize at route and application/resource level; changing a path/body location cannot escape grants.
    - Officer access is limited, Supervisor/Admin access respects assignment/global authority, and unauthorized PII is masked or omitted.
    - Denied operations cause no mutation, event, or audit side effect other than appropriate security audit/metrics.
  - **Validation:**
    - Table-driven unit and API tests across roles, locations, resource ownership, field visibility, and forged identifiers.
  - **Affected areas:**
    - Authorization service, repositories, DTO filtering, all protected modules

- [x] **RBAC-003 — Implement internal user, role, and location-grant administration**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-001, RBAC-002, ARCH-003
  - **Requirement references:** PRD FR-ADM-05, §12, MVP AC 10; DESIGN §16, §19, §30
  - **Scope:**
    - Add scoped list/create/update/deactivate endpoints and admin pages for users, roles, permissions, and location grants; prevent self-escalation and authority delegation beyond the actor's scope.
  - **Acceptance criteria:**
    - APIs provide bounded pagination, stable filters/errors, explicit DTOs, and same-transaction redacted audit records.
    - Location Admin can manage only explicitly approved local accounts; only authorized global actors manage global roles/permissions.
    - UI uses server-returned capabilities, handles loading/empty/validation/conflict/forbidden states, and does not imply backend authorization.
  - **Validation:**
    - Unit/API/UI tests for create/deactivate/grant/revoke, privilege escalation, cross-location access, session revocation, audit, keyboard access, and 320 px/desktop layouts as applicable.
  - **Affected areas:**
    - Users/RBAC APIs, admin frontend, audit, OpenAPI

- [x] **AUTH-004 — Add authentication abuse controls and security regression suite**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-001, RBAC-003, ARCH-003, ARCH-004, ARCH-005
  - **Requirement references:** PRD §13.2; DESIGN §19, §28, §37
  - **Scope:**
    - Rate-limit login by normalized account and source IP, test credential/session secrecy, establish audit/metric alerts for abuse, and scan auth code/dependencies.
  - **Acceptance criteria:**
    - Repeated failures return `RATE_LIMIT_EXCEEDED` with `Retry-After` without account enumeration.
    - Redis absence follows the approved safe fallback and does not create an unlimited abuse-sensitive path.
    - Regression tests prove unauthenticated/unauthorized internal endpoints reject access and no secrets enter logs/responses.
  - **Validation:**
    - API load/rate-limit tests, log capture assertions, dependency/secret scan, and complete protected-route negative test inventory.
  - **Affected areas:**
    - Auth transport, rate limiter, observability, CI security tests

- [x] **AUTH-005 — Implement the current-user and capability endpoint**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-003, RBAC-002, ARCH-003
  - **Requirement references:** PRD FR-OFF-01; AGENTS §4, §11; DESIGN §16, §19, §25
  - **Scope:**
    - Expose `/api/v1/auth/me` with safe user identity, session expiry, effective capabilities, and allowed location scopes without password or session secrets.
  - **Acceptance criteria:**
    - Revoked, expired, or inactive sessions return the canonical unauthenticated response.
    - Capability/location changes are reflected authoritatively and unavailable fields are omitted.
  - **Validation:**
    - Run API tests for active, expired, revoked, deactivated, cross-location, permission-change, and OpenAPI scenarios.
  - **Affected areas:**
    - `backend/internal/auth/transport`
    - `backend/internal/users/app`
    - `api/openapi.yaml`

- [x] **AUTH-006 — Build the internal login frontend**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, SETUP-010, ARCH-003
  - **Requirement references:** PRD FR-OFF-01; AGENTS §10, §13; DESIGN §19, §25–§27
  - **Scope:**
    - Build the Indonesian staff login page with labels, generic credential errors, loading/retry states, safe return paths, CSRF/session integration, and keyboard/mobile accessibility.
  - **Acceptance criteria:**
    - Credentials and session tokens never enter logs, URLs, local storage, or client error reports.
    - Successful login refetches session state; throttled, offline, invalid, and expired cases give safe guidance.
  - **Validation:**
    - Run component, accessibility, browser, throttling, and end-to-end login tests.
  - **Affected areas:**
    - `frontend/app/staff/login`
    - `frontend/src/lib/auth`
    - frontend authentication tests

- [x] **AUTH-007 — Protect frontend routes and recover from session expiry**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-005, AUTH-006, ARCH-003
  - **Requirement references:** AGENTS §4, §10; DESIGN §19, §25–§26
  - **Scope:**
    - Add server-validated protection for staff, supervisor, and admin routes and handle refresh, logout, revocation, and mid-operation expiry without treating client claims as authorization.
  - **Acceptance criteria:**
    - Unauthenticated users cannot render protected data and forbidden users receive a distinct safe state.
    - Session expiry clears sensitive client state and reconciles uncertain mutations before redirecting.
  - **Validation:**
    - Run route, refresh, logout, revocation, direct-navigation, forbidden, and session-expiry E2E tests.
  - **Affected areas:**
    - `frontend/app/staff`
    - `frontend/app/admin`
    - `frontend/src/lib/auth`

- [x] **RBAC-004 — Implement permission-based frontend navigation and controls**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-005, AUTH-007, RBAC-002, ARCH-003
  - **Requirement references:** PRD §12; AGENTS §4, §10; DESIGN §19, §25
  - **Scope:**
    - Build navigation and action visibility from server-returned capabilities and location grants while retaining backend checks for every operation.
  - **Acceptance criteria:**
    - Staff, Supervisor, Location Admin, Super Admin, and Viewer see only appropriate routes/actions.
    - Hidden controls do not imply authorization; forced requests remain rejected by API tests.
  - **Validation:**
    - Run component and E2E role/location matrices alongside backend negative-authorization tests.
  - **Affected areas:**
    - `frontend/src/lib/auth`
    - shared navigation components
    - protected feature actions

### Phase 4 — Locations, Services, Schedules, and Counters

- [x] **LOC-001 — Implement location management and timezone validation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-002, DB-003
  - **Requirement references:** PRD FR-ADM-01, §10.1; DESIGN §7, §29
  - **Scope:**
    - Implement scoped CRUD/activate/deactivate for name, code, address, IANA timezone, contact, and status, with safe handling of referenced locations.
  - **Acceptance criteria:**
    - Invalid IANA timezones and duplicate codes are rejected; server-local timezone is never substituted.
    - Deactivation does not delete operational history and is audited in the same transaction.
    - OpenAPI and API tests document conflict and authorization behavior.
  - **Validation:**
    - Unit/API/PostgreSQL tests for timezone/DST examples, uniqueness, scope, deactivation with references, and audit rollback.
  - **Affected areas:**
    - Locations domain/app/repository/transport, admin API, audit

- [x] **SVC-001 — Implement service and configurable registration-field management**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** LOC-001
  - **Requirement references:** PRD FR-ADM-02, FR-CUS-02; DESIGN §7, §10, §12
  - **Scope:**
    - Manage service code/name/prefix, expected duration, base capacity, booking/check-in/cancellation/priority policy references, active state, instructions, and bounded typed service-specific fields; snapshot mutable issuance policy where required.
  - **Acceptance criteria:**
    - Prefix/code/duration/capacity/field definitions are validated and changes cannot reset an existing service-day sequence.
    - Policy-dependent options cannot be enabled until their linked GAP decision is approved.
    - Sensitive-field classification and public/internal visibility follow DOC-002 and DOC-003 and all changes are audited.
  - **Validation:**
    - Domain/API/database tests for valid/invalid configuration, prefix change during active day, permissions, redaction, and audit.
  - **Affected areas:**
    - Services domain, configuration DTOs, booking schema inputs, audit

- [x] **COUNTER-001 — Implement counter and service-compatibility management**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** LOC-001, SVC-001
  - **Requirement references:** PRD FR-ADM-03; DESIGN §7, §10; AGENTS §6
  - **Scope:**
    - Manage counters and same-location service associations, activation, and safe compatibility changes around operational references.
  - **Acceptance criteria:**
    - Cross-location associations and duplicate compatibility rows are rejected.
    - A counter is deactivated rather than deleting history; changes affecting active sessions follow an explicit conflict rule.
    - Every create/update/deactivate/compatibility change is scoped and audited.
  - **Validation:**
    - API/integration tests for associations, cross-location attempts, active-session conflicts, scope, and audit.
  - **Affected areas:**
    - Counters domain/app/repository/transport, audit

- [x] **SCHED-001 — Implement recurring schedules and date-specific exceptions**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SVC-001
  - **Requirement references:** PRD FR-ADM-01, FR-ADM-04; DESIGN §7, §10, §12, §29
  - **Scope:**
    - Manage weekly local opening/service/registration windows and date-specific closure/hour/capacity overrides, preserving history and precedence of exceptions over recurrence.
  - **Acceptance criteria:**
    - Invalid/overlapping effective ranges are rejected under the approved model; local `date`/`time` values inherit location timezone.
    - Exception resolution precedence is deterministic and exposed through a narrow service-day policy interface.
    - Configuration changes lock affected service/service-day scope as required to avoid partial booking-policy observation and are audited.
  - **Validation:**
    - Domain/API/integration tests for exception precedence, DST/local-date boundaries, conflicting edits, scope, and concurrent booking-policy update locking.
  - **Affected areas:**
    - Schedules domain, holidays/exceptions, database, audit

- [x] **API-001 — Implement public active location and service catalog APIs**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, LOC-001, SCHED-001
  - **Requirement references:** PRD FR-CUS-01, §15.1; DESIGN §16, §20
  - **Scope:**
    - Expose active privacy-safe locations and services with operating/instruction/configurable-field metadata needed before availability, excluding internal policy, audit, and sensitive fields.
  - **Acceptance criteria:**
    - Inactive, unauthorized, or internal-only records/fields are absent, with deterministic ordering and bounded caching semantics.
    - DTOs expose public codes rather than relying on internal IDs where the approved contract requires codes.
    - Responses meet consistent envelope/error/OpenAPI conventions.
  - **Validation:**
    - API contract/privacy tests, inactive-record cases, deterministic ordering, cache-disabled behavior, and representative performance query plan.
  - **Affected areas:**
    - Public APIs, read repositories, OpenAPI, frontend catalog client

- [x] **ADMIN-001 — Build accessible administration pages for locations, services, schedules, and counters**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-003, LOC-001, SCHED-001
  - **Requirement references:** PRD §16, MVP AC 10; DESIGN §25–§27
  - **Scope:**
    - Add permission-aware list/forms for master data using typed API DTOs, Indonesian copy, reusable validation, pagination, conflict handling, and responsive accessible layouts.
  - **Acceptance criteria:**
    - Pages cover loading, empty, validation, conflict, forbidden, success, and stale/error states and never render a mutation successful before server confirmation.
    - Controls are keyboard accessible, labeled, not color-only, and usable at supported viewport sizes.
    - Capability-hidden controls remain protected by API tests for direct requests.
  - **Validation:**
    - Component/accessibility tests and E2E CRUD/deactivation flows for each resource under scoped and forbidden roles.
  - **Affected areas:**
    - Frontend admin routes/features/components, API client, E2E tests

### Phase 5 — Availability and Capacity

- [x] **SCHED-002 — Implement timezone-correct service-day schedule resolution**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SCHED-001, DOC-001
  - **Requirement references:** PRD FR-CUS-01, §10.1, §10.3; DESIGN §12, §29
  - **Scope:**
    - Resolve active location/service, local service date, recurrence, date exception, booking horizon, same-day cutoff, and effective opening/registration/check-in windows through an injected clock.
  - **Acceptance criteria:**
    - Date exceptions take precedence and closed/inactive/out-of-horizon requests return stable domain reasons.
    - UTC midnight and server timezone cannot change the location-local service date.
    - Ambiguous/nonexistent DST local times follow the approved documented policy.
  - **Validation:**
    - Table-driven unit tests across midnight, cutoff, DST, closed day, exception override, inactive service, and future horizon.
  - **Affected areas:**
    - Schedules domain/app, clock/timezone platform, availability

- [x] **SVC-002 — Implement capacity consumption and remaining-capacity calculation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SCHED-002, DB-006, DOC-001
  - **Requirement references:** PRD §10.3; DESIGN §12; AGENTS §6–§7
  - **Scope:**
    - Resolve effective service/date pool and compute used/remaining capacity from durable consumption/release markers for approved `SHARED` or `BY_SOURCE` policy.
  - **Acceptance criteria:**
    - Calculation follows the approved status/capacity matrix and never reopens quota merely because a ticket completed.
    - Remaining capacity never goes below zero, and source-specific results cannot leak another pool's sensitive details.
    - Capacity GET is explicitly advisory; booking must recheck under transaction lock.
  - **Validation:**
    - Unit/PostgreSQL tests for every canonical status, source pool, override, released/unreleased cancellation, overcommitted legacy state, and no-ticket state.
  - **Affected areas:**
    - Availability app/repository, service policies, capacity reporting

- [x] **API-002 — Publish the public availability API**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SVC-002, DOC-001
  - **Requirement references:** PRD FR-CUS-01, §15.1; MVP AC 2; DESIGN §16–§17
  - **Scope:**
    - Implement service/date/source availability endpoint returning effective hours, open/closed reason, remaining capacity, current called number, queue length, estimate, and check-in/arrival information safe for public use.
  - **Acceptance criteria:**
    - Invalid date/service and closed/full conditions use stable contract codes/fields without leaking configuration internals.
    - Endpoint is rate-limited, privacy-safe, documented in OpenAPI, and uses bounded/cache-safe versioning.
    - Response clearly states advisory availability and estimate semantics.
  - **Validation:**
    - API/OpenAPI/rate-limit/privacy tests plus query-plan/load smoke test against representative volume and p95 target instrumentation.
  - **Affected areas:**
    - Availability transport, OpenAPI, rate limiting, public frontend client

- [x] **PUBLIC-001 — Build service/date selection and availability presentation**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** API-002, API-001, DOC-001
  - **Requirement references:** PRD FR-CUS-01, §7.1, §16; DESIGN §25–§27
  - **Scope:**
    - Build Indonesian mobile-first location/service/date selection and availability display, preserving no more than five primary booking steps and treating GET results as advisory.
  - **Acceptance criteria:**
    - UI prominently shows operating hours, remaining capacity, current number, queue length, estimated wait/call, and clear estimate disclaimer.
    - Closed/full/no-counter/loading/offline/stale/error states explain the next action; correctness-sensitive continuation is disabled when authoritative checks cannot be reached.
    - Flow is keyboard accessible, labeled, not color-only, and usable from 320 px.
  - **Validation:**
    - Component/accessibility/responsive tests and E2E selection scenarios for available, closed, full, no-counter, API error, and offline states.
  - **Affected areas:**
    - Customer routes/features, design system, API client, E2E tests

- [x] **TEST-001 — Verify availability boundaries, consistency, and performance**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SCHED-002, PUBLIC-001, DOC-001
  - **Requirement references:** PRD §13.1, MVP AC 2; DESIGN §37–§38
  - **Scope:**
    - Add cross-layer tests that compare availability decisions with booking prerequisites, timezone boundaries, configuration races, realistic query plans, and read-performance instrumentation.
  - **Acceptance criteria:**
    - Shared decision logic prevents GET/POST rule drift while retaining booking's transactional recheck.
    - Tests cover local date rollover, final displayed slot, schedule edit race, source pools, and no-active-counter estimate.
    - Representative load results and p95 measurements are recorded against PRD targets without claiming unmeasured scale.
  - **Validation:**
    - Run unit/integration/API/E2E suites and approved load profile; review database plans and metrics.
  - **Affected areas:**
    - Availability tests, booking interface contract, performance reports, CI

### Phase 6 — Queue Booking

- [x] **QUEUE-001 — Implement customer identity normalization and secure ticket identifiers**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-004
  - **Requirement references:** PRD FR-CUS-02–03, §10.3, §13.2; DESIGN §10, §20, §32
  - **Scope:**
    - Normalize/validate name and phone, generate independent CSPRNG public IDs and booking codes, keyed phone hashes for duplicates, protected phone storage when approved, masking, and collision-safe retries.
  - **Acceptance criteria:**
    - Public IDs have at least 128 bits of entropy and are not derivable from database ID, booking code, or queue number.
    - Normalized phone hash supports duplicate enforcement without logging raw phone; public DTO masking follows policy.
    - Identifier collisions fail safely/retry boundedly without consuming an issued queue number outside the transaction.
  - **Validation:**
    - Unit/property tests for normalization/masking/entropy format, collision injection, malformed data, and log redaction.
  - **Affected areas:**
    - Queue domain, IDs/security platform, database fields, public DTOs

- [x] **QUEUE-002 — Implement the atomic booking and daily queue-number transaction**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SCHED-002, QUEUE-001, DB-005, DB-006, DOC-001
  - **Requirement references:** PRD FR-CUS-02, §10.1–§10.3, MVP AC 1–2 and 7; DESIGN §11–§12; AGENTS §7
  - **Scope:**
    - In one PostgreSQL transaction claim idempotency ownership, lock configuration, derive local service date, resolve schedule/window, take approved identity lock, lock/create daily sequence, recheck duplicate/capacity, increment sequence, insert `BOOKED` ticket with policy snapshots/capacity marker, queue event, applicable audit, outbox, and stored response.
  - **Acceptance criteria:**
    - No rejected validation/full/duplicate request consumes a sequence; committed online and walk-in tickets share monotonically increasing service-day sequence.
    - Unique constraints are the final guard; bounded retries apply only to serialization/deadlock/unexpected unique races, not business rejection.
    - Any transactional failure rolls back ticket, sequence increment, event, audit, outbox, and idempotency completion together.
  - **Validation:**
    - Real PostgreSQL integration tests for each rollback point and synchronized concurrency tests for final capacity, duplicate identity, and online/walk-in numbering.
  - **Affected areas:**
    - Queue app/repository/domain, schedules, capacity, idempotency, outbox, audit

- [x] **QUEUE-003 — Expose idempotent public booking API and stable validation errors**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, QUEUE-002, DOC-001
  - **Requirement references:** PRD §15.1, MVP AC 1–2; DESIGN §16–§18
  - **Scope:**
    - Implement the approved `POST /api/v1/queues` contract, require `Idempotency-Key`, map consent/field/schedule/capacity/duplicate failures, apply abuse controls, and return safe initial digital-ticket data.
  - **Acceptance criteria:**
    - Same key/fingerprint replays the original status/body and ticket; same key/different fingerprint returns `IDEMPOTENCY_CONFLICT`.
    - Response is `BOOKED`, contains public rather than internal identifiers, and never exposes raw token/session/constraint details.
    - Invalid data, missing consent, closed service, exhausted capacity, and active duplicate are distinct verifiable outcomes with no partial mutation.
  - **Validation:**
    - API/OpenAPI/rate-limit/idempotency tests and database assertions for no side effects on every failure.
  - **Affected areas:**
    - Queue transport, OpenAPI, idempotency, rate limiting, public API

- [x] **QUEUE-004 — Validate configurable service fields and consent snapshots**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-002, SVC-001
  - **Requirement references:** PRD FR-CUS-02, §7.1, §13.2; AGENTS §3, §9
  - **Scope:**
    - Validate submitted additional fields against the service's active typed schema, reject unknown/oversized/sensitive values as configured, record required consent/version/time, and snapshot the applicable field/policy definition.
  - **Acceptance criteria:**
    - Backend validation is authoritative and produces safe field-level errors without persisting invalid PII.
    - Required consent is explicit and versioned; booking cannot succeed without it.
    - Public retrieval omits service-specific sensitive values by default and audit/log payloads remain redacted.
  - **Validation:**
    - Unit/API tests for required/optional/type/bounds/unknown fields, concurrent schema version change, missing consent, and redaction.
  - **Affected areas:**
    - Service configuration, queue ticket payload, validation DTOs, consent/privacy

- [x] **STAFF-001 — Implement staff walk-in booking through the shared use case**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-002, QUEUE-003, DOC-001
  - **Requirement references:** PRD FR-OFF-07, §7.2, §10.1, MVP AC 7; AGENTS §3, §6
  - **Scope:**
    - Add authorized walk-in API using the same BKG-002 transaction with `WALK_IN` source, actor/location scope, applicable capacity pool, and audit; do not create a second allocator or duplicate-rule implementation.
  - **Acceptance criteria:**
    - Online and walk-in requests compete safely for one service-day sequence and the applicable approved capacity pool.
    - Staff cannot create outside granted location/service or bypass validation/duplicates without an explicitly approved override.
    - Walk-in creation is idempotent, audited with actor, and returns the same canonical ticket contract.
  - **Validation:**
    - Authorization/API/integration and synchronized online-versus-walk-in concurrency tests; audit assertions.
  - **Affected areas:**
    - Staff queue transport, shared booking app, RBAC, audit, OpenAPI

- [x] **PUBLIC-002 — Build the customer booking and confirmation flow**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-001, QUEUE-003, QUEUE-004, DOC-001
  - **Requirement references:** PRD FR-CUS-02, §7.1, §16; MVP AC 1–2; Appendix B
  - **Scope:**
    - Build responsive Indonesian identity/additional-field/consent review, safe submission, idempotent retry, conflict recovery, and redirect to the public ticket without account creation.
  - **Acceptance criteria:**
    - Entire acquisition remains within five primary steps, preserves safe input on validation errors, focuses the first invalid field, and prevents double submission.
    - Retry of the same intent reuses its idempotency key; a new key is generated only for a new confirmed intent.
    - Success renders only from committed response and stores/navigates the unguessable link without exposing it to logs/analytics.
  - **Validation:**
    - Component/accessibility/responsive tests and E2E cases for success, validation, consent, full/closed race after advisory availability, duplicate, timeout/retry, and 320 px layout.
  - **Affected areas:**
    - Customer booking routes/features, forms, API client, E2E tests

### Phase 7 — Digital Ticket and Public Queue Access

- [x] **PUBLIC-003 — Define the privacy-safe public ticket read model**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-001
  - **Requirement references:** PRD FR-CUS-03–04, §13.2; DESIGN §16, §20
  - **Scope:**
    - Project queue number, canonical status, location/service/date, current called number, people ahead, estimate, check-in deadline/instructions, masked contact, version, and allowed actions; exclude internal IDs, notes, full PII, audit, priority evidence, and provider errors.
  - **Acceptance criteria:**
    - Each canonical status maps to clear customer-facing data/instructions without introducing another domain status.
    - Allowed actions are derived server-side from policy/current state, not trusted client logic.
    - Projection returns no data from other customers and follows approved token-retention/rotation policy.
  - **Validation:**
    - Snapshot/privacy tests for all nine statuses, each role-independent public response, and forbidden field inventory.
  - **Affected areas:**
    - Queue query app/repository, public DTOs, privacy policy

- [x] **PUBLIC-004 — Expose rate-limited public ticket retrieval by unguessable ID**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-003
  - **Requirement references:** PRD FR-CUS-03–04, §15.1, MVP AC 3; DESIGN §16, §20
  - **Scope:**
    - Implement `GET /api/v1/queues/{publicId}` with capability access, stable version/conditional-read support, 404 concealment, rate limiting, and OpenAPI contract.
  - **Acceptance criteria:**
    - Valid random public ID returns only TKT-001 data; internal ID, queue number, or booking code alone cannot authorize lookup.
    - Invalid/expired/rotated tokens follow approved concealment behavior without enumeration clues.
    - Response supports safe polling/reconciliation and meets standard envelope/request-ID conventions.
  - **Validation:**
    - API/OpenAPI/privacy/timing-shape/rate-limit tests and lookup-index query-plan check.
  - **Affected areas:**
    - Public queue transport, OpenAPI, rate limiter, query repository

- [x] **PUBLIC-005 — Build the mobile-first digital ticket page**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-004
  - **Requirement references:** PRD FR-CUS-03–04, §16, Appendix B; MVP AC 3; DESIGN §25–§27
  - **Scope:**
    - Build `/q/[publicId]` with prominent queue number/status/current number/people ahead/estimate, ticket QR encoding only the public URL, arrival/check-in/cancellation guidance, and canonical-status presentation.
  - **Acceptance criteria:**
    - Estimate is labeled informational; every state explains what happened and the next action using text/icons as well as color.
    - Loading, not-found/expired-link, terminal, offline, stale, API error, and retry states are accessible and do not reveal token/PII.
    - Page works from 320 px, keyboard navigation is complete, and restrained live regions announce meaningful status changes.
  - **Validation:**
    - Component snapshots for all canonical statuses, automated accessibility/responsive tests, QR decode test, and browser E2E retrieval.
  - **Affected areas:**
    - Customer ticket route/features, UI components, API client, E2E tests

- [x] **PUBLIC-006 — Add safe polling and authoritative reconciliation to the ticket page**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-004, PUBLIC-005, ARCH-003, ARCH-004, ARCH-005
  - **Requirement references:** PRD FR-CUS-04, §13.1; MVP AC 8; DESIGN §21, §26
  - **Scope:**
    - Implement bounded polling fallback, conditional/versioned refetch, stale/disconnected indication, backoff, visibility-aware refresh, and authoritative reconciliation hooks to which later SSE can attach.
  - **Acceptance criteria:**
    - A connection failure never turns cached UI into authoritative state; stale data is visibly labeled.
    - Reconnect/version gap triggers REST refetch before rendering a mutation-sensitive update.
    - Polling configuration can meet the five-second normal target without uncontrolled duplicate requests.
  - **Validation:**
    - Browser tests with dropped/delayed/reordered responses, offline/online transitions, hidden tab, version gap, and recovery within configured target.
  - **Affected areas:**
    - Ticket frontend state, API client, polling/realtime interface, observability

- [x] **PUBLIC-007 — Prepare policy-driven public action surfaces without implementing transitions**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-003, PUBLIC-005
  - **Requirement references:** PRD FR-CUS-05–06; DESIGN §14, §20, §25
  - **Scope:**
    - Render server-provided check-in/cancel actions, confirmation shell, disabled/loading/error states, and action-result refresh contracts. Actual mutations remain owned by QSM-004 and QSM-009 to avoid duplicate transition logic.
  - **Acceptance criteria:**
    - Client never infers eligibility solely from displayed status and cannot submit an arbitrary target status.
    - Controls prevent double submission and preserve/reuse the same idempotency key for one intent.
    - Unsupported actions are absent or explicitly explained from server-provided capability data.
  - **Validation:**
    - Component/contract tests with allowed-action combinations and forged-client negative API tests deferred and linked to QSM-004/QSM-009.
  - **Affected areas:**
    - Ticket page actions, frontend mutation abstraction, public API contract

- [ ] **PUBLIC-008 — Verify digital-ticket privacy, resilience, and accessibility**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Privacy, status, layout and contrast checks are automated. A test with a real screen reader is missing.
  - **Depends on:** PUBLIC-003, PUBLIC-007
  - **Requirement references:** PRD §13, MVP AC 3 and 9; DESIGN §20, §26–§28, §37
  - **Scope:**
    - Add comprehensive public-link security, canonical-state rendering, accessibility, responsive, caching, polling, and no-cross-ticket-data regression tests.
  - **Acceptance criteria:**
    - Automated forbidden-field tests cover API payload, HTML, browser storage, logs, and analytics hooks.
    - All canonical statuses and invalid/rotated/expired-token behavior have deterministic UI/API coverage.
    - Keyboard/screen-reader smoke, contrast, reduced-motion, and 320 px tests pass for the primary ticket journey.
  - **Validation:**
    - Run API/component/E2E/accessibility/security suites and manually inspect representative network/log traces for token and PII leakage.
  - **Affected areas:**
    - Public ticket API/UI tests, security regression suite, CI

### Phase 8 — Queue State Machine

Canonical implementation note: booking creates `BOOKED`; `BOOKED` itself represents an issued ticket awaiting check-in; near-turn is an event, not a status. Supported transition mutations are implemented in Phases 9, 10, and 14 and must use the centralized policy below.

- [x] **QUEUE-005 — Implement the centralized canonical transition policy**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-004, DOC-001
  - **Requirement references:** PRD §8, §10.2, §10.4; DESIGN §9; AGENTS §5
  - **Scope:**
    - Define typed canonical statuses, terminal-state set, intent-specific transition commands, actor types, preconditions, reason requirements, and rejection codes in `queues/domain`; booking creation remains the only `none -> BOOKED` operation.
  - **Acceptance criteria:**
    - The policy supports only approved edges: `BOOKED -> CHECKED_IN/CANCELLED/NO_SHOW/EXPIRED`, `CHECKED_IN -> CALLED/CANCELLED`, `CALLED -> CALLED/SERVING/SKIPPED/NO_SHOW`, `SKIPPED -> CALLED/NO_SHOW`, and `SERVING -> COMPLETED`, subject to approved policy.
    - Every other edge, every terminal-state mutation, and arbitrary client-supplied status assignment is rejected.
    - Recall is an event-bearing `CALLED` self-transition; no controller contains transition rules.
  - **Validation:**
    - Exhaustive table/property tests over every source/target/actor combination, reason requirement, precondition, and terminal status.
  - **Affected areas:**
    - Queue domain, command interfaces, API error mapping

- [x] **QUEUE-006 — Persist transitions, queue events, audit, and outbox atomically**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-005, DB-005, DOC-001
  - **Requirement references:** PRD §8, §13.2, MVP AC 14; DESIGN §9, §22, §30; AGENTS §5, §14
  - **Scope:**
    - Add a shared transaction boundary using expected-current-status/version predicates that updates lifecycle timestamps/assignment, appends queue event, required redacted audit record, and versioned outbox event.
  - **Acceptance criteria:**
    - A stale/concurrent command updates zero rows and returns transition conflict without partial event/audit/outbox data.
    - Event records always include previous/new status, actor/system identity, reason/policy where required, occurrence time, and request/idempotency context.
    - Rollback at any write leaves authoritative ticket unchanged; realtime/notification delivery happens only after commit.
  - **Validation:**
    - Real PostgreSQL tests with injected failure after each write, concurrent expected-status updates, append-only grants, and outbox payload version checks.
  - **Affected areas:**
    - Queue app/repository, audit, outbox, transaction platform

- [x] **COUNTER-002 — Implement exclusive counter-session lifecycle**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RBAC-002, QUEUE-006, DB-003, COUNTER-001
  - **Requirement references:** PRD FR-OFF-02, §7.3; DESIGN §7, §10, §13
  - **Scope:**
    - Open/list/reconcile/close authorized counter sessions, enforce counter/service/location compatibility and one active session per counter, and reject close while the session owns a `CALLED` or `SERVING` ticket.
  - **Acceptance criteria:**
    - Database constraint/locking, not only a read precheck, prevents overlapping active sessions.
    - Open/close operations are idempotent where retryable, audited, and emit committed outbox events.
    - Counter restart/device disconnect does not silently close a session or mutate a ticket without approved policy.
  - **Validation:**
    - API/integration/concurrency tests for simultaneous opens, wrong officer/location/service, active-ticket close conflict, retry, restart reconciliation, and audit.
  - **Affected areas:**
    - Counter domain/app/repository/transport, auth, audit, outbox

- [x] **QUEUE-017 — Reject unsupported pseudo-statuses and transitions**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-005, DB-004, SETUP-004, DOC-001
  - **Requirement references:** PRD §10.2; AGENTS §5; DESIGN §9
  - **Scope:**
    - Reject `PENDING`, `WAITING_FOR_CHECK_IN`, and `NEAR_TURN` as persisted statuses and reject `SKIPPED -> CHECKED_IN`; represent near-turn only as an event/notification.
  - **Acceptance criteria:**
    - DTOs, domain APIs, and database constraints accept only canonical PRD statuses.
    - Tests prove unsupported assignments and terminal-state mutations fail without persistence.
  - **Validation:**
    - Run queue domain unit tests and PostgreSQL constraint tests.
  - **Affected areas:**
    - backend/internal/queues/domain
    - backend/migrations
    - api/openapi.yaml

### Phase 9 — Check-In and Cancellation

- [x] **CHECKIN-001 — Centralize check-in eligibility and transition policy**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, LOC-001, SVC-001, COUNTER-001, SCHED-001, DOC-001
  - **Requirement references:** PRD FR-CUS-05, §10.4, acceptance criteria 4; AGENTS §5–§6; DESIGN §9 and §14
  - **Scope:**
    - Implement a queue-domain check-in operation for only `BOOKED -> CHECKED_IN`. Evaluate server time in the location timezone, the ticket's policy snapshot/service policy, approved on-site mechanism, proof result, service date, and configured opening/deadline. Return stable domain failures such as too early, expired window, invalid proof, invalid transition, or inactive service without changing state. Do not add late-arrival overrides until policy is approved.
  - **Acceptance criteria:**
    - Only a valid `BOOKED` ticket inside its configured window and using an allowed on-site mechanism is eligible; terminal and all non-`BOOKED` states are rejected; no client-supplied time or status controls the decision; illustrative PRD times are not defaults.
  - **Validation:**
    - Table-driven unit tests cover every canonical status, opening/deadline boundaries in at least one non-UTC timezone, inactive service/date mismatch, supported/unsupported mechanisms, proof failures, and terminal-state rejection with an injected clock.
  - **Affected areas:**
    - backend/internal/checkin
    - api/openapi.yaml

- [x] **CHECKIN-002 — Implement idempotent public check-in transaction and endpoint**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, SETUP-004, SETUP-010, CHECKIN-001, DOC-001
  - **Requirement references:** PRD initial API §15.1, NFR idempotency/rate limiting; DESIGN §14, §16, §18, §20
  - **Scope:**
    - Implement `POST /api/v1/queues/{publicId}/check-in` using the public capability, on-site proof, rate limiting, and an `Idempotency-Key`. In one PostgreSQL transaction, conditionally update `BOOKED`, set `checked_in_at`, increment version, append the queue event, write required audit context, write the outbox event, and persist the idempotent response.
  - **Acceptance criteria:**
    - A successful request returns authoritative `CHECKED_IN` state and timestamp; replay of the same key/fingerprint returns the original response with no second event; key reuse with another fingerprint conflicts; invalid/expired proof and policy failures leave ticket/event/outbox/idempotency state consistent; invalid public IDs reveal no ticket existence.
  - **Validation:**
    - PostgreSQL integration/API tests cover success, same-key replay, fingerprint conflict, proof/window errors, conditional-update conflict, transaction rollback, rate limiting, public-token privacy, and OpenAPI conformance.
  - **Affected areas:**
    - backend/internal/checkin
    - api/openapi.yaml

- [x] **CHECKIN-003 — Implement staff-assisted check-in**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, AUTH-002, RBAC-002, CHECKIN-001, DOC-001
  - **Requirement references:** PRD FR-CUS-05; AGENTS §4 and §6; DESIGN §14 and §30
  - **Scope:**
    - Expose an intent-specific protected staff-assisted check-in operation. Enforce queue read/check-in capability, actor location scope, the approved staff-assistance mechanism, and the normal check-in window. Persist actor context and an audit record in the same transaction; do not silently create an override path.
  - **Acceptance criteria:**
    - Authorized staff at the ticket location can assist when policy permits; unauthorized role/location access is rejected; normal window and state rules still apply; any future late override is absent unless separately approved.
  - **Validation:**
    - Unit/API/integration tests cover role and location matrices, PII-safe errors, same-transaction audit/event/outbox persistence, and rollback.
  - **Affected areas:**
    - backend/internal/checkin
    - api/openapi.yaml

- [x] **CHECKIN-004 — Build the customer on-site check-in flow**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, CHECKIN-002, DOC-001
  - **Requirement references:** PRD FR-CUS-03/05 and pages §16; AGENTS §10; DESIGN §25–§27
  - **Scope:**
    - Add the Indonesian mobile-first check-in page/action to the public digital ticket. Render only server-allowed mechanisms, collect location code or QR challenge as approved, confirm the action, reuse one idempotency key while retrying the same intent, and render authoritative response/error states. Do not request remote geolocation as a substitute for on-site proof unless approved.
  - **Acceptance criteria:**
    - The action is offered only when returned in `allowedActions`; controls are protected from double submit; too-early, expired, invalid-proof, offline, and stale-state cases explain the next action; success updates/refetches the digital ticket; layout works at 320 px and does not rely on color alone.
  - **Validation:**
    - Component tests, keyboard/accessibility checks, responsive checks, and browser E2E for success, duplicate click/retry, invalid proof, expired window, offline state, and post-success refresh.
  - **Affected areas:**
    - frontend/src/features/checkin

- [x] **CHECKIN-005 — Add staff-assisted check-in to authorized ticket search/details**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** CHECKIN-003, DOC-001
  - **Requirement references:** PRD FR-CUS-05, FR-OFF-08; DESIGN §14 and §26
  - **Scope:**
    - Add an assisted check-in action to the protected ticket details workflow, using server capabilities rather than client role assumptions. Require explicit confirmation, show masked identity by default, and reconcile the ticket after mutation.
  - **Acceptance criteria:**
    - The control is absent when capability/scope/policy disallows it; duplicate submission is blocked; success and policy errors are clear; no unauthorized PII is exposed.
  - **Validation:**
    - Component and E2E tests cover allowed/forbidden roles, wrong-location ticket, successful check-in, stale status conflict, and keyboard operation.
  - **Affected areas:**
    - frontend/src/features/checkin

- [x] **CHECKIN-006 — Verify end-to-end and concurrent check-in safety**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** CHECKIN-002, CHECKIN-003, CHECKIN-004, CHECKIN-005, DOC-001
  - **Requirement references:** PRD acceptance criteria 4 and 13; AGENTS §16; DESIGN §37
  - **Scope:**
    - Add the phase-level test matrix for customer and staff check-in, including simultaneous attempts and transaction/event integrity.
  - **Acceptance criteria:**
    - Two concurrent valid attempts produce exactly one transition, one transition event, one outbox event, and one authoritative timestamp; an idempotent retry is distinguishable from a competing new intent; public and staff flows honor scope and privacy.
  - **Validation:**
    - Run PostgreSQL concurrency tests, API suite, and customer/staff E2E suite; retain assertions for event/outbox/audit row counts.
  - **Affected areas:**
    - tests/checkin

- [x] **QUEUE-007 — Implement cancellation eligibility and capacity-release decision**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, LOC-001, SVC-001, COUNTER-001, SCHED-001, DOC-001
  - **Requirement references:** PRD FR-CUS-06, §10.3, §10.4; AGENTS §5–§6; DESIGN §9 and §12
  - **Scope:**
    - Implement intent-specific cancellation policy for `BOOKED -> CANCELLED` and `CHECKED_IN -> CANCELLED` only. Require customer confirmation; require a reason for staff cancellation. Calculate whether capacity is restored from approved configured policy and local operating time, and record that decision explicitly. Do not permit cancellation from `CALLED`, `SERVING`, `SKIPPED`, or terminal states.
  - **Acceptance criteria:**
    - Eligibility is centralized and race-safe; capacity is released at most once and only when configured policy permits; no unsupported administrative status override is introduced; the transition records actor/reason and cancellation timestamp.
  - **Validation:**
    - Unit tests cover every canonical source status, release/no-release policy branches, operating-time boundaries, customer versus staff reason requirements, and terminal rejection.
  - **Affected areas:**
    - backend/internal/queue
    - api/openapi.yaml

- [x] **QUEUE-008 — Implement idempotent public cancellation transaction and endpoint**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, SETUP-004, SETUP-010, QUEUE-007, DOC-001
  - **Requirement references:** PRD initial API §15.1; AGENTS §6–§7; DESIGN §9, §16, §18, §20
  - **Scope:**
    - Implement `POST /api/v1/queues/{publicId}/cancel` with capability-token access, confirmation payload, rate limiting, and idempotency. In one transaction, lock/conditionally update the eligible ticket, set `cancelled_at`, apply capacity-release marker, append queue event and required audit context, enqueue outbox event, and store replay response.
  - **Acceptance criteria:**
    - Same-key replay does not repeat release/events; cancellation racing call-next can have only one committed outcome; rejected cancellation leaves all records unchanged; response exposes no internal ID or other customer data.
  - **Validation:**
    - PostgreSQL integration/API tests cover each eligible source state, replay/conflict, cancellation-versus-call race, release marker consistency, rollback, rate limit, public-token privacy, and OpenAPI.
  - **Affected areas:**
    - backend/internal/queue
    - api/openapi.yaml

- [x] **QUEUE-009 — Implement scoped staff/supervisor cancellation operation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, AUTH-002, RBAC-002, QUEUE-007, DOC-001
  - **Requirement references:** PRD FR-ADM-07 and RBAC §12; AGENTS §4, §6, §14; DESIGN §9 and §30
  - **Scope:**
    - Add protected cancellation using internal ticket ID, explicit `queues.cancel` authorization, location scope, mandatory reason, and policy-controlled actor eligibility. Reuse the same cancellation domain operation and transaction semantics; do not add cancellation from unsupported states.
  - **Acceptance criteria:**
    - Role and location scope are enforced in the backend; reason is nonblank and bounded; actor, redacted before/after values, release decision, request context, event, and outbox are committed atomically.
  - **Validation:**
    - Permission-matrix API tests and PostgreSQL rollback tests verify allowed/forbidden actors, wrong location, reason validation, stale state, and audit redaction.
  - **Affected areas:**
    - backend/internal/queue
    - api/openapi.yaml

- [x] **QUEUE-010 — Build customer cancellation confirmation and result states**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, QUEUE-008, DOC-001
  - **Requirement references:** PRD FR-CUS-06 and pages §16; AGENTS §10; DESIGN §25–§27
  - **Scope:**
    - Add cancellation to the digital ticket only when returned in `allowedActions`. Require a clear Indonesian confirmation, reuse the idempotency key on retry, explain that cancellation is terminal, and refetch after the mutation.
  - **Acceptance criteria:**
    - No action appears for `CALLED`, `SERVING`, `SKIPPED`, or terminal tickets; double click cannot submit twice; conflict because the ticket was called refreshes and explains current state; success shows `CANCELLED` without implying capacity was restored unless the API explicitly says so.
  - **Validation:**
    - Component/accessibility tests and E2E for `BOOKED`, `CHECKED_IN`, concurrent call conflict, retry/replay, offline state, and terminal refresh.
  - **Affected areas:**
    - frontend/src/features/queue

- [x] **QUEUE-011 — Verify cancellation race and capacity invariants**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-008, QUEUE-009, QUEUE-010, DOC-001
  - **Requirement references:** PRD §10.3 and acceptance criteria 6/11; AGENTS §7/§16; DESIGN §12/§37
  - **Scope:**
    - Add concurrency and journey coverage proving cancellation never corrupts call ownership or capacity.
  - **Acceptance criteria:**
    - In synchronized cancellation-versus-call-next tests exactly one transition commits; capacity release is never duplicated; event/audit/outbox history agrees with final state; the customer UI reconciles the losing result.
  - **Validation:**
    - Execute real-PostgreSQL concurrency tests plus API/E2E suites with row-count and state assertions.
  - **Affected areas:**
    - tests/queue

- [x] **CHECKIN-007 — Implement the approved on-site QR or location-proof adapter**
  - **Workstream:** Backend
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** DOC-001
  - **Requirement references:** PRD FR-CUS-05, §10.4; DESIGN §14, §42
  - **Scope:**
    - Implement only the check-in proof mechanism approved in DOC-001, including signed challenge/code validation, expiration, location binding, replay defense, and staff-assistance fallback.
  - **Acceptance criteria:**
    - Remote check-in is impossible through the adapter.
    - Invalid, expired, replayed, or wrong-location proof never changes ticket state.
  - **Validation:**
    - Run proof-adapter unit tests and API integration tests at expiry and replay boundaries.
  - **Affected areas:**
    - backend/internal/queues
    - backend/internal/platform/ids
    - api/openapi.yaml

### Phase 10 — Staff Queue Operations

- [x] **STAFF-002 — Implement scoped staff queue list and active-counter read model**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, AUTH-002, RBAC-002, COUNTER-002
  - **Requirement references:** PRD FR-OFF-02/08; AGENTS §4, §9; DESIGN §16, §19, §25
  - **Scope:**
    - Provide bounded, deterministic protected reads for the officer's active session, active ticket, eligible queue summary, and capabilities needed by the counter dashboard. Mask PII unless the actor has explicit operational need.
  - **Acceptance criteria:**
    - Reads are permission- and location-scoped; lists use bounded cursor pagination and stable ordering; no public token or unnecessary PII leaks; current session/ticket is recoverable after refresh.
  - **Validation:**
    - API tests cover authorization/location scope, pagination/order, masking, empty session, disconnected recovery payload, and query plans with representative indexes.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-003 — Implement protected ticket search and details**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, AUTH-002, RBAC-002
  - **Requirement references:** PRD FR-OFF-08; AGENTS §4, §9, §13; DESIGN §19 and §32
  - **Scope:**
    - Search authorized tickets by exact/prefix queue number, booking code, customer name, or normalized phone under strict bounds and location scope. Apply field-level masking and avoid broad unindexed substring scans or enumeration-prone behavior.
  - **Acceptance criteria:**
    - Search supports documented criteria with deterministic pagination; inaccessible tickets are absent/concealed; full phone/name/service fields require explicit capability; sensitive query values are not logged.
  - **Validation:**
    - API/repository tests cover each criterion, normalization, location isolation, masking, pagination, rate/size bounds, injection-safe sorting/filtering, and query plans.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-004 — Implement atomic call-next mutation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, COUNTER-002, STAFF-002, DOC-001
  - **Requirement references:** PRD FR-OFF-03, §10.2, acceptance criteria 5/6; AGENTS §5–§7; DESIGN §9, §13, §16, §18
  - **Scope:**
    - Implement `POST /api/v1/staff/queues/next` with required idempotency key. Lock the active authorized compatible session, reject an occupied counter, select only eligible `CHECKED_IN` tickets in deterministic FIFO with `FOR UPDATE SKIP LOCKED`, conditionally set `CALLED` and assignment, insert first call, queue event, audit context where required, outbox event, and replay response in one transaction.
  - **Acceptance criteria:**
    - One ticket is claimed at most once; un-checked-in and skipped tickets are excluded; priority is neutral unless an approved verified policy exists; no eligible ticket returns the documented empty result; replay returns the same ticket; counter/session/location compatibility is enforced.
  - **Validation:**
    - Unit ordering tests, PostgreSQL integration/idempotency tests, and synchronized multi-counter concurrency tests prove no double claim and deterministic behavior among unlocked rows.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-005 — Implement recall mutation (`CALLED -> CALLED`)**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-004, DOC-001
  - **Requirement references:** PRD FR-OFF-04; AGENTS §5; DESIGN §9 and §16
  - **Scope:**
    - Implement intent-specific recall of the active `CALLED` ticket. Validate session ownership/capability and the configured recall policy, append a uniquely numbered `queue_calls` row, update last-call time/count and version, and write `queue.recalled` event/outbox in one transaction without changing status.
  - **Acceptance criteria:**
    - Recall is available only for the active called ticket at a compatible active session; each accepted recall has one immutable call record; concurrent recalls cannot duplicate call numbers; no illustrative count/timing becomes a default.
  - **Validation:**
    - Unit policy tests plus PostgreSQL/API tests for ownership, wrong state/session, concurrent recalls, call numbering, transaction rollback, and event payload.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-006 — Implement skip mutation (`CALLED -> SKIPPED`)**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-005, DOC-001
  - **Requirement references:** PRD FR-OFF-05 and §10.4; AGENTS §5–§6; DESIGN §9 and §16
  - **Scope:**
    - Implement intent-specific skip with mandatory bounded reason. Enforce configured unanswered-call threshold/timing or explicitly authorized intervention, conditionally transition the active ticket to `SKIPPED`, preserve assignment/call history as designed, release counter operational availability according to approved policy, and atomically append queue event/audit/outbox.
  - **Acceptance criteria:**
    - Missing reason, unmet policy, wrong actor/session, stale state, or terminal state is rejected; no universal “three calls/five minutes” is hard-coded; skip history remains immutable and the counter can call next only when no `CALLED`/`SERVING` ticket remains.
  - **Validation:**
    - Unit/API/integration tests cover policy branches, reason validation, session ownership, stale/concurrent requests, counter availability, and atomic event/audit/outbox rows.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-007 — Implement start-service mutation (`CALLED -> SERVING`)**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-004
  - **Requirement references:** PRD FR-OFF-06; AGENTS §5–§6; DESIGN §9 and §16
  - **Scope:**
    - Implement `serve`/start operation for the active called ticket at the actor's counter. Conditionally set `SERVING`, `serving_at`, and version and append queue event/outbox in the same transaction.
  - **Acceptance criteria:**
    - Only `CALLED` can start; actor must own or be authorized for the active assigned session; another serving ticket/counter conflict is rejected; `serving_at` is set once from server time.
  - **Validation:**
    - Unit transition tests and API/PostgreSQL tests for state/session/role/location checks, duplicate submission, stale update, rollback, and timestamp immutability.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-008 — Implement complete-service mutation (`SERVING -> COMPLETED`)**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-007
  - **Requirement references:** PRD FR-OFF-06; acceptance criterion 5; AGENTS §5; DESIGN §9 and critical API §16
  - **Scope:**
    - Implement idempotent `POST /api/v1/staff/queues/{id}/complete`. Validate active session/actor, conditionally transition to terminal `COMPLETED`, set `completed_at`, calculate nonnegative duration from `serving_at`, store a bounded internal note under protected access, and atomically append queue event/outbox/idempotent response.
  - **Acceptance criteria:**
    - Completion is possible only from `SERVING`; retry returns the original completion; duration uses committed server timestamps; terminal state cannot mutate again; note never appears in public/SSE/display payloads or logs.
  - **Validation:**
    - Unit/API/PostgreSQL tests cover duration, idempotent replay/conflict, wrong actor/session/status, note bounds/privacy, rollback, and terminal rejection.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-009 — Implement staff walk-in creation orchestration**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, AUTH-002, RBAC-002, STAFF-002
  - **Requirement references:** PRD FR-OFF-07, §7.2, §10.1, acceptance criterion 7; AGENTS §6–§7
  - **Scope:**
    - Expose a protected walk-in creation workflow that calls the already-established atomic booking/sequence transaction with source `WALK_IN`, actor/location scope, consent/service fields, duplicate and capacity policy, and staff audit context. Do not create a second allocator or separate queue.
  - **Acceptance criteria:**
    - Online and walk-in use one service-day sequence and capacity policy; only authorized staff can create within scope; replay does not allocate another number; response uses the same stable ticket contract with appropriate protected fields.
  - **Validation:**
    - API/integration/concurrency tests mix online and walk-in requests and prove unique shared numbering, final-slot protection, duplicate enforcement, authorization, and idempotency.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-010 — Implement mark-no-show mutation for called tickets**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-005, DOC-001
  - **Requirement references:** PRD §10.4 and FR-ADM-07; AGENTS §5–§6; DESIGN §9 and §16
  - **Scope:**
    - Implement protected `CALLED -> NO_SHOW` with explicit `queues.no_show` capability, mandatory reason, configured unanswered-call threshold, active assignment handling, and same-transaction queue event/audit/outbox. Keep `BOOKED` and `SKIPPED` scheduled-policy evaluation separate from this manual called-ticket operation.
  - **Acceptance criteria:**
    - Only approved actor roles and locations may act; policy threshold is evaluated from immutable call records; final state is terminal; counter becomes operationally free; unsupported sources are rejected.
  - **Validation:**
    - Policy unit tests and API/PostgreSQL tests cover threshold boundaries, role/location, reason, stale races against start/skip, assignment history, and atomic records.
  - **Affected areas:**
    - backend/internal/staff
    - api/openapi.yaml

- [x] **STAFF-011 — Build recoverable staff counter dashboard shell**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, STAFF-002
  - **Requirement references:** PRD FR-OFF-02 and UX appendix; AGENTS §10; DESIGN §25–§27
  - **Scope:**
    - Build the Indonesian counter dashboard around authoritative active session/current-ticket state. Show session/counter/service context, eligible summary, connection state, and only server-returned action capabilities; recover state after refresh, timeout, or reconnect.
  - **Acceptance criteria:**
    - Large keyboard-accessible actions, loading/empty/forbidden/offline/stale states, no action flash before authorization, and no correctness-sensitive mutation while offline; masked PII is used by default.
  - **Validation:**
    - Component/accessibility tests and E2E for active/no session, occupied/empty counter, refresh recovery, forbidden scope, and offline/disconnected states.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-012 — Add Call Next action**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-004, STAFF-011
  - **Requirement references:** PRD FR-OFF-03 and UX appendix; DESIGN §26
  - **Scope:**
    - Add a dedicated Call Next control using one idempotency key per operator intent, disable it while pending or when the counter is occupied, and reconcile after ambiguous timeout.
  - **Acceptance criteria:**
    - Double click/retry cannot call another ticket; `204`/no eligible ticket has a clear empty state; conflict causes authoritative refetch; success announces the queue number and counter without leaking PII.
  - **Validation:**
    - Component and E2E tests for success, no eligible ticket, duplicate click, timeout/retry, stale occupied counter, and keyboard operation.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-013 — Add Recall action**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-005, STAFF-011, DOC-001
  - **Requirement references:** PRD FR-OFF-04; DESIGN §26
  - **Scope:**
    - Add recall only for a server-authorized `CALLED` active ticket, show call attempt count/times, and prevent duplicate pending requests.
  - **Acceptance criteria:**
    - No client hard-coded recall limit; policy denial is explained; successful recall updates immutable call history while status remains `CALLED`.
  - **Validation:**
    - Component/E2E tests for allowed/denied recall, stale state, repeat action, and accessible status announcement.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-014 — Add Skip action with mandatory reason**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-006, STAFF-011, DOC-001
  - **Requirement references:** PRD FR-OFF-05; DESIGN §26
  - **Scope:**
    - Add an explicit skip confirmation dialog with required bounded reason and server policy feedback.
  - **Acceptance criteria:**
    - Submission is impossible without a valid reason; success clears the active called-ticket action area only after server confirmation and refetch; policy/stale errors do not claim success.
  - **Validation:**
    - Component/accessibility/E2E tests for validation, success, denied threshold, concurrent state change, and keyboard focus management.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-015 — Add Start Service action**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-007, STAFF-011
  - **Requirement references:** PRD FR-OFF-06; DESIGN §26
  - **Scope:**
    - Add a dedicated Start Service control for the active called ticket, with double-submit protection and authoritative start timestamp.
  - **Acceptance criteria:**
    - Control appears only when allowed; success changes instructions to serving; timeout/stale conflict triggers refetch; client does not synthesize `serving_at`.
  - **Validation:**
    - Component/E2E tests for success, wrong session, duplicate click, stale state, and reconnect recovery.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-016 — Add Complete Service action and internal note**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-008, STAFF-015
  - **Requirement references:** PRD FR-OFF-06; DESIGN §16 and §26
  - **Scope:**
    - Add completion confirmation, optional bounded internal note, and idempotent retry. Show server-calculated duration and terminal result, then refresh the counter's availability.
  - **Acceptance criteria:**
    - Note is clearly internal and never rendered on public views; duplicate click/retry cannot complete twice; terminal result uses server timestamp/duration; next-ticket action becomes available only after reconciliation.
  - **Validation:**
    - Component/E2E tests for success, note bounds, retry, stale session, public privacy regression, and keyboard flow.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-017 — Build walk-in registration and staff ticket search**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, STAFF-003, STAFF-009
  - **Requirement references:** PRD FR-OFF-07/08; DESIGN §25–§27
  - **Scope:**
    - Build protected Indonesian walk-in registration using the existing booking fields/availability rules and protected ticket search/details with scope-aware masking.
  - **Acceptance criteria:**
    - Walk-in UI never implies separate numbering/capacity; duplicate/capacity/schedule conflicts are handled; search is debounced/bounded, permission-aware, and does not expose inaccessible results; idempotency key is reused only for the same submission.
  - **Validation:**
    - Component/accessibility/E2E tests for creation, online/walk-in numbering continuity, validation/conflicts, each search criterion, location isolation, and masking.
  - **Affected areas:**
    - frontend/src/features/staff

- [x] **STAFF-018 — Verify complete officer journey and mutation isolation**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-004, STAFF-005, STAFF-006, STAFF-007, STAFF-008, STAFF-009, STAFF-010, STAFF-012, STAFF-013, STAFF-014, STAFF-015, STAFF-016, STAFF-017
  - **Requirement references:** PRD acceptance criteria 5–7 and 13; AGENTS §16; DESIGN §37
  - **Scope:**
    - Add phase-level E2E and concurrency coverage for open session through call, recall, skip or start, complete, no-show, walk-in, search, and refresh/retry recovery.
  - **Acceptance criteria:**
    - Every critical mutation maps to one intent-specific endpoint/use case; unsupported transitions and terminal mutations fail; two officers never own one ticket; history, events, audits, and outbox rows match final state.
  - **Validation:**
    - Run unit, API, PostgreSQL integration/concurrency, and browser E2E suites with synchronized call/start/skip/no-show races.
  - **Affected areas:**
    - tests/staff

### Phase 11 — Waiting-Time Estimation

- [x] **QUEUE-012 — Implement explainable estimate calculation policy**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, COUNTER-002, STAFF-004, STAFF-008, DOC-001
  - **Requirement references:** PRD §10.5 and reports §17; AGENTS §6; DESIGN §15
  - **Scope:**
    - Implement a pure estimate service using effective tickets ahead, recent service durations for the same service/location, and active compatible counters. Use configured expected duration as fallback and return no estimated call time with reason `NO_ACTIVE_COUNTER` when none is active. Keep sample window/minimum/caps configurable and do not add ML.
  - **Acceptance criteria:**
    - FIFO/eligibility inputs match call-next ordering; median/average selection follows approved configuration; negative results clamp to zero; insufficient samples use configured duration; output includes computation time/version and is explicitly an estimate.
  - **Validation:**
    - Deterministic unit tests cover zero/multiple counters, no samples, outliers, fallback, tickets ahead, skipped/noneligible exclusion, completed-duration validity, and rounding boundaries.
  - **Affected areas:**
    - backend/internal/queue
    - api/openapi.yaml

- [x] **QUEUE-013 — Build estimate read model for availability and ticket responses**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, PUBLIC-004, QUEUE-012, DOC-001
  - **Requirement references:** PRD FR-CUS-01/03; DESIGN §15–§16
  - **Scope:**
    - Integrate the same estimator into service availability, public ticket, and protected queue reads without duplicating formulas. Return queues ahead, estimated call instant/range or null reason, and `estimatedAt`/version.
  - **Acceptance criteria:**
    - All surfaces use one computation contract; public output contains no other-ticket data; estimates are advisory and do not bypass transactional availability checks; stale/cached representations carry version/time.
  - **Validation:**
    - API/repository tests compare identical scenarios across availability/public/internal endpoints, verify masking, and inspect bounded query performance.
  - **Affected areas:**
    - backend/internal/queue
    - api/openapi.yaml

- [x] **QUEUE-014 — Trigger estimate refresh hints after approved state changes**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** COUNTER-002, CHECKIN-002, QUEUE-008, STAFF-004, STAFF-006, STAFF-007, STAFF-008, QUEUE-012, DOC-001
  - **Requirement references:** PRD §10.5; AGENTS §6/§12; DESIGN §15 and §22
  - **Scope:**
    - Define estimate-invalidated event metadata for check-in, call, completion, cancellation, skip/restoration, counter open/close, and supervisor intervention. Recompute on read or in idempotent derived processing; do not make estimate publication part of authoritative transition success.
  - **Acceptance criteria:**
    - Every listed committed mutation produces one deduplicable invalidation hint; a failed estimator/consumer cannot roll back queue state; duplicate delivery does not create conflicting versions.
  - **Validation:**
    - Integration tests assert emitted event coverage and idempotent handling; failure injection proves queue transactions remain committed and subsequent reads recover a current estimate.
  - **Affected areas:**
    - backend/internal/queue
    - api/openapi.yaml

- [x] **QUEUE-015 — Present estimates consistently on customer and staff views**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, QUEUE-013, DOC-001
  - **Requirement references:** PRD FR-CUS-01/03 and UX appendix; AGENTS §10; DESIGN §25–§27
  - **Scope:**
    - Add shared presentation for queues ahead, estimated wait/call time or range, last-calculated time, explicit estimate disclaimer, and no-active-counter/unavailable states.
  - **Acceptance criteria:**
    - No estimate is styled or worded as an appointment; null reason does not display a fabricated time; stale/offline data is labeled; changes are announced accessibly without noisy repeated announcements.
  - **Validation:**
    - Component/accessibility tests cover numeric/range/null/stale states, localization, timezone formatting, reduced motion, and 320 px layout.
  - **Affected areas:**
    - frontend/src/features/queue

- [x] **QUEUE-016 — Validate estimate correctness, responsiveness, and drift metrics**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-013, QUEUE-014, QUEUE-015, DOC-001
  - **Requirement references:** PRD goals/NFR and product metrics; DESIGN §31, §37, §38
  - **Scope:**
    - Add scenario tests and observability assertions for recomputation triggers, estimate latency, and estimate-versus-actual error measurement without PII.
  - **Acceptance criteria:**
    - All specified trigger scenarios update/refetch the estimate; no-counter and fallback behavior remain correct; metric calculation compares last relevant estimate with actual call time under a documented definition.
  - **Validation:**
    - Integration/E2E scenarios plus representative-data query/load checks; assert metrics contain location/service dimensions but no customer identifiers.
  - **Affected areas:**
    - tests/queue

### Phase 12 — Realtime Communication

- [x] **RT-001 — Define versioned realtime event envelopes and stream authorization**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, QUEUE-003, PUBLIC-004, AUTH-002, RBAC-002, ARCH-004
  - **Requirement references:** PRD FR-CUS-04, FR-DSP-01/02; AGENTS §12; DESIGN §21
  - **Scope:**
    - Define additive/versioned SSE envelopes with stable event ID, event type, resource version, occurred time, and minimal identifiers. Define separate ticket-capability, staff-location, and privacy-safe display projections; events are invalidation hints, not state snapshots.
  - **Acceptance criteria:**
    - Public ticket events require matching unguessable capability; staff streams require permission/location scope; display payloads include only queue number/counter information; unknown additive fields/event types are tolerated; no PII, internal notes, token, or audit data appears.
  - **Validation:**
    - Contract/unit tests validate schemas, authorization matrices, redaction, unknown fields, and OpenAPI/SSE documentation examples.
  - **Affected areas:**
    - backend/internal/rt
    - api/openapi.yaml

- [x] **RT-002 — Implement ticket, staff, and display SSE transports**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, RT-001, ARCH-004
  - **Requirement references:** DESIGN §21 and §33; PRD five-second target
  - **Scope:**
    - Implement `GET /api/v1/queues/{publicId}/events`, `GET /api/v1/staff/realtime?locationId=...`, and `GET /api/v1/displays/{locationCode}/events`. Support heartbeat comments, request cancellation, connection limits, graceful shutdown/drain, safe headers, and no REST mutations over SSE.
  - **Acceptance criteria:**
    - Unauthorized/cross-location streams fail before opening; disconnected clients release resources; heartbeat interval and connection limits are configuration; deployment drain causes browser reconnect rather than state loss.
  - **Validation:**
    - Handler/integration tests cover auth/scope, heartbeat, cancellation, slow/disconnected clients, graceful shutdown, limits, and privacy-safe serialization.
  - **Affected areas:**
    - backend/internal/rt
    - api/openapi.yaml

- [x] **RT-003 — Implement replay and reconciliation protocol**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, RT-001, ARCH-004
  - **Requirement references:** AGENTS §12; DESIGN §21–§22
  - **Scope:**
    - Honor `Last-Event-ID` against retained durable events. Replay only authorized retained hints in order; if an ID is absent, outside retention, or a gap cannot be proven complete, emit `reconcile.required` and require REST refetch.
  - **Acceptance criteria:**
    - Replay order is deterministic and duplicate-tolerant; scope filtering cannot leak another ticket/location; retention gaps never masquerade as complete replay; current PostgreSQL state remains authoritative.
  - **Validation:**
    - PostgreSQL integration tests cover exact replay, duplicate ID, unknown/expired ID, scope change, retention gap, concurrent new event during replay, and reconciliation response.
  - **Affected areas:**
    - backend/internal/rt
    - api/openapi.yaml

- [x] **RT-004 — Connect SSE nodes to committed event fan-out**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RT-002, RT-003, ARCH-004
  - **Requirement references:** AGENTS §8/§12; DESIGN §21–§22/§24
  - **Scope:**
    - Consume only post-commit outbox publications for stream fan-out. Support in-process fan-out for one replica and an optional Redis adapter for multiple replicas without making Redis authoritative; a missed hint is recovered through replay/poll/refetch.
  - **Acceptance criteria:**
    - Rolled-back transactions produce no SSE; duplicate publication is safe; Redis outage does not fail queue mutations and leads clients to reconcile; slow subscriber backpressure is bounded and cannot block the dispatcher.
  - **Validation:**
    - Integration/failure tests cover commit/rollback, duplicate delivery, subscriber overflow, process restart, optional Redis outage, and two-node fan-out when enabled.
  - **Affected areas:**
    - backend/internal/rt
    - api/openapi.yaml

- [x] **RT-005 — Build reusable SSE lifecycle and polling fallback client**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, RT-001, RT-002, ARCH-004
  - **Requirement references:** PRD FR-CUS-04; AGENTS §10/§12; DESIGN §21 and §26
  - **Scope:**
    - Build a typed client hook/service for EventSource lifecycle, exponential reconnect with jitter, last-event ID, visibility/network changes, stale-state labeling, conditional polling fallback, and authoritative query refetch on event/reconnect/gap.
  - **Acceptance criteria:**
    - Event payload never directly overwrites authoritative domain state; reconnect and every `reconcile.required` trigger a REST refetch; polling is bounded and stops when SSE is healthy; cleanup prevents duplicate connections/listeners.
  - **Validation:**
    - Fake-timer/component tests cover connect, duplicate hint, gap, reconnect, offline/online, hidden tab, polling activation/deactivation, and teardown.
  - **Affected areas:**
    - frontend/src/features/rt

- [x] **RT-006 — Integrate realtime into ticket, staff, and display views**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** STAFF-011, QUEUE-015, RT-005, ARCH-004
  - **Requirement references:** PRD FR-CUS-04 and FR-DSP-01/02; AGENTS §10/§12; DESIGN §25–§26
  - **Scope:**
    - Attach scoped streams to the digital ticket, staff operations dashboard, and public display. Invalidate/refetch relevant authoritative queries, preserve last display calls briefly when disconnected, and visibly label stale state.
  - **Acceptance criteria:**
    - Status/current call/estimate/counter changes appear after refetch; displays reveal no PII; ticket capability is not logged or put into telemetry; disconnected views explain stale state and recover without reload.
  - **Validation:**
    - Browser E2E covers all three views, disconnect/reconnect, missed event/gap, polling fallback, tab suspension, privacy regression, and update within the normal five-second target.
  - **Affected areas:**
    - frontend/src/features/rt

- [ ] **RT-007 — Instrument and bound realtime operations**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Metrics, limits and the signal table in `docs/runbooks/incidents.md` exist. Dashboards and live alerts need a monitoring provider (ARCH-005).
  - **Depends on:** RT-002, RT-004, ARCH-004
  - **Requirement references:** PRD observability §13.4; AGENTS §15; DESIGN §31/§38
  - **Scope:**
    - Add metrics/logs for active connections by safe scope class, connect/disconnect outcomes, replay/reconcile counts, fan-out delay, dropped/overflowed hints, polling fallback, and errors. Add configurable connection and per-principal limits without high-cardinality public IDs.
  - **Acceptance criteria:**
    - Dashboards/alerts can detect sustained delivery over five seconds, connection exhaustion, or fan-out degradation; logs carry request/correlation IDs and no tokens/PII.
  - **Validation:**
    - Metric tests and a representative SSE load test verify bounded memory/goroutines, graceful draining, safe labels, and threshold signals.
  - **Affected areas:**
    - tests/rt

- [x] **RT-008 — Verify realtime delivery SLA, privacy, and recovery**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RT-007, RT-004, RT-006, ARCH-004
  - **Requirement references:** PRD success metric and acceptance criteria 8/9; DESIGN §37–§38
  - **Scope:**
    - Add phase-level integration/E2E/load verification of post-commit delivery, multi-client scope isolation, public display privacy, reconnect, replay, and fallback.
  - **Acceptance criteria:**
    - At least 95% of tested normal-condition status changes are visible within five seconds under the agreed representative load; no rolled-back change appears; gaps recover from PostgreSQL; ticket/location clients never receive another scope's event.
  - **Validation:**
    - Run repeatable SSE load/latency test, privacy contract suite, failure-injection integration tests, and browser reconnect/polling E2E.
  - **Affected areas:**
    - tests/rt

### Phase 13 — Domain Events, Outbox, and Notifications

- [x] **NOTIFY-001 — Define domain-event catalog and versioning rules**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, CHECKIN-002, QUEUE-008, STAFF-004, STAFF-005, STAFF-006, STAFF-007, STAFF-008, STAFF-010
  - **Requirement references:** DESIGN §22; AGENTS §8/§12
  - **Scope:**
    - Define versioned envelopes and minimal payloads for canonical queue/counter events, including `queue.created`, `queue.checked_in`, `queue.called`, `queue.recalled`, `queue.skipped`, `queue.serving`, `queue.completed`, `queue.cancelled`, `queue.no_show`, `queue.expired`, `counter.opened`, and `counter.closed`. `queue.near_turn` is an event only, never a ticket status. Document additive evolution and consumer dedupe rules.
  - **Acceptance criteria:**
    - Every event has stable ID, version, aggregate ID/version, occurred time, actor/system context where safe, and no unnecessary PII/secrets; event names do not introduce queue statuses; consumers may ignore unknown additive fields.
  - **Validation:**
    - Schema/contract tests and fixture review verify all critical mutation mappings, redaction, version decoding, and unknown-field compatibility.
  - **Affected areas:**
    - backend/internal/notify
    - api/openapi.yaml

- [x] **NOTIFY-002 — Enforce same-transaction outbox writes for every critical mutation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** COUNTER-002, NOTIFY-001
  - **Requirement references:** AGENTS §5/§7/§8; DESIGN §9/§22
  - **Scope:**
    - Audit and complete outbox insertion coverage so ticket transition/call/counter-session commit and event insertion occur atomically. Centralize safe envelope construction without moving domain decisions into infrastructure.
  - **Acceptance criteria:**
    - Each committed critical mutation has exactly one expected outbox record per defined domain event; rollback leaves none; idempotent replay does not duplicate; event aggregate version matches committed state.
  - **Validation:**
    - PostgreSQL integration tests for each mutation assert ticket/call/queue-event/outbox atomicity and rollback; use unique event/dedupe constraints. Audit atomicity and complete audit coverage remain owned by dependent task AUDIT-002.
  - **Affected areas:**
    - backend/internal/notify
    - api/openapi.yaml

- [x] **NOTIFY-003 — Implement restart-safe outbox dispatcher**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, NOTIFY-002
  - **Requirement references:** DESIGN §22 and §33; AGENTS §9
  - **Scope:**
    - Implement bounded worker polling of due outbox rows with `FOR UPDATE SKIP LOCKED`, short claims, idempotent local consumers, publish acknowledgment, exponential backoff with jitter, attempt/error metadata, dead-letter state after configured maximum/age, and graceful shutdown.
  - **Acceptance criteria:**
    - Multiple workers do not concurrently own one due attempt; crash before acknowledgment causes safe redelivery; event is marked published only after durable consumer work/fan-out acceptance; poison events do not block the queue; diagnostic errors are redacted.
  - **Validation:**
    - PostgreSQL worker/concurrency tests cover two workers, duplicate delivery, crash/restart at claim/process/ack points, transient/permanent failure, backoff, dead letter, and graceful shutdown.
  - **Affected areas:**
    - backend/internal/notify
    - api/openapi.yaml

- [x] **NOTIFY-004 — Implement scheduled expiry/no-show policy evaluation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** NOTIFY-003
  - **Requirement references:** PRD §10.4; AGENTS §5–§6; DESIGN §9 and §22
  - **Scope:**
    - Implement database-backed, restart-safe evaluation for `BOOKED -> NO_SHOW` or `BOOKED -> EXPIRED` and `SKIPPED -> NO_SHOW` only according to approved service policy snapshots. Use conditional transitions and same-transaction queue event/audit system context/outbox; keep manual `CALLED -> NO_SHOW` in BE-1109.
  - **Acceptance criteria:**
    - Worker uses location-timezone policy but compares trusted instants; concurrent worker/manual mutation has one winner; no policy means no transition; terminal tickets are untouched; each automated action identifies policy version/system actor.
  - **Validation:**
    - Injected-clock unit tests and multi-worker PostgreSQL tests cover boundary instants, restart, duplicate scan, race with check-in/restore/cancel, both approved terminal choices, and missing policy.
  - **Affected areas:**
    - backend/internal/notify
    - api/openapi.yaml

- [x] **NOTIFY-005 — Implement near-turn threshold derivation**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-012, NOTIFY-003, DOC-003
  - **Requirement references:** PRD notifications §11; DESIGN §22–§23
  - **Scope:**
    - Derive `queue.near_turn` events when a checked-in ticket crosses configured tickets-ahead thresholds. Persist a dedupe key per ticket/threshold/policy version so repeated recalculation or event redelivery does not generate repeated alerts. Do not introduce `NEAR_TURN` as a status.
  - **Acceptance criteria:**
    - Thresholds are configuration, not hard-coded examples; crossing logic is monotonic/deduplicated for a policy version; skipped/cancelled/terminal tickets are not alerted; recalculation failures do not change queue state.
  - **Validation:**
    - Unit/integration tests cover threshold crossings, jumps across multiple thresholds, repeated events, restoration/reordering implications under approved policy, and noneligible states.
  - **Affected areas:**
    - backend/internal/notify
    - api/openapi.yaml

- [x] **NOTIFY-006 — Persist browser-notification intents and delivery attempts**
  - **Workstream:** Backend
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** NOTIFY-003, NOTIFY-005, DOC-003
  - **Requirement references:** PRD §11 and MoSCoW appendix; AGENTS §9; DESIGN §23
  - **Scope:**
    - Consume eligible near-turn/called/skipped/cancelled/completed events into deduplicated browser-notification intents. Enforce consent/preferences, versioned Indonesian templates, statuses `PENDING`, `SENDING`, `SENT`, `FAILED_RETRYABLE`, `FAILED_FINAL`, bounded timeout/retry, and redacted provider errors. Keep digital ticket authoritative.
  - **Acceptance criteria:**
    - One event/channel/template version creates at most one intent; no provider call occurs in a queue transaction; transient failures retry and permanent failures stop; missing permission/consent creates no unauthorized delivery; future WhatsApp/SMS/email are not implemented.
  - **Validation:**
    - Consumer/repository/adapter contract tests cover dedupe, consent, template rendering, retry/final failure, timeout, redaction, and queue-state independence.
  - **Affected areas:**
    - backend/internal/notify
    - api/openapi.yaml

- [x] **NOTIFY-007 — Implement browser notification permission and delivery UX**
  - **Workstream:** Frontend
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** RT-005, NOTIFY-006, DOC-003
  - **Requirement references:** PRD notifications §11 and MoSCoW; DESIGN §23/§25
  - **Scope:**
    - Request browser permission only after an explicit customer gesture and explain optional behavior in Indonesian. Register the approved browser notification mechanism, handle unsupported/denied states, and deep-link to the authoritative digital ticket without embedding sensitive data.
  - **Acceptance criteria:**
    - The app works fully when permission is denied/unsupported; no repeated coercive prompt; notification content is minimal and private; opening it refetches ticket state; in-page SSE updates remain available independently.
  - **Validation:**
    - Component/browser tests cover default/granted/denied/unsupported permission, duplicate registration, notification click, stale ticket, and privacy of title/body/URL.
  - **Affected areas:**
    - frontend/src/features/notify

- [x] **NOTIFY-008 — Add outbox and notification operational controls**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** NOTIFY-003, NOTIFY-006, DOC-003
  - **Requirement references:** PRD observability §13.4; AGENTS §15; DESIGN §31
  - **Scope:**
    - Add safe metrics/logs and runbook-visible diagnostics for outbox depth/oldest age, publish latency, retries/dead letters, scheduled-job lag, notification success/failure/latency, and worker health. Provide bounded authorized re-drive of dead-lettered events that remains idempotent; no arbitrary payload editing.
  - **Acceptance criteria:**
    - Sustained backlog/failure is alertable; diagnostic output excludes destination/token/payload PII; re-drive records actor/reason/audit and cannot mutate authoritative queue state twice.
  - **Validation:**
    - Metric/authorization tests and failure drills verify alerts, safe labels, dead-letter inspection/re-drive, worker restart recovery, and no duplicate consumer effect.
  - **Affected areas:**
    - tests/notify

- [x] **NOTIFY-009 — Verify event, worker, and notification failure semantics**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** NOTIFY-008, NOTIFY-004, NOTIFY-005, NOTIFY-006, NOTIFY-007, DOC-003
  - **Requirement references:** PRD risk mitigations and acceptance criteria 8/15; AGENTS definition of done; DESIGN §33/§37
  - **Scope:**
    - Add end-to-end fault-injection scenarios from committed queue mutation through outbox, SSE, derived event, and optional browser notification.
  - **Acceptance criteria:**
    - Queue commit survives notification/fan-out outage; rollback emits nothing; process restart resumes pending work; duplicate delivery has one consumer effect; dead-letter is observable; digital ticket remains correct throughout.
  - **Validation:**
    - Run PostgreSQL worker integration tests, provider-fake failures, restart tests, SSE/browser E2E, and metric/alert assertions.
  - **Affected areas:**
    - tests/notify

- [ ] **NOTIFY-010 — Implement an approved external notification provider adapter**
  - **Workstream:** Backend
  - **Priority:** Could
  - **Status:** Blocked
  - **Depends on:** DOC-003
  - **Requirement references:** PRD §11, §20; DESIGN §23, §42
  - **Scope:**
    - If explicitly approved, add one provider adapter for WhatsApp, SMS, or email behind the notification interface with bounded timeout, consent, redaction, and sandbox support.
  - **Acceptance criteria:**
    - No external channel ships without approval and credentials.
    - Provider failure records a retryable/final result but never rolls back booking.
  - **Validation:**
    - Run provider contract tests against a fake/sandbox and timeout/privacy tests.
  - **Affected areas:**
    - backend/internal/notifications
    - deploy/secrets
    - docs/notifications

### Phase 14 — Supervisor Features

- [x] **SUP-001 — Implement scoped live operations read model**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, COUNTER-002, STAFF-002, QUEUE-013
  - **Requirement references:** PRD FR-ADM-06; RBAC §12; DESIGN §16/§19
  - **Scope:**
    - Provide bounded supervisor/admin monitoring for authorized locations: counts/tickets by canonical status, active counters/sessions, current calls, waiting-time summaries, and congestion indicators based only on approved/configured thresholds. Support filters, cursor pagination, deterministic order, and field-level masking.
  - **Acceptance criteria:**
    - Supervisor sees only granted locations; Admin scope follows explicit grants/global capability; no invented status such as `WAITING_FOR_CHECK_IN` or `NEAR_TURN`; personal data is masked unless separately permitted; query does not expose public tokens/internal notes unnecessarily.
  - **Validation:**
    - Repository/API tests cover role/location matrices, all canonical statuses, filters/pagination/order, masking, empty states, and representative query plans.
  - **Affected areas:**
    - backend/internal/sup
    - api/openapi.yaml

- [x] **SUP-002 — Implement restore-skipped intervention (`SKIPPED -> CALLED`)**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** COUNTER-002, STAFF-006, DOC-001
  - **Requirement references:** PRD FR-ADM-07; AGENTS §4–§6; DESIGN §9 and §16
  - **Scope:**
    - Implement intent-specific restore/re-call of an eligible `SKIPPED` ticket to a compatible active counter/session. Require `queues.restore`, location scope, mandatory reason, policy validation, safe claim/assignment, a new call record, queue event, audit, and outbox in one transaction.
  - **Acceptance criteria:**
    - Only `SKIPPED` is accepted; selected counter is active, free, compatible, and authorized; concurrent restore/call operations cannot double-own ticket/counter; skip history is retained; reason and actor are auditable.
  - **Validation:**
    - Unit/API/PostgreSQL concurrency tests cover policy, scope, compatibility, occupied counter, stale state, two restorers, call numbering, rollback, and atomic audit/event/outbox.
  - **Affected areas:**
    - backend/internal/sup
    - api/openapi.yaml

- [x] **SUP-003 — Implement supported ticket reassignment intervention**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SUP-002
  - **Requirement references:** PRD FR-ADM-07; AGENTS §4 and §14; DESIGN §9/§30
  - **Scope:**
    - Implement a dedicated reassignment operation only for product-approved source states and compatible counters. Require intervention capability, location scope, mandatory reason, locks on ticket/source/target sessions as needed, and atomic history/audit/outbox. If policy remains unresolved, retain the endpoint/use case as blocked rather than allowing arbitrary counter/status changes.
  - **Acceptance criteria:**
    - No generic status/counter update is exposed; target counter is active/free/compatible; current ticket state does not change unless the approved transition explicitly requires it; races cannot assign two active tickets to one counter; before/after assignments are retained.
  - **Validation:**
    - Policy unit tests and synchronized PostgreSQL/API tests cover approved states, unsupported states, wrong location/service, occupied target, concurrent reassignments, rollback, and audit.
  - **Affected areas:**
    - backend/internal/sup
    - api/openapi.yaml

- [ ] **SUP-004 — Implement manual priority intervention only behind approved policy**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Blocked
  - **Remaining:** `QUEUE_POLICY_V1` disables priority, so the operation does not exist and a database check rejects any other value. It needs a new policy version.
  - **Depends on:** SUP-001, DOC-001
  - **Requirement references:** PRD §10.2 and risk mitigations; AGENTS §6/§14; DESIGN §13/§30
  - **Scope:**
    - Implement explicit priority override with `queues.override_priority`, verified category/evidence reference, mandatory reason, location scope, bounded allowed value, policy snapshot, queue event/invalidation, audit, and outbox. Do not ship a free-form reorder or drag-and-drop queue.
  - **Acceptance criteria:**
    - Without approved policy the operation is unavailable; with policy, invalid/unverified priority is rejected; default FIFO remains unchanged for neutral tickets; all changes are attributable and estimate/order recalculation is triggered.
  - **Validation:**
    - Unit/API/integration tests cover permission/scope, evidence validation, deterministic resulting order, race with call-next, audit redaction, and no-policy behavior.
  - **Affected areas:**
    - backend/internal/sup
    - api/openapi.yaml

- [x] **SUP-005 — Build supervisor live operations dashboard**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, RT-005, SUP-001
  - **Requirement references:** PRD FR-ADM-06 and pages §16; DESIGN §25–§27
  - **Scope:**
    - Build an Indonesian, permission-aware operations dashboard with location/service/status filters, active counters, current calls, wait summaries, congestion signal explanation, realtime invalidation/refetch, pagination, and stale/offline state.
  - **Acceptance criteria:**
    - Uses only canonical statuses and labels; no invented `WAITING_FOR_CHECK_IN`/`NEAR_TURN` status; unauthorized location filters/results are unavailable; tables/cards are keyboard accessible and not color-only; stale data is visibly labeled.
  - **Validation:**
    - Component/accessibility/E2E tests cover filters, pagination, empty/loading/forbidden, location isolation, SSE reconnect/polling, masking, and 320 px/desktop layouts where applicable.
  - **Affected areas:**
    - frontend/src/features/sup

- [x] **SUP-006 — Build explicit supervisor intervention flows**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-009, STAFF-010, SUP-002, SUP-003, SUP-004, SUP-005
  - **Requirement references:** PRD FR-ADM-07; UX appendix; DESIGN §26/§30
  - **Scope:**
    - Add separate confirmation workflows for cancel, mark no-show, restore skipped, approved reassignment, and approved priority change. Render controls from server capabilities/current state, require reason/evidence fields, and reconcile after every result.
  - **Acceptance criteria:**
    - There is no arbitrary status dropdown; each operation has distinct warning/copy/validation; unavailable policy-dependent controls remain absent; double submission is blocked; stale conflict refetches and never claims success.
  - **Validation:**
    - Component/accessibility/E2E tests for each action, reason/evidence validation, role/location denial, stale races, confirmation focus, and audit-visible outcome.
  - **Affected areas:**
    - frontend/src/features/sup

- [x] **SUP-007 — Verify supervisor scope, intervention races, and auditability**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SUP-001, SUP-002, SUP-003, SUP-004, SUP-005, SUP-006
  - **Requirement references:** PRD acceptance criterion 11/13/14; AGENTS §16; DESIGN §37
  - **Scope:**
    - Add phase-level permission, location-isolation, concurrency, realtime, and intervention-history verification.
  - **Acceptance criteria:**
    - Supervisors cannot observe or mutate outside grants; each intervention has one reasoned audit/event/outbox trail; races with officer actions have one valid winner; unsupported policy operations are unavailable.
  - **Validation:**
    - Run API permission matrix, PostgreSQL concurrency suite, and supervisor browser E2E including two-location isolation and SSE recovery.
  - **Affected areas:**
    - tests/sup

- [x] **SUP-008 — Implement registration closure and service-status interventions**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SUP-001, RBAC-002, SVC-001, SCHED-001, DOC-001
  - **Requirement references:** PRD FR-ADM-06–07; AGENTS §4, §6, §14; DESIGN §7, §12, §30
  - **Scope:**
    - Add reason-required operations to close/reopen registration or change service operational status at an assigned location without arbitrary ticket mutation.
  - **Acceptance criteria:**
    - New bookings observe committed closure/status transactionally; existing tickets follow approved policy only.
    - Actor, reason, before/after values, request context, audit, and outbox event commit together.
  - **Validation:**
    - Run authorization, concurrent booking/closure, rollback, audit, realtime, and supervisor E2E tests.
  - **Affected areas:**
    - `backend/internal/services`
    - `backend/internal/schedules`
    - supervisor operations UI
    - `api/openapi.yaml`

### Phase 15 — Admin Features

- [x] **ADMIN-002 — Build the protected administration application shell**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, SETUP-010
  - **Requirement references:** PRD FR-ADM-01–06; AGENTS §4, §10; DESIGN §19, §25–27
  - **Scope:**
    - Create permission-aware admin navigation, location context, responsive list/detail layouts, and shared loading/empty/forbidden/error states.
  - **Acceptance criteria:**
    - Navigation reflects server capabilities but direct API access remains backend-authorized.
    - The shell is keyboard accessible and supports scoped location administration.
  - **Validation:**
    - Run frontend component, route-guard, accessibility, and responsive tests.
  - **Affected areas:**
    - frontend/app/admin
    - frontend/src/features/admin

- [x] **ADMIN-003 — Implement location and service administration workflows**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ADMIN-002, LOC-001, SVC-001
  - **Requirement references:** PRD FR-ADM-01–03; DESIGN §7, §16, §25–26
  - **Scope:**
    - Build paginated/filterable create, edit, activate, and deactivate workflows for locations and services, including timezone, prefix, capacity, duration, fields, and policy validation.
  - **Acceptance criteria:**
    - Referenced operational data is deactivated rather than destructively deleted.
    - Server validation/conflicts and permission errors are rendered safely.
  - **Validation:**
    - Run component and E2E tests for scoped CRUD, validation, pagination, and deactivation.
  - **Affected areas:**
    - frontend/app/admin/locations
    - frontend/app/admin/services

- [x] **ADMIN-004 — Implement schedule, holiday, closure, and capacity-override workflows**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ADMIN-002, SCHED-001, DOC-001
  - **Requirement references:** PRD FR-ADM-02–03; DESIGN §12, §25, §29
  - **Scope:**
    - Build weekly schedule, breaks, service-specific schedules, holidays, exceptional closures, same-day cutoff, and capacity override forms with local-time semantics.
  - **Acceptance criteria:**
    - Ambiguous timezone values are rejected and effective precedence is previewed.
    - Capacity reductions below consumption return documented conflict behavior.
  - **Validation:**
    - Run frontend tests and E2E scenarios for recurrence, exception precedence, DST, and conflicts.
  - **Affected areas:**
    - frontend/app/admin/schedules
    - frontend/src/features/schedules

- [x] **ADMIN-005 — Implement counter and service-assignment administration workflows**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ADMIN-002, COUNTER-001
  - **Requirement references:** PRD FR-ADM-04; DESIGN §7, §16, §25
  - **Scope:**
    - Build counter list/create/edit/activate/deactivate and compatible-service assignment workflows with location scoping.
  - **Acceptance criteria:**
    - Cross-location assignments are rejected.
    - Counters with operational history are deactivated, not deleted.
  - **Validation:**
    - Run component, API, and E2E tests for assignments, scope, conflicts, and deactivation.
  - **Affected areas:**
    - frontend/app/admin/counters
    - frontend/src/features/counters

- [x] **ADMIN-006 — Implement user, role, permission, and location-grant administration UI**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ADMIN-002, RBAC-003
  - **Requirement references:** PRD FR-ADM-05; AGENTS §4; DESIGN §19, §25
  - **Scope:**
    - Build paginated/filterable user lifecycle, role assignment, permission matrix, and location grant workflows with sensitive confirmations.
  - **Acceptance criteria:**
    - Actors cannot grant privileges beyond their authority.
    - Status, role, and grant changes force authoritative session/capability refresh.
  - **Validation:**
    - Run frontend, API integration, and E2E authorization-matrix tests.
  - **Affected areas:**
    - frontend/app/admin/users
    - frontend/app/admin/roles

- [x] **ADMIN-007 — Verify administration validation, authorization, and audit coverage**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** ADMIN-003, ADMIN-004, ADMIN-005, ADMIN-006
  - **Requirement references:** PRD FR-ADM-01–06, AC-12–14; AGENTS §14, §16; DESIGN §30, §37
  - **Scope:**
    - Add end-to-end coverage across all admin configuration workflows, location scope, pagination, validation, deactivation, concurrent edits, and mandatory audit records.
  - **Acceptance criteria:**
    - Every protected mutation has negative role/location tests and an immutable redacted audit record.
    - No destructive deletion is possible for referenced operational data.
  - **Validation:**
    - Run backend integration/API tests and admin E2E suite against PostgreSQL.
  - **Affected areas:**
    - backend/test/integration
    - tests/e2e/admin
    - backend/internal/audit

### Phase 16 — Reports

- [x] **REPORT-001 — Define canonical report metric semantics**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-006, STAFF-008, STAFF-010, NOTIFY-004
  - **Requirement references:** PRD §17 and product metrics §19; DESIGN §7 reports and §15
  - **Scope:**
    - Define one shared metric contract for created/completed/cancelled/skipped/no-show counts, online versus walk-in, average/median wait, average/median service duration, volume by hour/day/location/service, capacity utilization, no-show rate, and scoped counter/officer productivity. Waiting time is exactly check-in to service start; service duration is start to completion. Define denominator/null handling without inventing policy.
  - **Acceptance criteria:**
    - Canonical statuses only; incomplete intervals are excluded from duration aggregates and reported as null/no-sample rather than zero; timezone buckets use selected location timezone; metric definitions are shared by JSON and CSV.
  - **Validation:**
    - Table-driven unit tests with fixed fixtures cover each metric, empty/partial data, cancellations/no-shows, source split, timezone day/hour boundaries, and median even/odd samples.
  - **Affected areas:**
    - backend/internal/report
    - api/openapi.yaml

- [x] **REPORT-002 — Implement scoped queue report query API**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, REPORT-001
  - **Requirement references:** PRD FR-ADM-08 and §17; DESIGN §16/§19/§38
  - **Scope:**
    - Implement `GET /api/v1/reports/queues` with authorized date range, location, service, officer, and canonical status filters, bounded range/page size, deterministic output, explicit timezone, and field-level privacy. Reuse canonical metrics and use read-only repository boundaries.
  - **Acceptance criteria:**
    - `reports.read` and location scope are enforced; Staff sees only explicitly allowed limited data; invalid/inaccessible filters fail safely; no customer PII/public tokens/internal notes are returned; report reads cannot mutate queue state.
  - **Validation:**
    - Repository/API tests cover every filter combination, role/location matrix, invalid ranges, pagination/order, privacy, timezone, and OpenAPI.
  - **Affected areas:**
    - backend/internal/report
    - api/openapi.yaml

- [x] **REPORT-003 — Implement protected CSV export**
  - **Workstream:** Backend
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** REPORT-002
  - **Requirement references:** PRD §17 and MoSCoW; DESIGN §16/§32/§38
  - **Scope:**
    - Implement `GET /api/v1/reports/queues.csv` from the same filter/metric contract. Stream bounded CSV safely, prevent spreadsheet formula injection, set UTF-8/content-disposition headers, avoid PII by default, and record export audit metadata. Keep asynchronous generated files out of scope until measured size requires and retention policy exists.
  - **Acceptance criteria:**
    - JSON and CSV totals match for identical filters; cells beginning with formula control characters are neutralized; unauthorized scope is rejected before streaming; interrupted export releases resources; filename/range/timezone are explicit.
  - **Validation:**
    - API/golden-file tests cover escaping, commas/newlines/Unicode, formula injection, empty result, large bounded stream, cancellation, authorization, audit record, and JSON/CSV parity.
  - **Affected areas:**
    - backend/internal/report
    - api/openapi.yaml

- [x] **REPORT-004 — Build reports filters, summaries, and tables**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, REPORT-002
  - **Requirement references:** PRD FR-ADM-08 and pages §16; AGENTS §10; DESIGN §25–§27
  - **Scope:**
    - Build permission-aware report filters and accessible summary/table views for required metrics. Preserve filters in a safe URL/query model, display timezone and metric definitions, and handle loading/empty/error/forbidden states.
  - **Acceptance criteria:**
    - Only authorized locations/services/officers are selectable; canonical statuses are used; averages/medians/null values are distinguishable; no PII appears; table remains keyboard/screen-reader usable.
  - **Validation:**
    - Component/accessibility/E2E tests cover filter combinations, empty/no-sample, pagination, invalid range, location scope, timezone label, and responsive layout.
  - **Affected areas:**
    - frontend/src/features/report

- [x] **REPORT-005 — Add CSV export UX**
  - **Workstream:** Frontend
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** REPORT-003, REPORT-004
  - **Requirement references:** PRD FR-ADM-08 and §17
  - **Scope:**
    - Add export using current authorized filters, clear pending/error state, server-provided safe filename, and no client-side reconstruction of report data.
  - **Acceptance criteria:**
    - Export request matches visible filters/timezone; duplicate clicks do not start uncontrolled exports; forbidden/expired-session responses are handled safely; UI does not claim completion before response begins successfully.
  - **Validation:**
    - Component/E2E tests compare request filters, successful download content/filename, empty export, unauthorized scope, network failure, and repeated click.
  - **Affected areas:**
    - frontend/src/features/report

- [x] **REPORT-006 — Verify report query performance and isolation**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** REPORT-002, REPORT-003
  - **Requirement references:** PRD read p95 target; DESIGN §38/§40
  - **Scope:**
    - Instrument report latency/error/export size with safe low-cardinality dimensions, inspect query plans on representative data, and enforce range/page/export bounds so reports cannot starve operational transactions.
  - **Acceptance criteria:**
    - Representative bounded JSON queries meet the agreed p95 target or documented remediation exists; CSV memory remains bounded; no customer/filter PII enters labels/logs; database pool impact is measurable.
  - **Validation:**
    - `EXPLAIN (ANALYZE, BUFFERS)` review on seeded representative data, load test concurrent operational/report traffic, memory/cancellation checks, and metric-label privacy test.
  - **Affected areas:**
    - tests/report

- [x] **REPORT-007 — Reconcile report outputs against operational history**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** REPORT-006, REPORT-002, REPORT-003, REPORT-004, REPORT-005
  - **Requirement references:** PRD acceptance criterion 12; DESIGN §37
  - **Scope:**
    - Add fixture-driven reconciliation from known ticket/event/call/session histories through report API, UI summaries, and CSV.
  - **Acceptance criteria:**
    - Required counts, wait/service statistics, source split, utilization, no-show rate, and scoped productivity reconcile exactly; JSON/UI/CSV agree; cross-location and unauthorized officer data never leak.
  - **Validation:**
    - Run repository/API/E2E/golden CSV suites against deterministic multi-location, multi-timezone fixtures.
  - **Affected areas:**
    - tests/report

### Phase 17 — Audit Logs

- [x] **AUDIT-001 — Define canonical audit action catalog and redaction policy**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** PRD security §13.2 and acceptance criterion 14; AGENTS §14; DESIGN §30
  - **Scope:**
    - Define stable action codes, entity types, required actor/system/request/location context, reason rules, and field-level before/after redaction for authentication, check-in assistance, cancellations, call/skip/restore/no-show/reassignment/priority, counter session operations, report export, outbox re-drive, and earlier configuration/user/role mutations. Do not place full phone, credentials, tokens, proof, internal note, or unnecessary service fields in audit JSON.
  - **Acceptance criteria:**
    - Every significant action maps to one documented code; required reason/context is explicit; redaction is deny-by-default and independently testable; system jobs identify policy/version rather than impersonating a user.
  - **Validation:**
    - Table-driven catalog/redaction tests with representative sensitive payloads and a coverage map to PRD/AGENTS audit requirements.
  - **Affected areas:**
    - backend/internal/audit
    - api/openapi.yaml

- [x] **AUDIT-002 — Enforce atomic audit coverage for critical queue/intervention mutations**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** NOTIFY-002, AUDIT-001
  - **Requirement references:** AGENTS §5/§14; DESIGN §9/§30
  - **Scope:**
    - Review and enforce same-PostgreSQL-transaction audit append for all critical staff/system mutations where practical. Customer lifecycle remains represented by queue events plus lawful request context; internal assisted/intervention actions must carry actor and reason. Remove no audit gaps without creating duplicate records on idempotent replay.
  - **Acceptance criteria:**
    - Mutation and required audit either both commit or both roll back; replay does not append another audit; before/after state matches committed values; failed/forbidden attempts are security logs/audits according to catalog but never false success records.
  - **Validation:**
    - PostgreSQL integration tests for every critical mutation assert audit count/content on success, replay, rollback, stale conflict, and unauthorized attempt.
  - **Affected areas:**
    - backend/internal/audit
    - api/openapi.yaml

- [x] **AUDIT-003 — Enforce audit immutability at database and application boundaries**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUDIT-002
  - **Requirement references:** AGENTS §14; DESIGN §10/§28/§30
  - **Scope:**
    - Ensure runtime roles can append through the controlled path but ordinary API/staff roles cannot update/delete audit rows. Expose no update/delete repository or endpoint. Retention deletion remains absent until approved legal/organizational policy.
  - **Acceptance criteria:**
    - Direct update/delete under runtime and read roles fails; migration/admin role boundary is documented/tested; application code has append/search only; relational links survive entity deactivation.
  - **Validation:**
    - PostgreSQL privilege integration tests, static route/repository review test where practical, migration checks, and attempted update/delete failure assertions.
  - **Affected areas:**
    - backend/internal/audit
    - api/openapi.yaml

- [x] **AUDIT-004 — Implement scoped audit search endpoint**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, AUDIT-001, AUDIT-003
  - **Requirement references:** PRD RBAC §12 and pages §16; AGENTS §14; DESIGN §16/§19/§30
  - **Scope:**
    - Implement `GET /api/v1/audit-logs` with `audit_logs.read`, Supervisor limited assigned-location scope, Admin approved broader scope, bounded date range, actor/action/entity/location filters, opaque cursor pagination, deterministic newest-first order, and already-redacted DTOs.
  - **Acceptance criteria:**
    - Unauthorized/cross-location rows are inaccessible; no filter bypasses scope; secrets/PII are absent even for Admin unless explicitly approved; results are append-only historical facts and include request ID/reason where lawful.
  - **Validation:**
    - Repository/API tests cover role/location matrix, each filter, pagination stability with concurrent inserts, invalid range, concealment, redaction, and OpenAPI.
  - **Affected areas:**
    - backend/internal/audit
    - api/openapi.yaml

- [x] **AUDIT-005 — Build permission-aware audit viewer**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-004, SETUP-010, AUDIT-004
  - **Requirement references:** PRD pages §16 and RBAC §12; AGENTS §10/§14; DESIGN §25–§27/§30
  - **Scope:**
    - Build an accessible audit list/detail viewer with permitted filters, pagination, human-readable canonical action labels, timestamp/timezone clarity, actor/system distinction, reason, and redacted before/after diff. It is read-only.
  - **Acceptance criteria:**
    - No edit/delete controls exist; location filter options follow server scope; redacted/missing fields are not guessed; loading/empty/forbidden/error states are clear; sensitive values do not enter client analytics.
  - **Validation:**
    - Component/accessibility/E2E tests cover Supervisor/Admin scope, filters/pagination, system versus user actor, redacted diff, cross-location denial, and keyboard navigation.
  - **Affected areas:**
    - frontend/src/features/audit

- [x] **AUDIT-006 — Monitor audit pipeline integrity without logging audit payloads**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUDIT-002, AUDIT-003
  - **Requirement references:** PRD observability/security; AGENTS §14–§15; DESIGN §31
  - **Scope:**
    - Add safe metrics/alerts for audit append failures, transaction rollbacks attributable to required audit failure, and unauthorized audit access attempts. Do not duplicate audit before/after payloads into logs or metrics.
  - **Acceptance criteria:**
    - A required audit-write failure fails the critical mutation safely and is alertable by action category; labels remain low-cardinality and PII-free; read-denial spikes are observable.
  - **Validation:**
    - Failure-injection and metric tests prove fail-closed mutation behavior, alert signal generation, and payload/token/PII absence.
  - **Affected areas:**
    - tests/audit

- [x] **AUDIT-007 — Verify audit completeness, immutability, redaction, and scope**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUDIT-006, AUDIT-002, AUDIT-003, AUDIT-004, AUDIT-005
  - **Requirement references:** PRD acceptance criterion 14; AGENTS §16–§17; DESIGN §37
  - **Scope:**
    - Add a phase gate that executes every significant internal workflow and reconciles expected audit entries, redaction, location scope, and immutable database privileges.
  - **Acceptance criteria:**
    - Every covered successful action has exactly one canonical audit record; required failures/access attempts follow catalog; no secret/token/full phone/internal note leaks; Supervisor/Admin visibility matches grants; ordinary users cannot alter history.
  - **Validation:**
    - Run audit coverage matrix, PostgreSQL privilege tests, API permission/redaction suite, and audit-viewer E2E; produce a machine-checked action-coverage report.
  - **Affected areas:**
    - tests/audit

### Phase 18 — Public Queue Display

- [x] **PUBLIC-009 — Freeze the public-display contract and privacy projection**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-003, QUEUE-006, RT-004, RT-005
  - **Requirement references:** PRD FR-DSP-01, FR-DSP-02, AC-8, AC-9; AGENTS §§10, 12, 13; DESIGN §§16, 20, 21, 25–26
  - **Scope:**
    - Define `GET /api/v1/displays/{locationCode}` and `/events`; include only location identity, called queue number, counter label, call timestamp/order, recent-call window, event/version identifiers, and stale-state metadata. Explicitly exclude customer identity, phone, public ticket token, internal IDs, notes, and service-specific sensitive fields.
  - **Acceptance criteria:**
    - Schema has an allowlist rather than entity serialization; unknown/inactive locations have safe documented responses; current and recent calls are deterministically ordered; a schema-level privacy test rejects forbidden fields.
  - **Validation:**
    - Run OpenAPI lint/conformance and display contract tests; inspect serialized fixtures for forbidden fields.
  - **Affected areas:**
    - `api/openapi.yaml`; display DTO/projection code under `backend/internal/realtime` or a dedicated display read module; contract fixtures.

- [x] **PUBLIC-010 — Implement the privacy-safe display read endpoint**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, PUBLIC-009
  - **Requirement references:** PRD FR-DSP-01, FR-DSP-02, AC-9; PRD API §15.1; AGENTS §§11, 13
  - **Scope:**
    - Resolve public location code, read current/recent calls through the projection, enforce bounded configurable recent-call count, rate-limit requests, and return a consistent error envelope without internal identifiers.
  - **Acceptance criteria:**
    - Public access needs no internal session; only active display-enabled locations resolve; response is bounded; malformed/enumeration-heavy requests are limited; database errors produce safe responses and request IDs.
  - **Validation:**
    - Run unit, PostgreSQL integration, API privacy, error-envelope, and rate-limit tests.
  - **Affected areas:**
    - Go handler/application/repository code; endpoint tests; rate-limit policy configuration.

- [x] **PUBLIC-011 — Publish and reconcile display realtime events**
  - **Workstream:** Backend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** RT-004, RT-005, PUBLIC-009, PUBLIC-010
  - **Requirement references:** PRD AC-8; NFR 13.1 status delivery; AGENTS §12; DESIGN §§21–22, 33
  - **Scope:**
    - Fan out committed call/recall/counter changes as hints, support event IDs/versions and reconnect, and require authoritative display refetch after reconnect or a detected gap. Realtime must never become queue truth.
  - **Acceptance criteria:**
    - Only committed state is emitted; duplicate events are harmless; gap/restart scenarios refetch; delivery is measurable against the five-second target; PostgreSQL remains authoritative if Redis/realtime is unavailable.
  - **Validation:**
    - Run realtime integration tests for call, recall, duplicate event, disconnect, gap, process restart, and polling fallback; measure event delay in test/staging.
  - **Affected areas:**
    - Display SSE handler/subscription; event mapping; heartbeat/reconnect contract; polling fallback integration tests.

- [x] **PUBLIC-012 — Build the responsive location display page**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, PUBLIC-010, PUBLIC-011
  - **Requirement references:** PRD FR-DSP-01, FR-DSP-02, AC-8, AC-9; PRD §16 Public; AGENTS §§10, 12; DESIGN §§25–27
  - **Scope:**
    - Build `/display/[locationCode]` with prominent current calls and a configurable recent-call list; provide Indonesian labels, large-screen readability, semantic markup, no color-only meaning, and no customer PII.
  - **Acceptance criteria:**
    - Current calls show queue and counter only; recent calls are ordered; 320 px and intended display resolutions render without clipping; keyboard/focus and reduced-motion behavior meet the documented target; no forbidden fields enter client state.
  - **Validation:**
    - Run frontend typecheck/lint/unit tests, axe checks, responsive screenshots, and browser tests at 320 px plus agreed display resolutions.
  - **Affected areas:**
    - Next.js route and feature components; typed API client; component and accessibility tests; responsive visual fixtures.

- [x] **PUBLIC-013 — Handle loading, empty, stale, disconnected, and error states**
  - **Workstream:** Frontend
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-012
  - **Requirement references:** AGENTS §10; DESIGN §26; PRD Appendix B
  - **Scope:**
    - Add accessible initial loading, no-current-call, invalid location, reconnecting, stale-data, offline, and safe error states. Preserve last calls briefly while clearly marking them stale; do not imply live accuracy while disconnected.
  - **Acceptance criteria:**
    - Every state explains what happened; stale data is visibly and semantically labeled; reconnect/polling restores authoritative data; failures never reveal PII or internal diagnostics.
  - **Validation:**
    - Run deterministic component tests with fake clock and E2E network interruption/recovery tests.
  - **Affected areas:**
    - Display state components; timers/state machine; UI and end-to-end tests.

- [x] **PUBLIC-014 — Add configurable browser voice announcements**
  - **Workstream:** Frontend
  - **Priority:** Should
  - **Status:** Completed
  - **Depends on:** PUBLIC-011, PUBLIC-012, DOC-003
  - **Requirement references:** PRD FR-DSP-03; Appendix A voice calls; DESIGN open question §42
  - **Scope:**
    - Announce queue and counter numbers via browser speech only when enabled; deduplicate repeated events; support mute, volume/device-operating guidance, and graceful unsupported-browser behavior. Do not send PII to speech APIs.
  - **Acceptance criteria:**
    - A new call is announced once; recall behavior follows approved policy; reconnect replay does not cause a burst; mute persists per approved local-storage policy; unsupported speech never blocks visual display.
  - **Validation:**
    - Run unit tests for dedup/replay and manual browser/device matrix checks with voice enabled and disabled.
  - **Affected areas:**
    - Voice adapter/component; configuration flag; deduplication tests; operator setup note.

- [x] **PUBLIC-015 — Prove public-display privacy and end-to-end behavior**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-010, PUBLIC-011, PUBLIC-012, PUBLIC-013, PUBLIC-014
  - **Requirement references:** PRD AC-8, AC-9; AGENTS §16; DESIGN §37
  - **Scope:**
    - Add API/E2E assertions for current/recent calls, live update, reconnect/polling, inactive location, unauthorized internal data, and a fixture containing realistic PII to prove projection safety.
  - **Acceptance criteria:**
    - Tests fail if name, phone, ticket/public token, notes, or internal IDs appear; normal call reaches display within target under the defined test profile; fallback restores state after transport failure.
  - **Validation:**
    - Run targeted API/E2E suites and capture timing/privacy evidence; do not mark complete unless the results are recorded.
  - **Affected areas:**
    - API privacy suite; Playwright display journey; forbidden-field scanner/fixture; evidence template.

### Phase 19 — Security and Privacy

- [x] **SEC-001 — Create the security threat model and data-flow inventory**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, ARCH-005
  - **Requirement references:** PRD NFR 13.2 and risk table; AGENTS §§13–14; DESIGN §§19–20, 28, 32
  - **Scope:**
    - Model public booking/ticket/display, staff/admin sessions, SSE, PostgreSQL, optional Redis/provider, logs, exports, backups, and CI supply chain; enumerate assets, actors, trust boundaries, abuse cases, and controls.
  - **Acceptance criteria:**
    - Covers token enumeration, account/session abuse, CSRF/XSS/injection, broken location scope, PII leakage, spam capacity exhaustion, privilege escalation, export/backup leakage, and dependency compromise; every high risk maps to a task/control.
  - **Validation:**
    - Structured security review with product, engineering, and operations sign-off recorded; unresolved high risks become release blockers.
  - **Affected areas:**
    - `docs/security/threat-model.md`; data-flow diagram; risk register with owners and treatment status.

- [x] **SEC-002 — Harden internal authentication and session lifecycle**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, SEC-001
  - **Requirement references:** PRD FR-OFF-01, NFR 13.2, AC-13; AGENTS §§9, 13; DESIGN §19
  - **Scope:**
    - Verify adaptive password hashing, secure HttpOnly/SameSite cookies, session-secret hashing, access/refresh expiration, rotation, logout/revocation, disabled-user handling, password/role-change revocation, generic login errors, and login throttling.
  - **Acceptance criteria:**
    - Raw credentials/tokens are never stored or logged; revoked/expired sessions fail; fixation and refresh replay are rejected; cookie flags match HTTPS topology; authentication events are audited without secrets.
  - **Validation:**
    - Run auth API/integration tests, cookie/header inspection, revocation scenarios, and password-hash benchmark in staging-like resources.
  - **Affected areas:**
    - Auth/session hardening code and configuration; unit/integration/API tests; password-parameter benchmark note.

- [x] **SEC-003 — Enforce authorization, location scope, and field-level access**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-002, RBAC-002, LOC-001, SVC-001, SCHED-001, COUNTER-001, QUEUE-003, QUEUE-006, REPORT-002, AUDIT-004
  - **Requirement references:** PRD §12, AC-13; AGENTS §§4, 9, 13; DESIGN §19
  - **Scope:**
    - Centralize permission checks at route/use-case/resource/location layers and implement field masks for customer phone and service-specific data. Prevent horizontal/vertical access and default-deny new protected routes.
  - **Acceptance criteria:**
    - Every internal endpoint rejects anonymous and out-of-scope actors; UI hiding is not relied upon; full PII requires explicit capability and operational need; report/audit access is scoped.
  - **Validation:**
    - Run table-driven unit tests and API tests across each role × location × operation × data field, including direct-route attacks.
  - **Affected areas:**
    - Authorization policy module; route inventory/matrix; policy tests for Officer, Supervisor, scoped Admin, global Admin mapping, and public access.

- [x] **SEC-004 — Protect public capabilities and abuse-sensitive endpoints**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-003, QUEUE-006, SEC-001
  - **Requirement references:** PRD FR-CUS-04/07, NFR 13.2; AGENTS §§9, 13; DESIGN §20
  - **Scope:**
    - Use independent ≥128-bit random public IDs, safe booking-code recovery, constant/generic not-found behavior where practical, token hashing where appropriate, bounded lookup, and per-IP/principal/location rate limits for booking, recovery, lookup, check-in, and cancellation.
  - **Acceptance criteria:**
    - Public IDs are not derived from sequence/internal ID; tokens never authorize another ticket; brute-force and spam paths are limited and observable; Redis loss follows documented safe degradation without becoming authority.
  - **Validation:**
    - Run entropy/format tests, authorization isolation tests, load/abuse tests, and log scans for token leakage.
  - **Affected areas:**
    - Token generator/storage policy; limiter rules; abuse tests; adaptive-CAPTCHA decision record without enabling CAPTCHA by default.

- [x] **SEC-005 — Implement transport and browser security controls**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, SEC-002
  - **Requirement references:** PRD NFR 13.2; AGENTS §13; DESIGN §28
  - **Scope:**
    - Enforce HTTPS redirect, TLS policy, HSTS after domain validation, CSP, frame restrictions, referrer/permissions policy, `X-Content-Type-Options`, explicit credentialed CORS origins, origin checks, and CSRF tokens for cookie-authenticated mutations.
  - **Acceptance criteria:**
    - HTTP is not accepted in deployed environments; wildcard credentialed CORS is impossible; unsafe cross-site mutations fail; CSP avoids broad unsafe exceptions unless reviewed; SSE/session behavior still works.
  - **Validation:**
    - Run automated header/CSRF/CORS tests and an external TLS/header scan against staging.
  - **Affected areas:**
    - Reverse-proxy/app header configuration; CSRF/CORS middleware; security-header and cross-origin tests.

- [x] **SEC-006 — Prevent injection, unsafe rendering, and secret leakage**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008
  - **Requirement references:** AGENTS §§9, 13, 20; DESIGN §28
  - **Scope:**
    - Require parameterized SQL and allowlisted sorting, bounds/DTO validation, React-safe rendering, no unsanitized HTML, safe error envelopes, startup secret validation, and centralized redaction for logs/audit/error tracking.
  - **Acceptance criteria:**
    - SQL/HTML/script payloads are treated as data; stack traces/SQL/constraint names are absent from responses; prohibited secret/PII classes do not appear in logs; secrets come only from environment/secret manager.
  - **Validation:**
    - Run SAST, injection payload tests, UI rendering tests, response snapshots, and log corpus scans.
  - **Affected areas:**
    - Secure coding helpers; lint/static rules where practical; negative API/UI tests; secret/redaction test corpus.

- [ ] **SEC-007 — Approve and implement privacy, retention, and anonymization controls**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `PRIVACY_POLICY_V1` retention, customer requests, anonymization and the deletion ledger work and are tested. Expiry of real backups and the support case process need a production owner.
  - **Depends on:** DB-007, SEC-001, DOC-002
  - **Requirement references:** PRD NFR 13.2 and open question 12; AGENTS §13; DESIGN §32
  - **Scope:**
    - Inventory purpose and lawful/approved use of name, phone, consent, service fields, audit, reports, exports, and backups; define retention/legal hold/access/deletion; implement masking, encryption decision, controlled anonymization jobs, export expiry, and backup-expiry propagation.
  - **Acceptance criteria:**
    - No production PII is accepted before retention is approved; duplicate-detection hashes remain purposeful and protected; anonymization preserves permitted aggregates but is irreversible; jobs are audited/retryable; backups follow approved expiry.
  - **Validation:**
    - Run policy review, field inventory reconciliation, anonymization integration tests on synthetic data, and isolated backup/restore expiry verification.
  - **Affected areas:**
    - Approved privacy/retention policy; schema/job changes; data-subject procedure; anonymization and restore-retention tests.

- [ ] **SEC-008 — Add supply-chain, container, and secret scanning gates**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `make audit` and CI check Go and npm advisories, lockfiles are frozen, actions and images are pinned by digest. GitHub secret scanning with push protection is on, and GitGuardian checks pull requests. The dependency review blocks new high-severity advisories in a pull request. Image scanning and an SBOM are missing.
  - **Depends on:** SETUP-008
  - **Requirement references:** DESIGN §28; AGENTS Definition of Done
  - **Scope:**
    - Scan Go modules, npm dependencies, lockfiles, container images, IaC, and repository history/current diff for known vulnerabilities and secrets; define severity policy, exceptions, ownership, and expiry.
  - **Acceptance criteria:**
    - Critical/high findings block release unless an approved time-bounded exception exists; lockfiles and SBOM are generated; secrets are never printed; scanner failures fail closed for release branches.
  - **Validation:**
    - Run all scanners against a test finding and verify gate behavior; archive reports as CI artifacts.
  - **Affected areas:**
    - CI security jobs; scanner configuration; SBOM artifacts; exception template.

- [ ] **SEC-009 — Complete independent security verification**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs a reviewer who did not build the system.
  - **Depends on:** PUBLIC-015, SEC-002, SEC-008
  - **Requirement references:** PRD AC-9, AC-13, AC-14; AGENTS §§16–17
  - **Scope:**
    - Conduct focused review/penetration testing of public tokens, RBAC/location scope, staff sessions, CSRF/CORS, injection/XSS, display privacy, exports, audit immutability, and rate-limit bypasses.
  - **Acceptance criteria:**
    - No unresolved critical/high issue remains; medium issues have owner/date or explicit acceptance; retests prove fixes; no real customer data is used.
  - **Validation:**
    - Execute and record the approved security test plan against staging; retain sanitized evidence.
  - **Affected areas:**
    - Security test report; reproducible findings; remediation tasks; residual-risk acceptance record.

### Phase 20 — Observability

- [x] **OBS-001 — Harden and verify request context and structured logging**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, SEC-006
  - **Requirement references:** PRD NFR 13.4; AGENTS §15; DESIGN §31
  - **Scope:**
    - Emit JSON logs with timestamp, level, service, environment, request ID, route template, safe actor/location context, duration, outcome, and redacted error category; propagate IDs through API, worker, outbox, and SSE.
  - **Acceptance criteria:**
    - Each request has one correlation ID; errors are logged once centrally with preserved cause; no secret/public token/full phone/name appears; high-cardinality/raw URL fields are avoided.
  - **Validation:**
    - Run unit/API/worker tests and scan captured logs with forbidden-value fixtures.
  - **Affected areas:**
    - Logging package/middleware; redaction policy; request-ID response behavior; log schema tests.

- [x] **OBS-002 — Harden dependency-aware liveness and readiness behavior**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, DB-007, LOC-001, SVC-001, SCHED-001, COUNTER-001
  - **Requirement references:** PRD NFR 13.4, AC-15; AGENTS §15; DESIGN §31
  - **Scope:**
    - Add `/healthz` without dependency checks and `/readyz` for PostgreSQL, required configuration, and migration compatibility; optional Redis/provider failure must not make core queue API unready unless configured mandatory.
  - **Acceptance criteria:**
    - Liveness survives dependency outage; readiness fails quickly and safely when queue mutations cannot be served; responses expose no secrets; startup/readiness detect incompatible schema.
  - **Validation:**
    - Run endpoint tests and staging fault injection for PostgreSQL, Redis, provider, and migration mismatch.
  - **Affected areas:**
    - Health endpoints; readiness checks/timeouts; container probe configuration; tests.

- [x] **OBS-003 — Instrument API, database, queue, worker, realtime, and notification metrics**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, QUEUE-006, RT-004, RT-005, REPORT-002, AUDIT-004, OBS-001
  - **Requirement references:** PRD §§13.4, 19; AGENTS §15; DESIGN §31
  - **Scope:**
    - Track request rate/latency/error, booking success/failure reasons, active tickets/counters, wait/service duration, no-show/cancellation, estimate accuracy, pool usage/wait, SSE connections/update delay, outbox depth/age, worker failures, and notification outcomes with bounded labels.
  - **Acceptance criteria:**
    - Metrics map to PRD success/guardrail measures; labels exclude PII/tokens/unbounded IDs; failure reasons are stable enums; histogram buckets support targets.
  - **Validation:**
    - Run instrumentation tests and scrape synthetic flows; inspect cardinality and forbidden labels.
  - **Affected areas:**
    - Metrics instrumentation and catalog; cardinality budget; tests for metric emission and label safety.

- [ ] **OBS-004 — Build operational and product-health dashboards**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs a monitoring provider (ARCH-005).
  - **Depends on:** OBS-003, ARCH-005
  - **Requirement references:** PRD goals/metrics, NFR 13.4; DESIGN §31
  - **Scope:**
    - Create dashboards for API/SLOs, PostgreSQL/pool, booking/capacity, active queues/counters, realtime, worker/outbox, notification, and backup status; separate operational telemetry from business reports.
  - **Acceptance criteria:**
    - On-call can identify service health, customer impact, and likely failing dependency; panels use the same metric definitions as catalog; environment/location filters are safe and bounded.
  - **Validation:**
    - Provision dashboards in staging and replay synthetic normal/failure traffic; review with operations.
  - **Affected areas:**
    - Versioned dashboard definitions; screenshots/usage notes; owner and refresh interval metadata.

- [ ] **OBS-005 — Define SLOs and actionable alerts**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `docs/runbooks/incidents.md` proposes signals and thresholds. No monitoring system evaluates them, and thresholds need real traffic.
  - **Depends on:** OBS-003, OBS-004
  - **Requirement references:** PRD p95/read, five-second delivery, 99.5% availability; AC-15; DESIGN §31
  - **Scope:**
    - Define indicators and windows for availability, read latency, booking/call errors, realtime delay, PostgreSQL, outbox age, failed backups, and notification degradation; route alerts with severity, runbook, owner, and suppression rules.
  - **Acceptance criteria:**
    - Alerts are symptom-based where possible, actionable, and tied to runbooks; thresholds account for expected volume; no alert contains PII; backup and migration failures are covered.
  - **Validation:**
    - Fire synthetic alerts in staging, verify route/acknowledgment/resolution, and record noise review.
  - **Affected areas:**
    - SLO document; alert rules; notification routing; test/silence procedure.

- [ ] **OBS-006 — Add error tracking and optional trace propagation safely**
  - **Workstream:** Infrastructure
  - **Priority:** Should
  - **Status:** Not Started
  - **Remaining:** Needs an error-tracking provider (ARCH-005). Logs and responses already share a request ID.
  - **Depends on:** SEC-006, OBS-001
  - **Requirement references:** DESIGN §31; AGENTS §15
  - **Scope:**
    - Capture unexpected errors centrally with redacted context and release/environment tags; propagate trace/correlation context without making distributed tracing a pilot blocker.
  - **Acceptance criteria:**
    - Unexpected failures correlate to request/release; payload scrubbing removes secrets/PII; expected domain errors do not flood tracking; provider outage does not affect queue correctness.
  - **Validation:**
    - Send synthetic errors containing sentinel secrets/PII and prove they are scrubbed; verify provider-outage behavior.
  - **Affected areas:**
    - Error-tracking adapter; scrubber rules; sampling configuration; verification tests.

- [ ] **OBS-007 — Prove observability during failure scenarios**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Worker delay, database outage, wrong schema version and dead letters are tested automatically. Detection by a live alert needs a monitoring provider.
  - **Depends on:** OBS-002, OBS-005
  - **Requirement references:** PRD AC-15; AGENTS §§15–17; DESIGN §§31, 33
  - **Scope:**
    - Exercise PostgreSQL outage, Redis outage, realtime disconnect, worker crash, provider failure, outbox backlog, failed backup, high latency/error, and clock skew; verify signal, alert, dashboard, and runbook alignment.
  - **Acceptance criteria:**
    - Every critical scenario is detected within its agreed threshold; readiness/degradation behavior matches design; responders can identify and mitigate from documented signals; no queue correctness fallback to cache/memory occurs.
  - **Validation:**
    - Execute a controlled staging game day and record actual timestamps/results; current draft claims no execution.
  - **Affected areas:**
    - Staging game-day script; evidence report; signal-to-runbook matrix; remediation backlog.

### Phase 21 — Testing and Quality

- [x] **TEST-002 — Establish test architecture, fixtures, and quality commands**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, DB-007
  - **Requirement references:** AGENTS §§16–17; DESIGN §37; PRD Definition of Done
  - **Scope:**
    - Define unit/integration/API/component/E2E/concurrency suites; use real PostgreSQL where locks/constraints matter; provide deterministic clocks/IDs, synthetic PII fixtures, test isolation, seed builders, and canonical CI commands.
  - **Acceptance criteria:**
    - Suites can run independently and together; tests do not rely on order or production data; PostgreSQL tests apply fresh migrations; failures retain useful sanitized artifacts.
  - **Validation:**
    - Run an empty/smoke test in every suite and a fresh-database migration test once implementation exists.
  - **Affected areas:**
    - Test directories/configuration; fixture builders; quality command reference; CI jobs.

- [x] **TEST-003 — Unit-test queue state transitions and policy boundaries**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, QUEUE-006, TEST-002
  - **Requirement references:** PRD §8/§10; AGENTS §§5–6, 16; DESIGN §9
  - **Scope:**
    - Test every allowed transition, recall self-transition, mandatory reasons, terminal rejection, expected-current-state conflicts, actor permissions, policy snapshots, and every forbidden edge.
  - **Acceptance criteria:**
    - Every status pair is classified; terminal states reject mutation; unresolved policy edges are disabled/config-driven rather than invented; events/audit requirements are asserted at application boundary.
  - **Validation:**
    - Run targeted queue-domain tests with race detector where applicable.
  - **Affected areas:**
    - Table-driven Go domain tests and transition coverage matrix.

- [x] **TEST-004 — Unit-test availability, duplicate, ordering, estimate, and timezone rules**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** LOC-001, SVC-001, SCHED-001, COUNTER-001, QUEUE-003, QUEUE-006, TEST-002
  - **Requirement references:** PRD §§10.1–10.5; AGENTS §§6, 16; DESIGN §§11–15, 29
  - **Scope:**
    - Cover schedules/exceptions, registration windows, configurable capacity release, same-service duplicates, approved cross-service policy, FIFO tie-breakers, checked-in eligibility, estimates/recalculation, IANA local date, midnight/year/DST boundaries.
  - **Acceptance criteria:**
    - Illustrative values are not hard-coded; server-local timezone cannot change results; advisory availability is distinguished from transactional booking; estimates are labeled/represented as estimates.
  - **Validation:**
    - Run focused unit suites under UTC and at least two configured IANA zones.
  - **Affected areas:**
    - Domain/service unit suites with injected clock and timezone fixtures.

- [x] **TEST-005 — Integration-test migrations, constraints, and rollback**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, TEST-002
  - **Requirement references:** AGENTS §§7, 16; DESIGN §§10, 36–37
  - **Scope:**
    - Apply all migrations to fresh PostgreSQL; verify PK/FK/check/unique/partial indexes, append-only audit controls, active counter-session uniqueness, active duplicate rule, sequence uniqueness, migration compatibility, transaction rollback, and documented irreversible migration handling.
  - **Acceptance criteria:**
    - Invalid state is rejected by database where designed; failed transactions leave no partial ticket/event/audit/outbox records; fresh and supported upgrade paths succeed.
  - **Validation:**
    - Run against the supported PostgreSQL version(s), not mocks or in-memory stores.
  - **Affected areas:**
    - PostgreSQL schema/integration suite; migration smoke script; schema assertions.

- [x] **TEST-006 — Concurrency-test final capacity and shared number allocation**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, QUEUE-006, TEST-005
  - **Requirement references:** PRD AC-2, AC-7; AGENTS required concurrency tests 1–2; DESIGN §37
  - **Scope:**
    - Synchronize many online/walk-in bookings for one service-day, including contention for the final capacity slot, duplicate identity, prefix change snapshot, retries, and transaction faults.
  - **Acceptance criteria:**
    - Exactly one final-slot request commits; no duplicate number occurs; online/walk-in use one monotonically increasing sequence; failed attempts do not expose false success; invariants hold across repeated runs.
  - **Validation:**
    - Run suite repeatedly under `go test -race` where meaningful and inspect database invariants after each run.
  - **Affected areas:**
    - PostgreSQL concurrency tests and deterministic barrier helpers.

- [x] **TEST-007 — Concurrency-test call-next, counter sessions, and transitions**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** COUNTER-002, STAFF-008, TEST-005
  - **Requirement references:** PRD AC-5, AC-6; AGENTS required concurrency test 3; DESIGN §§9, 13, 37
  - **Scope:**
    - Race simultaneous call-next, cancellation, session close, recall/skip/start/complete, and incompatible counters; test `SKIP LOCKED`, guarded updates, idempotent replay, and active-ticket/session constraints.
  - **Acceptance criteria:**
    - One ticket is claimed at most once; each successful caller gets a distinct eligible ticket; no ineligible/unchecked ticket is called; closing an owning session is rejected; event/audit/outbox records match commits.
  - **Validation:**
    - Run repeated high-contention suite and post-run invariant queries.
  - **Affected areas:**
    - PostgreSQL contention suite with synchronized staff actors.

- [x] **TEST-008 — Test idempotency and outbox delivery semantics**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** QUEUE-003, QUEUE-006, COUNTER-002, STAFF-008, RT-004, RT-005, TEST-005
  - **Requirement references:** PRD NFR 13.1; AGENTS §§7, 11–12; DESIGN §§18, 22
  - **Scope:**
    - Cover same-key replay, different-payload conflict, in-progress duplicate, commit/rollback, worker retry, duplicate event consumption, dead-letter policy, and provider/realtime independence.
  - **Acceptance criteria:**
    - One intent creates one committed resource/transition; replay returns original safe response; conflict uses stable error; duplicate delivery is harmless; provider failure never rolls back queue state.
  - **Validation:**
    - Run PostgreSQL integration tests with worker restarts and injected failure points.
  - **Affected areas:**
    - Integration/API tests for booking, check-in, call-next, completion, and notification dedupe.

- [x] **TEST-009 — API-test authentication, authorization, privacy, and contracts**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-010, SEC-002, SEC-006, TEST-002, DOC-002
  - **Requirement references:** PRD AC-9, AC-13, AC-14; AGENTS §16; DESIGN §§16–20, 37
  - **Scope:**
    - Test auth/CSRF, role/location/field scope, public capability isolation, masking, rate limits, validation, errors, pagination/filter/sort, request IDs, idempotency, and OpenAPI response conformance.
  - **Acceptance criteria:**
    - Every internal route has anonymous/forbidden/allowed cases; public outputs exclude forbidden fields; errors are stable and safe; implemented routes match OpenAPI.
  - **Validation:**
    - Run API suite against ephemeral full stack and archive sanitized contract diffs.
  - **Affected areas:**
    - API test matrix and OpenAPI conformance suite.

- [ ] **TEST-010 — Component-test customer, staff, admin, and display states**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Component tests cover shared hooks, the live client, the booking form, charts and voice. Most staff, administration and display states are covered only by browser tests.
  - **Depends on:** TEST-002
  - **Requirement references:** AGENTS §10; DESIGN §§25–27; PRD Definition of Done
  - **Scope:**
    - Test loading, empty, validation, success, safe error, unauthorized, forbidden, offline, stale realtime, retry/idempotency, and double-submit protection for each major interface.
  - **Acceptance criteria:**
    - Controls render from server capabilities; correctness-sensitive offline mutations are disabled; retries preserve intent/idempotency; each state gives a useful Indonesian next step.
  - **Validation:**
    - Run frontend unit/component tests and coverage report; review missing state matrix entries.
  - **Affected areas:**
    - Frontend component/integration suites and reusable network/state fixtures.

- [x] **TEST-011 — End-to-end test customer and staff primary journeys**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** TEST-006, TEST-007, TEST-009, TEST-010
  - **Requirement references:** PRD AC-1 through AC-7; AGENTS §16; DESIGN §37
  - **Scope:**
    - Cover guest booking through completion, invalid/closed/full/duplicate rejection, digital tracking, permitted on-site check-in, cancellation, staff login/session, call/recall/skip/start/complete, walk-in shared numbering, and safe timeout reconciliation.
  - **Acceptance criteria:**
    - Journeys assert authoritative state and audit/event side effects; no fixed sleeps for realtime; failures capture sanitized traces/screenshots; tests run on mobile and desktop profiles.
  - **Validation:**
    - Run against an isolated environment with real PostgreSQL and record actual pass/fail counts later.
  - **Affected areas:**
    - Playwright E2E suite and synthetic pilot seed.

- [x] **TEST-012 — End-to-end test admin, supervisor, reports, audit, and display**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** REPORT-002, AUDIT-004, PUBLIC-015, TEST-009, TEST-010
  - **Requirement references:** PRD AC-8 through AC-14; AGENTS §16; DESIGN §37
  - **Scope:**
    - Cover configuration, queue monitoring/intervention with reason, report definitions/filters/CSV, audit visibility/immutability, public display live privacy, and location-scope isolation.
  - **Acceptance criteria:**
    - Each AC has at least one positive and relevant negative scenario; intervention reason and audit are asserted; display never reveals fixture PII; CSV access/content is scoped.
  - **Validation:**
    - Run E2E suite in staging-like environment and retain sanitized artifacts.
  - **Affected areas:**
    - E2E suites and acceptance-criterion evidence mapping.

- [ ] **TEST-013 — Test restart, dependency-failure, and degradation behavior**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Worker delay, stream drain, database outage, retry of deliveries and offline recovery are tested. A restart of each container during use has no automated test.
  - **Depends on:** OBS-002, TEST-008
  - **Requirement references:** PRD AC-15 and risk mitigations; AGENTS §§15–17; DESIGN §33
  - **Scope:**
    - Inject PostgreSQL/Redis/provider/realtime failures, worker/API restarts, transaction faults, clock skew, and deployment drain; verify fail-closed queue mutations and documented fallback only for non-authoritative features.
  - **Acceptance criteria:**
    - No committed state is lost; no success precedes commit; pending outbox work resumes; clients reconcile; readiness and alerts react correctly; Redis/memory never become queue truth.
  - **Validation:**
    - Run automated fault scenarios and repeated staging experiments.
  - **Affected areas:**
    - Fault-injection harness; resilience suite; recovery assertions.

- [ ] **TEST-014 — Verify accessibility, responsiveness, and browser compatibility**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Chrome at 320 px and 1920 px passes reflow, naming, contrast and keyboard checks. Firefox, Safari, Edge, real phones and a screen reader have no recorded result.
  - **Depends on:** TEST-010, TEST-011, TEST-012
  - **Requirement references:** PRD NFR 13.3 and Definition of Done; AGENTS §10; DESIGN §27
  - **Scope:**
    - Test keyboard flow, visible focus, labels/errors, landmarks/headings, status without color, contrast, ARIA announcements, reduced motion, screen reader smoke, 320 px customer pages, desktop staff/admin, and agreed public-display browsers.
  - **Acceptance criteria:**
    - No critical accessibility violation on primary journeys; all core operations are keyboard usable; required viewport/browser matrix has recorded results and owned exceptions.
  - **Validation:**
    - Run automated scans plus manual keyboard and at least one screen-reader pass on staging.
  - **Affected areas:**
    - Automated axe suite; manual test checklist/evidence; browser/device matrix.

- [ ] **TEST-015 — Enforce quality gates and flaky-test policy**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** CI fails on every suite and none can be skipped silently. `main` has no branch protection or ruleset yet, and a flaky-test policy with owners is missing.
  - **Depends on:** SEC-008, TEST-002, TEST-014
  - **Requirement references:** AGENTS §§17, 19; PRD Definition of Done
  - **Scope:**
    - Gate format, lint, typecheck, unit, integration, API, frontend, E2E, concurrency, migration, OpenAPI, accessibility, security scans, and build; define retries/quarantine ownership without masking critical failures.
  - **Acceptance criteria:**
    - Critical suites cannot be skipped; quarantine requires owner/date and is forbidden for concurrency/security/acceptance blockers; branch/release protections reference stable required checks.
  - **Validation:**
    - Intentionally fail representative checks and verify merge/release blockage; run complete pipeline on release candidate.
  - **Affected areas:**
    - CI required-check policy; flaky-test register/template; coverage/quality report; artifact retention rules.

### Phase 22 — Performance and Scalability

- [ ] **PERF-001 — Approve workload model and performance test plan**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Blocked
  - **Remaining:** The owner must approve expected traffic. `make load` uses the PRD floor of 1,000 active tickets at one location until then.
  - **Depends on:** LOC-001, SVC-001, SCHED-001, COUNTER-001, ARCH-005
  - **Requirement references:** PRD NFR 13.1 and open question 11; DESIGN §38/§42
  - **Scope:**
    - Define normal/peak/burst profiles, data distribution, online/walk-in mix, active tickets, concurrent officers/displays, report ranges, network profiles, pass thresholds, warm-up, and test isolation.
  - **Acceptance criteria:**
    - Explicitly covers 1,000 active tickets/location/day, three-second customer load, read p95 <500 ms, update <5 s, and correctness under contention; does not claim unapproved scale.
  - **Validation:**
    - Product/operations/engineering review and sign-off of assumptions and thresholds.
  - **Affected areas:**
    - `docs/operations/performance-test-plan.md`; workload datasets; environment parity checklist.

- [x] **PERF-002 — Create realistic seed and load-test tooling**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, PERF-001, TEST-002
  - **Requirement references:** DESIGN §§37–38; AGENTS §16
  - **Scope:**
    - Generate privacy-safe synthetic locations/services/tickets/events with realistic status/time distribution; script booking, reads, call-next contention, SSE, and reports; separate setup from measured traffic.
  - **Acceptance criteria:**
    - Runs are repeatable, parameterized, and never use production PII; post-load checks detect duplicate numbers, over-capacity, or double claims; results include version/config profile.
  - **Validation:**
    - Execute a low-volume smoke load and verify invariants before full staging tests.
  - **Affected areas:**
    - Load scripts; seed generator; invariant checker; reproducible run command.

- [x] **PERF-003 — Benchmark and tune critical PostgreSQL queries and pools**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PERF-002, OBS-003
  - **Requirement references:** PRD read p95 and capacity target; DESIGN §§10, 38
  - **Scope:**
    - Measure public token/display reads, availability/capacity, queue selection, duplicate detection, counter sessions, outbox polling, report queries, and connection-pool wait using realistic distributions; inspect `EXPLAIN (ANALYZE, BUFFERS)`.
  - **Acceptance criteria:**
    - No correctness weakening; plans use intended indexes at target scale; pool sizing accounts for API/worker replicas and database limits; slow-query regressions are detectable.
  - **Validation:**
    - Run query benchmarks and migration/integration tests after tuning.
  - **Affected areas:**
    - Query-plan evidence; index/pool changes via migrations/config; before/after report.

- [ ] **PERF-004 — Load-test booking and call-next contention**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `make load` shows no duplicate number, excess booking or double call. An approved profile (PERF-001) is missing.
  - **Depends on:** PERF-002, PERF-003, TEST-006, TEST-007
  - **Requirement references:** PRD AC-2, AC-6, AC-7; NFR 13.1; DESIGN §38
  - **Scope:**
    - Exercise normal/burst booking, final-capacity contention, shared online/walk-in sequence, duplicate submissions, hot service-day sequence locks, and simultaneous call-next.
  - **Acceptance criteria:**
    - No duplicate number, over-capacity commit, or double claim; expected domain conflicts are separated from system errors; latency targets are evaluated against approved profile.
  - **Validation:**
    - Run repeated staging load and compare database invariants and telemetry; record actual results, not estimates.
  - **Affected areas:**
    - Load reports with latency/error/lock metrics and invariant results; bottleneck remediation tasks.

- [ ] **PERF-005 — Load-test public reads, reports, and realtime connections**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `make load` covers public reads, displays, streams and a report of 90,000 tickets. An approved profile and a reconnect storm are missing.
  - **Depends on:** PERF-002, PERF-003, PUBLIC-011, OBS-003
  - **Requirement references:** PRD NFR 13.1, AC-8; DESIGN §§21, 38
  - **Scope:**
    - Test customer/display reads, reconnect storms, sustained SSE, update delay, polling fallback, dashboard/report filters, and CSV behavior; identify when async export/read replica would be justified without adding it preemptively.
  - **Acceptance criteria:**
    - Update target is measured end to end; reconnect does not corrupt state or overload PostgreSQL beyond agreed limits; read p95 is evaluated; pagination remains bounded; no PII leaks in telemetry.
  - **Validation:**
    - Run approved staging profiles and capture p50/p95/p99, error rates, resources, and update-delay distributions.
  - **Affected areas:**
    - Realtime/read/report load results; connection/memory profiles; scaling recommendation.

- [ ] **PERF-006 — Verify customer web performance under mobile conditions**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `speed.spec.ts` keeps the customer pages under three seconds in Chrome on a simulated slow phone: start 0.98 s, services 2.03 s, form 2.02 s, ticket 2.23 s, display 0.92 s, each the slowest of four runs. The test also passes in CI. The owner must approve that profile (PERF-001), and no real phone was measured.
  - **Depends on:** TEST-011
  - **Requirement references:** PRD NFR main pages <3 seconds; mobile 320 px; DESIGN §38
  - **Scope:**
    - Measure primary customer pages on agreed normal-mobile network/device profile; optimize bundle, fonts/images, rendering, cache headers, and request waterfalls without caching correctness-sensitive availability as authoritative.
  - **Acceptance criteria:**
    - Agreed main pages meet the three-second interpretation defined in `PERF-001`; regressions breach CI budget; estimate/availability freshness is not misrepresented.
  - **Validation:**
    - Run multiple cold/warm measurements from controlled profile and record median/p95 evidence.
  - **Affected areas:**
    - Lighthouse/WebPageTest profile; bundle report; performance budgets and CI check.

- [ ] **PERF-007 — Publish capacity limits and scaling/runbook decisions**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs PERF-001 and a production topology. Local measurements are in `docs/architecture/as-built.md`.
  - **Depends on:** PERF-003, PERF-006, OBS-004
  - **Requirement references:** PRD NFR 13.1; DESIGN §38
  - **Scope:**
    - Summarize proven capacity, bottlenecks, safe replica/pool/worker/SSE scaling, report limits, cache policy, and retest triggers. Create follow-ups for anything below target.
  - **Acceptance criteria:**
    - Claims are bounded to tested topology/workload; queue correctness invariants remain non-negotiable; each limit maps to a metric/alert and owner.
  - **Validation:**
    - Review report against raw load artifacts and reproduce one representative run.
  - **Affected areas:**
    - Capacity report; scaling runbook; approved operating limits; performance regression baseline.

### Phase 23 — Deployment and Operations

- [ ] **DEPLOY-001 — Build immutable artifacts and least-privilege runtime identities**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Images are minimal, run without root or write access, and use roles that cannot change the schema or history. Release tags, a registry and an image scan are missing.
  - **Depends on:** SETUP-008, SEC-008, ARCH-005
  - **Requirement references:** DESIGN §§28, 34; AGENTS §§8–9
  - **Scope:**
    - Build versioned Go API/worker and Next.js images, non-root runtime, minimal base images, health metadata, reproducible dependencies, SBOM/signing as supported, and separate migration/API/worker/reporting database roles.
  - **Acceptance criteria:**
    - Artifacts are immutable and release-addressable; no build secret is embedded; runtime cannot alter schema or audit history beyond required inserts; scanners meet gate.
  - **Validation:**
    - Build twice, inspect images/SBOM, run as non-root, test role grants, and scan artifacts.
  - **Affected areas:**
    - Container definitions; build pipeline; registry publishing; role/grant migrations; artifact provenance.

- [ ] **DEPLOY-002 — Provision isolated development, staging, and production environments**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs ARCH-005.
  - **Depends on:** SEC-005, OBS-002, DEPLOY-001, ARCH-005
  - **Requirement references:** PRD NFR 13.2/13.4; DESIGN §34
  - **Scope:**
    - Version infrastructure/config for separate databases, domains, secrets, credentials, notification configuration, network access, TLS, probes, and environment labels. Production data must never seed lower environments.
  - **Acceptance criteria:**
    - Environments are isolated; mandatory config fails startup/readiness when absent; secrets are managed and rotated; TLS and probes work; access is least privilege and auditable.
  - **Validation:**
    - Plan/apply in non-production, deploy staging, test isolation/TLS/probes/startup failures, and peer-review IaC.
  - **Affected areas:**
    - `deploy/` IaC/manifests; environment inventory; access policy; staging deployment.

- [ ] **DEPLOY-003 — Automate backward-compatible migrations and deployments**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs ARCH-005. Local migrations run before the processes start and a failure stops the start.
  - **Depends on:** TEST-005, DEPLOY-001, DEPLOY-002, ARCH-005
  - **Requirement references:** AGENTS §§9, 18; DESIGN §§34, 36
  - **Scope:**
    - Pipeline order: verify backup, apply reviewed compatible migration, roll worker/API, roll frontend, smoke checks; use expand-contract, lock timeouts, drain, SSE reconnect, and schema-compatible rollback/forward-fix rules.
  - **Acceptance criteria:**
    - Failed migration/health check halts rollout; old/new versions remain compatible during rolling deploy; irreversible migration has recovery note; no untracked manual schema change is permitted.
  - **Validation:**
    - Rehearse upgrade, application rollback, failed migration, and forward fix in staging with active synthetic queues.
  - **Affected areas:**
    - Deployment workflow; migration job; pre/post checks; rollback/forward-fix runbook.

- [ ] **DEPLOY-004 — Automate encrypted backups and prove restoration**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `make drill` restores a dump into a separate database, repeats the deletions and compares the content. Encryption of the dump, a schedule, remote storage and failure alerts need a provider.
  - **Depends on:** SEC-007, DEPLOY-002, ARCH-005
  - **Requirement references:** PRD NFR 13.1, AC-15; AGENTS §15; DESIGN §34
  - **Scope:**
    - Configure automatic encrypted backups, retention/access controls, success monitoring, restoration into isolated environment, integrity/application checks, and approved RPO/RTO/minimum-recovery definitions.
  - **Acceptance criteria:**
    - Backup failure alerts; restore uses least privilege and isolated network; recovered schema/data pass integrity and synthetic pilot checks; PII expiry propagates per approved policy.
  - **Validation:**
    - Perform and timestamp a real staging backup restore; record duration, recovered point, integrity checks, and cleanup. No restore has been performed at draft time.
  - **Affected areas:**
    - Backup configuration; restore automation/runbook; retention mapping; restore evidence template.

- [ ] **DEPLOY-005 — Write incident, outage, and manual-fallback runbooks**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Runbooks cover incidents and the manual fallback. Escalation contacts and the owner of communication are not named.
  - **Depends on:** OBS-004, OBS-005, DEPLOY-002, ARCH-005
  - **Requirement references:** PRD risk table and AC-15; DESIGN §33
  - **Scope:**
    - Cover PostgreSQL, Redis, realtime, worker/outbox, provider, public-display, location internet, backup, high latency, security incident, clock skew, and deployment failure. Full offline queue processing remains out of scope.
  - **Acceptance criteria:**
    - Each alert links to diagnosis, customer impact, safe mitigation, recovery, validation, and escalation; fallback cannot create a second authoritative queue; communications ownership is explicit.
  - **Validation:**
    - Tabletop review and staging game day under `OBS-007`.
  - **Affected areas:**
    - Versioned runbooks; escalation/contact matrix; manual fallback procedure; incident template.

- [ ] **DEPLOY-006 — Define secrets, access, and production change management**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs ARCH-005.
  - **Depends on:** SEC-001, DEPLOY-002, ARCH-005
  - **Requirement references:** PRD NFR 13.2; AGENTS §§13, 18; DESIGN §§28, 35
  - **Scope:**
    - Inventory secrets, rotation/revocation, break-glass access, least-privilege production roles, approval/audit for changes, emergency migration capture, and employee offboarding.
  - **Acceptance criteria:**
    - No shared standing admin credentials; access is attributable and reviewed; secret values never enter repo/logs/tickets; emergency access and changes are audited and revoked.
  - **Validation:**
    - Exercise one non-production rotation and break-glass grant/revoke; review access logs.
  - **Affected areas:**
    - Access-control policy; secret inventory without values; rotation calendar/runbook; production-change template.

- [ ] **DEPLOY-007 — Establish maintenance, data-job, and lifecycle operations**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Retention, dead letters and maintenance commands exist and are audited. Named owners and a maintenance calendar are missing.
  - **Depends on:** SEC-007, OBS-003, DEPLOY-002, ARCH-005
  - **Requirement references:** DESIGN §§22, 32, 34–36; AGENTS §15
  - **Scope:**
    - Operate outbox/idempotency/session cleanup, approved anonymization, report export expiry, database maintenance, certificate/domain renewal, dependency updates, and dead-letter handling with bounded/retryable jobs.
  - **Acceptance criteria:**
    - Cleanup cannot delete required audit/queue history without approved retention; jobs are idempotent/observable; dead letters have owner and safe replay; maintenance does not silently alter queue policy.
  - **Validation:**
    - Run jobs against synthetic staging data with interruption/retry and verify retention boundaries.
  - **Affected areas:**
    - Scheduled jobs; operational calendar; dead-letter/replay procedure; lifecycle dashboards/alerts.

- [ ] **DEPLOY-008 — Complete staging operational-readiness rehearsal**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Not Started
  - **Remaining:** Needs a staging environment.
  - **Depends on:** PERF-007, SEC-009, OBS-007, DEPLOY-003, DEPLOY-007, ARCH-005
  - **Requirement references:** PRD AC-15; AGENTS Definition of Done; DESIGN §34
  - **Scope:**
    - Rehearse deployment, migration, rollback/forward fix, active-queue drain, restore, alert response, provider/Redis degradation, location outage communications, and access escalation using synthetic data.
  - **Acceptance criteria:**
    - Minimum recovery, logging, monitoring, health checks, and backup restore have actual staging evidence; no unresolved critical/high operational finding remains.
  - **Validation:**
    - Execute the approved rehearsal; current repository has no environment, so status remains blocked.
  - **Affected areas:**
    - Rehearsal report; timestamps/evidence; unresolved action list with severity/owner/date.

- [x] **DEPLOY-009 — Create the production Go API Dockerfile**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-009, DEPLOY-001, ARCH-005
  - **Requirement references:** DESIGN §34; AGENTS §15, §17
  - **Scope:**
    - Build a pinned multi-stage non-root API image with UTC runtime, health metadata, graceful signals, an SBOM, and no build credentials.
  - **Acceptance criteria:**
    - The image starts under an unprivileged identity and contains no source secrets or package-manager caches.
  - **Validation:**
    - Build/scan the image, run health/readiness against local PostgreSQL, and stop it gracefully.
  - **Affected areas:**
    - `backend/Dockerfile.api`
    - `.dockerignore`
    - CI artifact jobs

- [x] **DEPLOY-010 — Create the production Next.js Dockerfile**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-010, DEPLOY-001, ARCH-005
  - **Requirement references:** DESIGN §34; AGENTS §10, §17
  - **Scope:**
    - Build a pinned non-root production Next.js image using the approved output mode, immutable assets, runtime-safe environment handling, and no development dependencies.
  - **Acceptance criteria:**
    - The image serves production routes and does not bake secrets into client bundles or image layers.
  - **Validation:**
    - Build/scan the image, inspect client bundles for secrets, and run customer/internal/display route smoke tests.
  - **Affected areas:**
    - `frontend/Dockerfile`
    - `frontend/.dockerignore`
    - Next.js runtime configuration

- [x] **DEPLOY-011 — Create the production worker image or process configuration**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-009, NOTIFY-003, DEPLOY-001, ARCH-005
  - **Requirement references:** DESIGN §22–§23, §34; AGENTS §15, §17
  - **Scope:**
    - Package the Go worker as a distinct non-root process with bounded concurrency, graceful claim shutdown, readiness semantics, and provider/Redis degradation settings.
  - **Acceptance criteria:**
    - Termination leaves claimed events/jobs retryable and never marks unfinished work published.
    - The artifact shares application/domain code without creating a microservice boundary.
  - **Validation:**
    - Build/scan the artifact and run worker restart, in-flight claim, provider, Redis, and PostgreSQL outage tests.
  - **Affected areas:**
    - `backend/Dockerfile.worker`
    - `backend/cmd/worker`
    - deployment process definitions

- [x] **DEPLOY-012 — Complete local Compose and reverse-proxy configuration**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DEPLOY-009, DEPLOY-010, DEPLOY-011, ARCH-005
  - **Requirement references:** PRD §21; DESIGN §34–§35; AGENTS §13, §15
  - **Scope:**
    - Wire frontend, API, worker, PostgreSQL, optional Redis, and reverse proxy with health dependencies, TLS-development support, rate-limit hooks, SSE-safe proxy settings, and environment templates.
  - **Acceptance criteria:**
    - A clean checkout starts without embedded secrets and optional Redis can be disabled without losing authoritative state.
    - Proxy routes, request IDs/IPs, SSE buffering/timeouts, HTTPS redirect behavior, and shutdown are documented.
  - **Validation:**
    - Start the stack, apply migrations, run customer/staff/realtime health smoke checks, disable Redis, then remove resources cleanly.
  - **Affected areas:**
    - `compose.yaml`
    - `deploy/proxy`
    - `.env.example`
    - local setup documentation

### Phase 24 — Documentation

- [x] **DOC-004 — Replace bootstrap README with verified developer quick start**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-008, TEST-015, DEPLOY-002
  - **Requirement references:** AGENTS §§17–19; PRD Definition of Done
  - **Scope:**
    - Document prerequisites, local configuration, database startup/migrations/seeding, API/worker/frontend run commands, tests/lint/build, common failures, and links to authoritative docs without duplicating mutable policy.
  - **Acceptance criteria:**
    - A clean-machine reviewer can start the stack and run canonical checks using only documented commands; all commands are verified against current manifests.
  - **Validation:**
    - Perform a clean-environment documentation test and record corrections/results.
  - **Affected areas:**
    - `README.md`; example environment file with no secrets; troubleshooting links.

- [x] **DOC-005 — Finalize OpenAPI and contract-change workflow**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** PUBLIC-009, TEST-009
  - **Requirement references:** PRD §15; AGENTS §11; DESIGN §§16–17
  - **Scope:**
    - Document routes, auth/public capability, DTOs, errors, idempotency, pagination/filtering, rate limits, SSE, examples, and compatibility/deprecation policy; resolve `/queues` versus PRD `/queue-tickets` naming via approved contract decision.
  - **Acceptance criteria:**
    - Every implemented endpoint is represented and conformant; examples contain synthetic data; breaking change requires approval/version/migration; clients and tests derive/check against the same contract.
  - **Validation:**
    - Run OpenAPI lint, breaking-change check, and conformance suite.
  - **Affected areas:**
    - `api/openapi.yaml`; generated/checked client types; API changelog/process.

- [x] **DOC-006 — Record approved architecture and policy decisions**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** None
  - **Requirement references:** AGENTS §§2, 18; DESIGN §§39, 42
  - **Scope:**
    - Create ADRs for HTTP/SQL/migration/logger/UUID choices, Next routing/libraries, SSE vs WebSocket, session topology, Redis launch use, provider topology, organization scope, check-in/lateness/no-show/priority/capacity/recovery/notification/voice/retention policies.
  - **Acceptance criteria:**
    - No unresolved choice is presented as settled; approved decisions link to changed code/config/tests/docs; PRD conflicts are escalated rather than silently overridden.
  - **Validation:**
    - Trace every blocker in the Open Questions Register to an ADR/policy approval or explicit release deferral.
  - **Affected areas:**
    - `docs/adr/`; decision index with status/owner/date/supersession links.

- [x] **DOC-007 — Document architecture, data model, and critical transactions as built**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-007, QUEUE-003, QUEUE-006, COUNTER-002, STAFF-008, RT-004, RT-005
  - **Requirement references:** AGENTS §§8, 18; DESIGN current draft status
  - **Scope:**
    - Update DESIGN diagrams/modules/schema/transactions/state machine/events/realtime/failure behavior to actual implementation; document migration compatibility and invariants.
  - **Acceptance criteria:**
    - Proposed paths/technologies are labeled actual only after implementation; queue number, capacity, call-next, idempotency, outbox, and timezone behavior match code/tests/migrations.
  - **Validation:**
    - Engineering review plus trace from each critical invariant to implementation and test.
  - **Affected areas:**
    - Updated `DESIGN.md` or approved split documents; schema/event diagrams; invariant index.

- [ ] **DOC-008 — Publish security, privacy, and data-handling documentation**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Threat model, data handling and the public privacy page exist. The legal text and the contact for customer requests need the owner.
  - **Depends on:** SEC-001, SEC-009, DOC-002
  - **Requirement references:** PRD NFR 13.2; AGENTS §§13–14; DESIGN §§28, 32
  - **Scope:**
    - Document security architecture, RBAC/location/field matrix, session/token handling, secure deployment, vulnerability reporting, PII inventory/purpose, consent, retention, anonymization, deletion/access procedures, exports, audit, and backups.
  - **Acceptance criteria:**
    - Documents contain no secret values; public notice matches actual collection/use; operational procedures have owners; unresolved legal text blocks release rather than receiving invented wording.
  - **Validation:**
    - Security/legal/product review and UI-to-policy field comparison.
  - **Affected areas:**
    - `docs/security/`; approved privacy notice/terms content source; staff data-handling guide.

- [ ] **DOC-009 — Publish operations and support handbook**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** Runbooks match the local tools. Support contacts and production recovery targets are missing.
  - **Depends on:** PERF-007, OBS-004, OBS-005, DEPLOY-003, DEPLOY-008
  - **Requirement references:** PRD AC-15; AGENTS §15; DESIGN §§31, 33–36
  - **Scope:**
    - Consolidate topology, configuration, deploy/migrate/rollback, backup/restore, monitoring/alerts, capacity limits, incidents, manual fallback, routine jobs, access/secret rotation, and support escalation.
  - **Acceptance criteria:**
    - Commands and links match deployed tooling; every critical alert has a runbook; RPO/RTO/SLO/capacity claims cite actual evidence and approved definitions.
  - **Validation:**
    - Operator performs one staged procedure from the handbook without undocumented steps.
  - **Affected areas:**
    - `docs/operations/` index and linked runbooks; on-call quick reference.

- [x] **DOC-010 — Create Indonesian user and role guides**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** TEST-014
  - **Requirement references:** PRD roles/journeys/pages; MVP Indonesian UI; initial staff learnability metric
  - **Scope:**
    - Provide customer booking/ticket/check-in/cancel guidance; Officer counter/walk-in/search workflow; Supervisor monitoring/interventions; Admin configuration/users/reports/audit; display setup; explain estimates, privacy, offline limitations, and support.
  - **Acceptance criteria:**
    - Guides match current UI and permissions; do not promise appointments/offline mode/unapproved channels; intervention reasons and shared sequence are clear; training can target the 30-minute primary-dashboard goal.
  - **Validation:**
    - Usability/training dry run with representative users and documented corrections.
  - **Affected areas:**
    - Versioned Indonesian help/user guides with accessible screenshots using synthetic data; quick-reference training sheet.

- [ ] **DOC-011 — Prepare release notes, known issues, and evidence index**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** `docs/architecture/as-built.md` and Section 12 list evidence, assumptions and limits. Release notes need a release.
  - **Depends on:** None
  - **Requirement references:** AGENTS Definition of Done; PRD MVP scope and exclusions
  - **Scope:**
    - Summarize shipped scope by Must/Should, explicitly deferred/out-of-scope features, migrations/config changes, known limitations, resolved security issues, support/rollback links, and evidence for each acceptance criterion.
  - **Acceptance criteria:**
    - No task or validation is claimed complete without artifact/result; Should/Could items are distinguishable; open policy/operational risk is visible to approvers.
  - **Validation:**
    - Cross-check against traceability tables, CI release candidate, UAT report, and blocker register.
  - **Affected areas:**
    - Release notes draft; known-issues register; evidence index.

- [x] **DOC-012 — Document backend, frontend, and environment setup**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** SETUP-009, SETUP-010
  - **Requirement references:** AGENTS §17, §19; DESIGN §6, §35, §41
  - **Scope:**
    - Document version prerequisites, dependency installation, environment variables, secret handling, local startup, formatter/linter/type/build commands, and common setup failures.
  - **Acceptance criteria:**
    - A new engineer can start both applications from a clean checkout using only documented commands and safe example configuration.
  - **Validation:**
    - Follow the guide in a clean environment and record corrections before completion.
  - **Affected areas:**
    - `docs/backend-setup.md`
    - `docs/frontend-setup.md`
    - `.env.example`

- [x] **DOC-013 — Document migrations, seed data, and database recovery**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** DB-009, DEPLOY-004
  - **Requirement references:** AGENTS §9, §17; DESIGN §36
  - **Scope:**
    - Document migration creation/application, expand-contract rules, rollback/forward-fix, development seeds, test databases, backup, restore, and emergency schema-change capture.
  - **Acceptance criteria:**
    - Commands are verified and no procedure recommends manual untracked production edits.
  - **Validation:**
    - Execute fresh migration, seed, supported upgrade, backup, and isolated restore procedures from the guide.
  - **Affected areas:**
    - `docs/database.md`
    - migration templates
    - recovery runbooks

- [x] **DOC-014 — Document authentication, permissions, queue operations, realtime, and notifications**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** AUTH-007, RBAC-004, STAFF-018, RT-008, NOTIFY-009
  - **Requirement references:** PRD §12, §15; AGENTS §4–5, §11–12; DESIGN §9, §16, §19, §21–§23
  - **Scope:**
    - Publish session/CSRF behavior, capability matrix, canonical transition table, intent APIs, event envelopes, refetch/polling fallback, notification retries, and failure semantics.
  - **Acceptance criteria:**
    - Documentation matches OpenAPI/tests and exposes no secrets, credentials, or unsupported transitions.
  - **Validation:**
    - Run contract/link checks and review examples against API, domain, realtime, and worker tests.
  - **Affected areas:**
    - `docs/authentication.md`
    - `docs/permissions.md`
    - `docs/queue-state-machine.md`
    - `docs/realtime-events.md`
    - `docs/notifications.md`

- [x] **DOC-015 — Document testing, deployment, and troubleshooting procedures**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Completed
  - **Depends on:** TEST-015, DEPLOY-008, DEPLOY-012
  - **Requirement references:** AGENTS §16–§19; DESIGN §33–§38, §41
  - **Scope:**
    - Document each test suite, CI/deployment order, rollback limits, health/readiness diagnosis, common queue/realtime/worker failures, and support escalation.
  - **Acceptance criteria:**
    - Engineers can reproduce release validation and diagnose failures without bypassing transactions, authorization, or audit.
  - **Validation:**
    - Perform a documentation-driven staging rehearsal and incident tabletop and fix discovered gaps.
  - **Affected areas:**
    - `docs/testing.md`
    - `docs/deployment.md`
    - `docs/troubleshooting.md`
    - operating runbooks

### Phase 25 — Release Readiness

- [ ] **RELEASE-001 — Freeze pilot scope and release criteria**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** DOC-009
  - **Requirement references:** PRD MVP scope, Appendix A, AC-1–AC-15; AGENTS §§2–3, 18
  - **Scope:**
    - Confirm pilot locations/services, Must/approved Should scope, explicit exclusions, acceptance thresholds, owner for each gate, change-freeze rules, and waiver authority.
  - **Acceptance criteria:**
    - Every PRD Must and AC has an owner/evidence source; unresolved Must behavior cannot be silently deferred; post-MVP features remain excluded without approval.
  - **Validation:**
    - Product/engineering/operations/security approval recorded.
  - **Affected areas:**
    - Pilot scope statement; release-gate checklist; RACI; waiver template.

- [ ] **RELEASE-002 — Resolve release-blocking product and engineering decisions**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** In Progress
  - **Remaining:** The open interpretations are listed in `docs/architecture/as-built.md`. ADR-0006, ARCH-005 and those interpretations need the owner.
  - **Depends on:** DOC-009, RELEASE-001
  - **Requirement references:** PRD open questions; DESIGN §42; AGENTS §§2, 18
  - **Scope:**
    - Resolve check-in mechanism/window, lateness, recall/no-show/expiry, priority, booking horizon, capacity sharing, OTP/recovery, notification thresholds/channels, voice, retention, volume, provider/libraries, session topology, SSE, Redis, organization scope, outbox/idempotency retention, and dead-letter process; classify non-blocking deferrals.
  - **Acceptance criteria:**
    - No shipped transition/privacy/operational behavior relies on an undocumented assumption; all release blockers are closed or launch is explicitly stopped.
  - **Validation:**
    - Open-question register review with zero unresolved `Release blocker` entries before go/no-go.
  - **Affected areas:**
    - Decision register with approver/date/rationale/effective version; updated task/config/test links.

- [ ] **RELEASE-003 — Build and qualify an immutable release candidate**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** SEC-008, TEST-015, DEPLOY-003, RELEASE-001
  - **Requirement references:** AGENTS Definition of Done; DESIGN §34
  - **Scope:**
    - Cut one versioned commit/artifact set, lock manifests, generate SBOM/provenance, deploy unchanged candidate to staging, and prohibit untracked fixes after qualification begins.
  - **Acceptance criteria:**
    - All processes and frontend identify the same release; candidate is reproducible and immutable; any code/config change creates a new candidate and reruns affected gates.
  - **Validation:**
    - Verify commit/tag/digests, clean build, signatures if adopted, deployment identity, and required CI checks.
  - **Affected areas:**
    - Release tag/version; image digests; SBOM/provenance; staging deployment record.

- [ ] **RELEASE-004 — Execute full release-candidate quality and security gates**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** SEC-009, TEST-015, RELEASE-003
  - **Requirement references:** PRD AC-1–AC-14 and Definition of Done; AGENTS §§16–17
  - **Scope:**
    - Run all formatting/lint/type/build, unit, PostgreSQL integration, API, component, E2E, concurrency, migration, OpenAPI, accessibility/browser, security scan, and penetration/retest gates against the exact candidate.
  - **Acceptance criteria:**
    - No critical suite is skipped; no known critical/high issue remains; failures are fixed in a new candidate or explicitly block release; test evidence contains no real PII.
  - **Validation:**
    - Actual pipeline and review results required later. Current status cannot be inferred from docs.
  - **Affected areas:**
    - Signed/attributed test report with commands, versions, counts, failures, and artifact links; defect register.

- [ ] **RELEASE-005 — Execute performance, resilience, and recovery gates**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** PERF-007, OBS-007, DEPLOY-008, RELEASE-003
  - **Requirement references:** PRD NFR 13.1/13.4, AC-8, AC-15; DESIGN §§33–38
  - **Scope:**
    - Reconfirm page/read/realtime/capacity targets on candidate; run fault/restart/degradation scenarios; restore candidate backup; verify readiness, alerts, runbooks, migration, rollback/forward fix, and active-queue drain.
  - **Acceptance criteria:**
    - Targets meet approved definitions; queue invariants hold under load/failure; recovery evidence is current; no critical/high operational issue remains.
  - **Validation:**
    - Execute in staging and attach raw results/timestamps. None has been executed in the docs-only repository.
  - **Affected areas:**
    - Candidate-specific performance/resilience/restore report and remaining risk register.

- [ ] **RELEASE-006 — Conduct UAT and operational pilot simulation**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** DOC-010, RELEASE-004, RELEASE-005
  - **Requirement references:** PRD AC-1–AC-15, success metrics, Definition of Done
  - **Scope:**
    - Run scripted and exploratory pilot-day flows using synthetic data, including opening/closing, booking/walk-in, capacity, check-in, queue processing, interventions, report/audit, display, outage communication, and end-of-day handling.
  - **Acceptance criteria:**
    - Product owner/operational stakeholder approval is recorded; primary Officer workflow training is evaluated; no critical/high UAT defect remains; unresolved policy confusion blocks launch.
  - **Validation:**
    - Conduct observed UAT in staging; current draft claims no UAT.
  - **Affected areas:**
    - UAT plan/results; usability/training findings; stakeholder approvals; defects with severity.

- [ ] **RELEASE-007 — Verify production configuration and launch data**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** SEC-007, DEPLOY-002, RELEASE-002, RELEASE-003
  - **Requirement references:** PRD configuration AC-10; DESIGN §§29, 34–35
  - **Scope:**
    - Four-eyes review domains/TLS, secrets, database roles, timezone, locations, services, prefixes, counters, schedules/exceptions, capacity, check-in/recall/no-show policies, users/location grants, rate limits, notification/display flags, retention, and monitoring routes.
  - **Acceptance criteria:**
    - No secret values are copied into evidence; timezone/schedule/policy values match approved pilot decisions; least privilege and location scope are verified; synthetic smoke data is separable/removable.
  - **Validation:**
    - Dry-run validation against production configuration interfaces and startup checks, with four-eyes sign-off.
  - **Affected areas:**
    - Redacted production configuration checklist; approved seed/change records; rollback references.

- [ ] **RELEASE-008 — Prepare launch, rollback, support, and communications plan**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** DEPLOY-008, DOC-009, RELEASE-001
  - **Requirement references:** PRD risks/dependencies; DESIGN §§33–34
  - **Scope:**
    - Define launch window, freeze, roles, monitoring bridge, staged enablement, smoke checks, rollback/forward-fix criteria, customer/staff communications, support triage, location internet fallback, and post-launch observation.
  - **Acceptance criteria:**
    - Every step has owner/time/evidence; stopping conditions are objective; rollback respects schema compatibility; fallback never creates a competing offline queue; privacy incidents have escalation path.
  - **Validation:**
    - Tabletop the plan with all named roles and correct discovered gaps.
  - **Affected areas:**
    - Dated launch plan; contact/escalation sheet; communication templates; rollback decision tree.

- [ ] **RELEASE-009 — Hold formal go/no-go review**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** DOC-011, RELEASE-002, RELEASE-004, RELEASE-005, RELEASE-006, RELEASE-007, RELEASE-008
  - **Requirement references:** PRD pilot acceptance; AGENTS Definition of Done
  - **Scope:**
    - Review all requirement evidence, defects, policy decisions, security/privacy, performance, restore, operations, UAT, documentation, support readiness, and residual risks; record decision and conditions.
  - **Acceptance criteria:**
    - Any open critical/high, unresolved Must policy, failed restore, missing AC evidence, or absent accountable owner produces `No Go`; waivers are explicit, authorized, time-bounded, and never fabricate compliance.
  - **Validation:**
    - Formal review with product, engineering, security/privacy, QA, and operations representatives.
  - **Affected areas:**
    - Go/no-go minutes; signed gate checklist; accepted residual-risk register; launch authorization or stop decision.

- [ ] **RELEASE-010 — Run post-launch verification and pilot review**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** RELEASE-008, RELEASE-009
  - **Requirement references:** PRD goals/success metrics; AGENTS change management
  - **Scope:**
    - Verify smoke journeys, telemetry/alerts, queue invariants, display privacy, backup status, support volume, and initial metrics; schedule incident/defect triage and pilot retrospective without claiming target improvement before baseline data exists.
  - **Acceptance criteria:**
    - Critical smoke checks and telemetry are observed; anomalies have owner; success metrics distinguish baseline from target; emergency rollback criteria remain available.
  - **Validation:**
    - Execute only after an authorized launch and record real observations.
  - **Affected areas:**
    - Launch verification log; 24-hour/first-week review; incident/defect list; metric baseline and follow-up plan.

- [ ] **RELEASE-011 — Validate dependency installation from a clean checkout**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** SETUP-008
  - **Requirement references:** AGENTS §17, §19; DESIGN §41
  - **Scope:**
    - Install backend and frontend dependencies using locked manifests in a clean environment and verify no undeclared/manual prerequisite.
  - **Acceptance criteria:**
    - Install commands exit zero and lockfiles remain unchanged.
  - **Validation:**
    - Run the documented backend download and frontend frozen-lockfile install commands.
  - **Affected areas:**
    - backend/go.mod
    - backend/go.sum
    - frontend/package.json
    - frontend lockfile

- [ ] **RELEASE-012 — Validate formatting, linting, type checking, and compilation**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** RELEASE-011
  - **Requirement references:** AGENTS §17, §19; DESIGN §37, §41
  - **Scope:**
    - Run all canonical formatting checks, static analysis, frontend lint/type checks, Go compilation, and production frontend build.
  - **Acceptance criteria:**
    - Every command exits zero with no uncommitted generated changes.
  - **Validation:**
    - Run the exact root validation commands established in Phase 1.
  - **Affected areas:**
    - backend
    - frontend
    - CI workflows

- [ ] **RELEASE-013 — Validate unit, integration, API, end-to-end, and concurrency suites**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** RELEASE-012, TEST-015
  - **Requirement references:** PRD §18, §24; AGENTS §16–17; DESIGN §37
  - **Scope:**
    - Run every required automated suite against release-candidate artifacts and real PostgreSQL where correctness depends on locks/constraints.
  - **Acceptance criteria:**
    - All required suites pass with no quarantined critical test.
    - Evidence links results to the release version.
  - **Validation:**
    - Run unit, integration, API, E2E, and concurrency commands documented by TEST tasks.
  - **Affected areas:**
    - backend/test
    - frontend/tests
    - tests/e2e
    - release evidence

- [ ] **RELEASE-014 — Validate migrations from zero and supported upgrade paths**
  - **Workstream:** Database
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** RELEASE-013, DB-007
  - **Requirement references:** AGENTS §9, §17; DESIGN §36–37
  - **Scope:**
    - Apply release migrations to an empty database and supported prior schema, verify readiness compatibility, and exercise documented rollback/forward-fix behavior.
  - **Acceptance criteria:**
    - Schema checks, constraints, indexes, and migration compatibility pass.
    - No manual production edit is required.
  - **Validation:**
    - Run the migration-from-zero and upgrade validation commands against PostgreSQL.
  - **Affected areas:**
    - backend/migrations
    - backend/test/integration
    - release evidence

- [ ] **RELEASE-015 — Complete accessibility, browser, mobile, and staff-tablet verification**
  - **Workstream:** Quality
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** RELEASE-013, TEST-014
  - **Requirement references:** PRD §13.3, §16, §18; DESIGN §25–27, §37
  - **Scope:**
    - Verify primary customer, staff, admin, supervisor, and display journeys with keyboard, screen reader, target browsers, 320 px mobile, and staff tablet dimensions.
  - **Acceptance criteria:**
    - No critical WCAG 2.1 AA or supported-browser blocker remains.
    - Status is never conveyed by color alone.
  - **Validation:**
    - Run automated accessibility/browser matrix and record manual device checks.
  - **Affected areas:**
    - frontend
    - tests/e2e/accessibility
    - release evidence

- [ ] **RELEASE-016 — Verify backup restore and production smoke checks**
  - **Workstream:** Infrastructure
  - **Priority:** Must
  - **Status:** Not Started
  - **Depends on:** RELEASE-014, DEPLOY-008
  - **Requirement references:** PRD §18 AC-16, §21; DESIGN §34, §41
  - **Scope:**
    - Restore the release backup into isolation, deploy the candidate in production topology, and run health, readiness, migration, auth, booking, queue operation, realtime, and rollback smoke checks.
  - **Acceptance criteria:**
    - Restore is usable and timed; all smoke checks pass without exposing PII.
    - Rollback or forward-fix procedure is executable.
  - **Validation:**
    - Run documented restore, deployment, `/healthz`, `/readyz`, and production smoke commands.
  - **Affected areas:**
    - deploy
    - docs/runbooks
    - release evidence

## 7. Milestones

### Milestone 1 — Technical Foundation

- **Goal:** Applications run locally; migrations, authentication/RBAC foundations, CI, and canonical validation commands work.
- **Status:** In Progress; 35 of 38 tasks completed. Open: ARCH-005, SETUP-004, SETUP-008
- **Included task IDs:** ARCH-001, ARCH-002, ARCH-003, ARCH-004, DOC-001, DOC-002, DOC-003, ARCH-005, SETUP-001, SETUP-002, SETUP-003, SETUP-004, SETUP-005, SETUP-006, SETUP-007, SETUP-008, SETUP-009, SETUP-010, DB-001, DB-002, DB-003, DB-004, DB-005, DB-006, DB-007, DB-008, DB-009, RBAC-001, AUTH-001, AUTH-002, AUTH-003, RBAC-002, RBAC-003, AUTH-004, AUTH-005, AUTH-006, AUTH-007, RBAC-004
- **Entry criteria:** `PRD.md`, `AGENTS.md`, and `DESIGN.md` are reviewed; ARCH-001 and ARCH-002 can be decided; local development prerequisites are available.
- **Exit criteria:** All included Must tasks are `Completed`; clean backend/frontend builds and base tests pass; migrations apply from zero; login and location-scoped authorization foundations are verified in CI.
- **Main risks:** Unresolved toolchain/session choices, excessive bootstrap dependencies, incorrect migration grants, and treating documentation as implementation.

### Milestone 2 — Customer Booking MVP

- **Goal:** Active locations/services expose timezone-correct availability; customers can safely book and retrieve secure digital tickets.
- **Status:** In Progress; 22 of 23 tasks completed. Open: PUBLIC-008
- **Included task IDs:** LOC-001, SVC-001, COUNTER-001, SCHED-001, API-001, ADMIN-001, SCHED-002, SVC-002, API-002, PUBLIC-001, TEST-001, QUEUE-001, QUEUE-002, QUEUE-003, QUEUE-004, STAFF-001, PUBLIC-002, PUBLIC-003, PUBLIC-004, PUBLIC-005, PUBLIC-006, PUBLIC-007, PUBLIC-008
- **Entry criteria:** Milestone 1 exits; required booking/capacity decisions in DOC-001 are approved.
- **Exit criteria:** Availability, final-slot protection, duplicate prevention, idempotent booking, shared online/walk-in numbering, public token privacy, and customer ticket UI pass unit, PostgreSQL, API, frontend, and concurrency checks.
- **Main risks:** Final capacity races, mutable prefix/timezone mistakes, duplicate identity policy, public-token exposure, and unresolved capacity sharing.

### Milestone 3 — Queue Operations

- **Goal:** Customers can check in and cancel; staff can open counters and execute every approved lifecycle operation safely.
- **Status:** Completed
- **Included task IDs:** QUEUE-005, QUEUE-006, COUNTER-002, QUEUE-017, CHECKIN-001, CHECKIN-002, CHECKIN-003, CHECKIN-004, CHECKIN-005, CHECKIN-006, QUEUE-007, QUEUE-008, QUEUE-009, QUEUE-010, QUEUE-011, CHECKIN-007, STAFF-002, STAFF-003, STAFF-004, STAFF-005, STAFF-006, STAFF-007, STAFF-008, STAFF-009, STAFF-010, STAFF-011, STAFF-012, STAFF-013, STAFF-014, STAFF-015, STAFF-016, STAFF-017, STAFF-018, QUEUE-012, QUEUE-013, QUEUE-014, QUEUE-015, QUEUE-016
- **Entry criteria:** Milestone 2 exits; check-in, lateness, recall, skip, no-show/expiry, priority, and cancellation policies are approved where they affect behavior.
- **Exit criteria:** Canonical transitions reject invalid states; counter sessions cannot overlap; call-next cannot double-claim; check-in/cancellation are idempotent; staff actions and estimates reconcile after uncertainty.
- **Main risks:** Unsupported pseudo-statuses, concurrent claim/cancel races, counter ownership drift, fairness errors, and silent policy invention.

### Milestone 4 — Realtime and Notifications

- **Goal:** Committed queue changes reach clients through realtime hints with polling fallback, and notification delivery is asynchronous and failure-tolerant.
- **Status:** In Progress; 16 of 18 tasks completed. Open: RT-007, NOTIFY-010
- **Included task IDs:** RT-001, RT-002, RT-003, RT-004, RT-005, RT-006, RT-007, RT-008, NOTIFY-001, NOTIFY-002, NOTIFY-003, NOTIFY-004, NOTIFY-005, NOTIFY-006, NOTIFY-007, NOTIFY-008, NOTIFY-009, NOTIFY-010
- **Entry criteria:** Milestone 3 exits; ARCH-004 approves the transport; event schemas and outbox rows are available.
- **Exit criteria:** SSE/replay/reconnect/refetch tests pass; outbox processing is restart-safe and idempotent; browser notifications follow consent; provider failure never corrupts queue state.
- **Main risks:** Event loss/duplication, stale client state, Redis becoming accidental truth, worker backlog, and privacy leaks in payloads.

### Milestone 5 — Supervisor and Administration

- **Goal:** Supervisors monitor and perform approved interventions; administrators manage operational configuration; reports, audit logs, and public displays are available.
- **Status:** In Progress; 34 of 35 tasks completed. Open: SUP-004
- **Included task IDs:** SUP-001, SUP-002, SUP-003, SUP-004, SUP-005, SUP-006, SUP-007, SUP-008, ADMIN-002, ADMIN-003, ADMIN-004, ADMIN-005, ADMIN-006, ADMIN-007, REPORT-001, REPORT-002, REPORT-003, REPORT-004, REPORT-005, REPORT-006, REPORT-007, AUDIT-001, AUDIT-002, AUDIT-003, AUDIT-004, AUDIT-005, AUDIT-006, AUDIT-007, PUBLIC-009, PUBLIC-010, PUBLIC-011, PUBLIC-012, PUBLIC-013, PUBLIC-014, PUBLIC-015
- **Entry criteria:** Milestone 4 exits; intervention and retention policies required by included tasks are approved.
- **Exit criteria:** Role/location scope, mandatory reasons, same-transaction audit, admin validation, report semantics, CSV controls, and public-display privacy are verified end to end.
- **Main risks:** Privilege escalation, unaudited intervention, destructive configuration edits, report metric ambiguity, slow queries, and public PII exposure.

### Milestone 6 — Production Readiness

- **Goal:** Security, observability, testing, performance, deployment, backup, documentation, and release approval are complete.
- **Status:** In Progress; 34 of 77 tasks completed. Open: SEC-007, SEC-008, SEC-009, OBS-004, OBS-005, OBS-006, OBS-007, TEST-010, TEST-013, TEST-014, TEST-015, PERF-001 and others
- **Included task IDs:** SEC-001, SEC-002, SEC-003, SEC-004, SEC-005, SEC-006, SEC-007, SEC-008, SEC-009, OBS-001, OBS-002, OBS-003, OBS-004, OBS-005, OBS-006, OBS-007, TEST-002, TEST-003, TEST-004, TEST-005, TEST-006, TEST-007, TEST-008, TEST-009, TEST-010, TEST-011, TEST-012, TEST-013, TEST-014, TEST-015, PERF-001, PERF-002, PERF-003, PERF-004, PERF-005, PERF-006, PERF-007, DEPLOY-001, DEPLOY-002, DEPLOY-003, DEPLOY-004, DEPLOY-005, DEPLOY-006, DEPLOY-007, DEPLOY-008, DEPLOY-009, DEPLOY-010, DEPLOY-011, DEPLOY-012, DOC-004, DOC-005, DOC-006, DOC-007, DOC-008, DOC-009, DOC-010, DOC-011, DOC-012, DOC-013, DOC-014, DOC-015, RELEASE-001, RELEASE-002, RELEASE-003, RELEASE-004, RELEASE-005, RELEASE-006, RELEASE-007, RELEASE-008, RELEASE-009, RELEASE-010, RELEASE-011, RELEASE-012, RELEASE-013, RELEASE-014, RELEASE-015, RELEASE-016
- **Entry criteria:** Milestones 1–5 exit; deployment/traffic/retention decisions and pilot environment are available.
- **Exit criteria:** All Must tasks are `Completed`; full release validation succeeds against immutable artifacts; security/accessibility/performance reviews pass; staging restore and production smoke rehearsal pass; known critical/high issues are zero; formal go/no-go approval is recorded.
- **Main risks:** Unknown peak load, untested restore, incomplete log redaction, provider/environment drift, migration rollback limits, and inadequate operational ownership.


## 8. Requirement Traceability

| Requirement | Source | Related Tasks | Status |
|---|---|---|---|
| Guest online queue booking without account | PRD FR-CUS-02; AC-1; Appendix A Must | QUEUE-001–QUEUE-004, PUBLIC-002 | Completed |
| Browse active locations, services, dates, capacity, and estimates | PRD FR-CUS-01; AC-2 | LOC-001, SVC-001–SVC-002, SCHED-001–SCHED-002, API-001–API-002, PUBLIC-001 | Completed |
| Unique queue numbers and shared online/walk-in sequence | PRD BR §10.2; FR-OFF-07; AC-7 | DB-004, DB-006, QUEUE-002, STAFF-001, TEST-006 | Completed |
| Capacity, closure, validation, and duplicate rejection | PRD §10.3; AC-2 | SVC-002, SCHED-002, QUEUE-002–QUEUE-004, TEST-001, TEST-006 | Completed |
| Secure digital ticket and public retrieval | PRD FR-CUS-03–04; AC-3; Appendix A Must | PUBLIC-003–PUBLIC-008, SEC-004 | In Progress (PUBLIC-008) |
| On-site customer check-in | PRD FR-CUS-05; AC-4; Appendix A Must | CHECKIN-001–CHECKIN-007 | Completed |
| Eligible customer cancellation | PRD FR-CUS-06 | QUEUE-007–QUEUE-011 | Completed |
| Canonical queue state machine and terminal-state protection | PRD §10.2; AC-5 | QUEUE-005–QUEUE-006, QUEUE-017, CHECKIN-001, STAFF-004–STAFF-010, SUP-002 | Completed |
| Internal authentication and revocable sessions | PRD FR-OFF-01; AC-13 | AUTH-001–AUTH-007, ARCH-003, SEC-002 | Completed |
| Backend RBAC, location scope, and least privilege | PRD FR-OFF-01, FR-ADM-05; AC-13; Appendix A Must | RBAC-001–RBAC-004, SEC-003, TEST-009 | Completed |
| Exclusive counter sessions | PRD FR-OFF-02; AC-5 | DB-003, DB-006, COUNTER-002, STAFF-011 | Completed |
| Atomic staff call-next | PRD FR-OFF-03; AC-5–6 | STAFF-004, DB-006, TEST-007 | Completed |
| Recall, skip, start, complete, no-show, and restore | PRD FR-OFF-04–06, FR-ADM-07; AC-5, AC-11 | STAFF-005–STAFF-010, SUP-002–SUP-004 | In Progress (SUP-004) |
| Staff walk-in registration and ticket search | PRD FR-OFF-07–08; AC-7 | STAFF-001–STAFF-003, STAFF-009, STAFF-016 | Completed |
| Explainable waiting-time estimates | PRD §10.8; AC-3, AC-12 | QUEUE-012–QUEUE-016, OBS-003 | Completed |
| Realtime updates within five seconds with polling fallback | PRD FR-CUS-04; AC-8; Appendix A Must | ARCH-004, RT-001–RT-008, TEST-013 | In Progress (RT-007, TEST-013) |
| Asynchronous notifications that do not break booking | PRD §11; §20; Appendix A Should/Could | NOTIFY-001–NOTIFY-010 | In Progress (NOTIFY-010) |
| Supervisor monitoring and reasoned interventions | PRD FR-ADM-06–07; AC-11 | SUP-001–SUP-008 | In Progress (SUP-004) |
| Location, service, schedule, capacity, counter, user, and role administration | PRD FR-ADM-01–05; AC-10 | LOC-001, SVC-001, SCHED-001, COUNTER-001, RBAC-003, ADMIN-001–ADMIN-007 | Completed |
| Basic reports for volume, wait, duration, cancellation, and no-show | PRD FR-ADM-08; AC-12; Appendix A Must | REPORT-001–REPORT-007 | Completed |
| Immutable, scoped audit logging for significant actions | PRD AC-14; Appendix A Must | DB-005, QUEUE-006, AUDIT-001–AUDIT-007 | Completed |
| Privacy-safe current/recent public queue display | PRD FR-DSP-01–02; AC-8–9; Appendix A Must | PUBLIC-009–PUBLIC-015, SEC-003–SEC-004 | Completed |
| Responsive Indonesian UI and WCAG-oriented primary journeys | PRD §13.3, §16, §24 | SETUP-010, PUBLIC-001–PUBLIC-015, STAFF-011–STAFF-017, ADMIN-002–ADMIN-007, TEST-010, TEST-014 | In Progress (PUBLIC-008, TEST-010, TEST-014) |
| Security, rate limiting, masking, and secret protection | PRD §13.2; AC-9, AC-13 | AUTH-004, SEC-001–SEC-009 | In Progress (SEC-007, SEC-008, SEC-009) |
| Structured logs, metrics, health, readiness, and alerts | PRD §13.4; AC-15 | SETUP-006, OBS-001–OBS-007 | In Progress (OBS-004, OBS-005, OBS-006, OBS-007) |
| Backups, restore, staging recovery, and operational runbooks | PRD §21; AC-15 | ARCH-005, DEPLOY-004–DEPLOY-012, RELEASE-016 | In Progress (ARCH-005, DEPLOY-004, DEPLOY-005, DEPLOY-006, DEPLOY-007, DEPLOY-008 and others) |
| Required unit, PostgreSQL, API, E2E, and concurrency coverage | PRD §24; AC-1–15 | SETUP-007–SETUP-008, TEST-001–TEST-015, RELEASE-013 | In Progress (SETUP-008, TEST-010, TEST-013, TEST-014, TEST-015, RELEASE-013) |
| Performance and scalability targets | PRD §13.1; DESIGN §38 | PERF-001–PERF-007, OBS-003–OBS-005 | In Progress (PERF-001, PERF-004, PERF-005, PERF-006, PERF-007, OBS-004 and others) |
| Production release approval against PRD acceptance criteria | PRD §18, §24 | RELEASE-001–RELEASE-016 | In Progress (RELEASE-001, RELEASE-002, RELEASE-003, RELEASE-004, RELEASE-005, RELEASE-006 and others) |

## 9. Definition of Ready

A task is ready when:

- Requirements are clear and traceable to `PRD.md`, `AGENTS.md`, or an approved `DESIGN.md` decision.
- All dependency tasks are `Completed`.
- Required API, event, or database contracts are available.
- Acceptance criteria are objective and testable.
- Product and technical decisions needed by the task are resolved and recorded.
- Test data, environments, credentials, and provider mocks needed for validation are available.
- No unresolved blocker prevents a coherent implementation.

## 10. Definition of Done

A task can be marked `Completed` only when:

- The implementation matches `PRD.md`, `AGENTS.md`, and approved `DESIGN.md` decisions.
- Code follows repository conventions and module dependency rules.
- Required migrations are included and validated.
- Relevant authentication, authorization, location scope, and data masking are enforced.
- Input validation and consistent error handling are implemented.
- Audit logging is included for sensitive actions.
- Relevant unit, integration, API, frontend, end-to-end, and concurrency tests pass.
- Formatting, linting, type checking, and compilation/build pass.
- Loading, empty, error, offline/disconnected, and retry states are handled where applicable.
- OpenAPI, operating, and user-facing documentation is updated.
- Actual validation commands and results are recorded.
- No known critical or high-severity issue remains in the task scope.

## 11. Blockers and External Dependencies

| Blocker or external dependency | Affected task IDs | Required decision | Temporary mock or fallback strategy |
|---|---|---|---|
| Tenant/organization model | ARCH-001, DB-002, RBAC-002, LOC-001 | Confirm single-organization MVP deployment; SaaS multi-tenancy is post-MVP. | Preserve organization keys in schema while deploying one approved organization. |
| Expected peak traffic and operational volumes | PERF-001–PERF-007, ARCH-005 | Provide request rates, locations/services/counters, staff concurrency, ticket volume, and SSE connections. | Test at least the PRD baseline of 1,000 active tickets/location/day; do not claim capacity beyond evidence. |
| Deployment, managed database, backup, secret, and observability providers | ARCH-005, DEPLOY-001–DEPLOY-012, OBS-004–OBS-006, RELEASE-016 | Operations must approve providers, regions, ownership, recovery objectives, and budget. | Use local Compose and provider-neutral interfaces; production deployment remains blocked. |

## 12. Current Validation Status

### Run of 2026-12-26

| Command | Result | Notes |
|---|---|---|
| `make check` (Go, frontend and document checks) | Pass | Runs the next three rows |
| `make backend` | Pass | Format, vet, build and all Go tests with the race detector; integration and concurrency tests started their own PostgreSQL 18 |
| `make frontend` | Pass | Node.js 24.24.0 and pnpm 11.18.0: frozen install, lint, types, 82 component tests and production build |
| `make docs` | Pass | All validators. The production gate of ADR-0005 stays closed, as intended |
| `make up` and `make seed` | Pass | All five services healthy |
| `make e2e` | Pass | 21 of 21 browser tests in three consecutive runs against the final build, in Chrome only |
| `make load` | Pass | 1,000 active and 89,001 finished tickets; results in `docs/architecture/as-built.md` |
| `make drill` | Pass | Restore in 3 s with equal counts. Synthetic data on the same machine, so this is no proof of production recovery |
| `make dev` | Pass | 20 of 20 browser journeys against the development processes |
| `pnpm test:responsive` | Pass | 320 CSS pixels, keyboard entry point and document language |
| `make audit` | Pass | No known vulnerability in called Go code. pnpm reports two moderate advisories for `minimatch`, a development dependency (ADR-0006) |
| CI workflow on GitHub | Failed then fixed | Pull request 1. [First run](https://github.com/safrizalaji16/antrein/actions/runs/51842167284): all jobs passed except the dependency review, which GitHub refused. [Second run](https://github.com/safrizalaji16/antrein/actions/runs/51842931440): the dependency review passed, and the frontend job failed because two requests renewed the session twice when everything happened within one millisecond. `src/lib/auth/client.ts` now treats equal times as renewed, and a test with a frozen clock covers it. `make load` is not part of CI |
| Firefox, Safari, Edge, real phones, screen reader | Not Run | Not available on this machine (TEST-014) |

### Earlier runs during the bootstrap

These rows record the state of their time.

| Command | Result | Notes |
|---|---|---|
| `git status --short` | Passed | Rechecked for DOC-003. `README.md` is modified; `PRD.md`, `AGENTS.md`, `DESIGN.md`, `TASK.md`, `docs/`, and `scripts/` remain untracked. Existing source documents were preserved and no commit was created. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` | Passed | Executed before writing. Baseline hashes were recorded for source-preservation verification. |
| Hermes `execute_code` Python structural/dependency validator | Passed | Executed after backlog generation; verified task format, unique allowed IDs, dependency existence and acyclicity, statuses, priorities, phase/section coverage, critical terms, and summary counts. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` | Passed | Rechecked after ARCH-001; hashes still match the recorded baselines: PRD `612af4f…`, AGENTS `ce01a917…`, and DESIGN `b72c7f31…`. |
| `python3 scripts/validate-adr-0001.py` | Passed | Verified the accepted ARCH-001 decision contains every required backend tool, pinned version, architecture constraint, rejected alternative, source link, and ADR index entry. |
| `python3 -m py_compile scripts/validate-adr-0001.py` | Passed | The ADR validator compiled successfully. |
| `cd /tmp/antrein-arch-001-smoke && GOTOOLCHAIN=go1.26.5 go version && GOTOOLCHAIN=go1.26.5 gofmt -w toolchain_test.go && GOTOOLCHAIN=go1.26.5 go mod tidy && GOTOOLCHAIN=go1.26.5 go test ./...` | Passed | Go 1.26.5 was downloaded through the official toolchain mechanism; the pinned pgx, migrate, UUID, and testcontainers modules resolved and compiled together in an isolated smoke module. |
| Hermes `execute_code` ARCH-001 TASK structural validator (first run) | Failed | The ad hoc validator incorrectly compared a sparse status counter with an explicit zero-count `In Progress` key; it reported no repository-content defect. |
| Hermes `execute_code` ARCH-001 TASK structural validator (corrected run) | Passed | Verified 229 unique tasks, required fields, completed checkbox/status consistency, existing acyclic dependencies, status totals, and final summary counts. |
| `hermes send --to telegram --file /tmp/antrein-arch-001-telegram.txt --quiet` | Passed | ARCH-001 completion report was delivered through the configured Hermes Telegram target; no secret or recipient identifier was recorded. |
| `python3 scripts/validate-adr-0002.py` before ADR creation | Failed as expected | TDD RED check proved the validator rejected the missing ADR-0002 before the decision was written. |
| First isolated ARCH-002 pnpm frozen install | Failed and corrected | pnpm 11 rejected unreviewed `sharp`/resolver install scripts. ADR-0002 now requires a version-qualified `allowBuilds` entry only for the required `sharp@0.34.5` script and fails closed for newly introduced scripts. |
| Second isolated ARCH-002 dependency/peer check | Failed and corrected | `eslint-config-next` transitive plugins did not declare ESLint 10 support and TypeScript 7 exceeded the current `typescript-eslint` range. The matrix now uses TypeScript 6.0.3 plus direct ESLint-10-compatible Next.js, TypeScript, and Hooks plugins. |
| Third isolated ARCH-002 dependency install | Failed and corrected | `@eslint/js` does not share ESLint's 10.8.0 version; the latest published compatible package is pinned independently at 10.0.1. |
| Isolated Node.js 24.18.1 / pnpm 11.18.0 exact-version smoke project | Passed | A temporary App Router/Tailwind project completed frozen install, `pnpm peers check`, ESLint, strict TypeScript, one Vitest/Testing Library interaction test, Playwright version resolution, and a Next.js 16.2.12 production build. The temporary project was removed. |
| `python3 scripts/validate-adr-0002.py` | Passed | Verified every required frontend version, App Router and lockfile policy, browser minimum, source link, README link, and ADR index entry. |
| `python3 -m py_compile scripts/validate-adr-0001.py scripts/validate-adr-0002.py` | Passed | Both ADR validators compile successfully. |
| ARCH-002 validator negative fixture | Passed | The validator rejected an intentionally incomplete ADR with a specific missing-decision error. |
| Hermes `execute_code` ARCH-002 TASK structural validator | Passed | Verified 229 unique tasks, 2 Completed/223 Not Started/4 Blocked, completed checkbox/status consistency, existing acyclic dependencies, and final summary counts. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after ARCH-002 | Passed | Source hashes remain the recorded baselines: PRD `612af4f3…`, AGENTS `ce01a917…`, and DESIGN `b72c7f31…`. |
| `python3 scripts/validate-adr-0003.py` before ADR creation | Failed as expected | TDD RED check proved the validator rejected the missing ADR-0003 before the authentication decision was written. |
| ARCH-003 architecture/security review | Passed | Reviewed the selected same-origin, cookie, CSRF, CORS, rotation/reuse, TTL, Next.js/Go, proxy-trust, logout, and revocation behavior against PRD/AGENTS/DESIGN plus current OWASP, MDN, Next.js, and RFC 9700 guidance. ADR-0003 includes explicit local, staging, and production examples and a security test matrix. |
| `python3 scripts/validate-adr-0003.py` | Passed | Verified required origins, endpoints, cookie flags/paths, exact TTLs, opaque-token storage, CSRF/origin/Fetch Metadata rules, disabled CORS, refresh replay response, revocation behavior, no-store rendering, README link, and ADR index entry. |
| `python3 -m py_compile scripts/validate-adr-0001.py scripts/validate-adr-0002.py scripts/validate-adr-0003.py` | Passed | All three ADR validators compile successfully with temporary bytecode output. |
| ARCH-003 validator negative fixture | Passed | The validator rejected an intentionally incomplete authentication ADR with a specific missing-decision error. |
| Hermes `execute_code` ARCH-003 TASK structural validator | Passed | Verified 229 unique tasks, 3 Completed/222 Not Started/4 Blocked, completed dependency satisfaction, checkbox/status consistency, acyclic dependencies, summary totals, repository links, and source hashes. |
| `git diff --check` after ARCH-003 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after ARCH-003 | Passed | Source hashes remain the recorded baselines: PRD `612af4f3…`, AGENTS `ce01a917…`, and DESIGN `b72c7f31…`. |
| `python3 scripts/validate-adr-0004.py` before ADR creation | Failed as expected | TDD RED check proved the validator rejected the missing ADR-0004 before the realtime decision was written. |
| ARCH-004 realtime/Redis architecture review | Passed | Reviewed SSE framing/reconnect behavior, Last-Event-ID, HTTP/2 limits, Go flushing, PostgreSQL outbox authority, Redis Pub/Sub at-most-once semantics, privacy/scoping, replay bounds, polling fallback, and outage behavior against PRD/AGENTS/DESIGN and current WHATWG, MDN, Go, Redis, and PostgreSQL guidance. |
| `python3 scripts/validate-adr-0004.py` | Passed | Verified SSE endpoints/headers, event hints, authoritative REST reconciliation, 15-minute/500-event replay, heartbeat/backoff, three-second polling, five-second SLO, launch topology, Redis scale trigger/outage behavior, privacy/resource controls, source links, README link, and ADR index entry. |
| `python3 -m py_compile scripts/validate-adr-0001.py scripts/validate-adr-0002.py scripts/validate-adr-0003.py scripts/validate-adr-0004.py` | Passed | All four ADR validators compile successfully with temporary bytecode output. |
| ARCH-004 validator negative fixture | Passed | The validator rejected an intentionally incomplete realtime ADR with a specific missing-section error. |
| Hermes `execute_code` ARCH-004 TASK structural validator | Passed | Verified 229 unique tasks, 4 Completed/221 Not Started/4 Blocked, completed dependency satisfaction, checkbox/status consistency, acyclic dependencies, summary totals, and preserved source hashes. |
| `git diff --check` after ARCH-004 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after ARCH-004 | Passed | Source hashes remain the recorded baselines: PRD `612af4f3…`, AGENTS `ce01a917…`, and DESIGN `b72c7f31…`. |
| `python3 scripts/validate-doc-001.py` before policy document creation | Failed as expected | TDD RED check proved the validator rejected the missing queue-policy decision file. |
| `python3 scripts/validate-doc-001.py` with Proposed status | Failed as expected | The validator correctly refused to treat engineering recommendations as policy before explicit product/operations approval. |
| Product/operations approval of `QUEUE_POLICY_V1` | Passed | The authorized decision-maker approved the proposed matrix exactly as written on 2026-08-02; no identity credential or sensitive approval data was recorded. |
| `python3 scripts/validate-doc-001.py` | Passed | Verified booking horizon/cutoff, on-site proof, check-in window, late outcomes, call/recall/skip/restore/no-show behavior, disabled priority, FIFO, shared capacity, cancellation release, ownership, overrides, policy snapshots, transition matrix, examples, and approval. |
| `python3 -m py_compile scripts/validate-doc-001.py` | Passed | The policy validator compiled successfully with temporary bytecode output. |
| DOC-001 approval negative fixture | Passed | A copy changed back to Proposed status was rejected with the expected not-approved error. |
| CHECKIN-007 unblock review | Passed | The task now depends on completed DOC-001 and moved from Blocked to Not Started because rotating signed on-site QR plus staff-assisted fallback is approved. |
| `git diff --check` after DOC-001 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after DOC-001 | Passed | Source hashes remain the recorded baselines: PRD `612af4f3…`, AGENTS `ce01a917…`, and DESIGN `b72c7f31…`. |
| `python3 scripts/validate-doc-002.py` before policy document creation | Failed as expected | TDD RED check proved the validator rejected missing `docs/policies/data-retention.md`. |
| `python3 scripts/validate-doc-002.py` with Proposed status | Failed as expected | The validator correctly refused to treat the engineering/legal draft as approved policy before explicit authorized approval. |
| DOC-002 Indonesian privacy/legal research | Passed | Reviewed PRD/AGENTS/DESIGN requirements, official UU PDP text and BPK status, plus OWASP cryptographic-storage and logging guidance. Selected organizational periods remain explicit owner decisions rather than claims that the sources prescribe them. |
| Legal/organizational approval of `PRIVACY_POLICY_V1` | Passed | The authorized Indonesian legal/organizational privacy owner approved the proposed matrix exactly as written on 2026-08-02; no credential or sensitive approval identity was recorded. |
| `python3 scripts/validate-doc-002.py` | Passed | Verified jurisdiction/authority limits, 15 data-class periods/actions, PII boundaries, phone encryption/masking, 256-bit public capability lifecycle, deletion/anonymization, rights requests, holds, backups, support access/exports, breach notice, processors/transfers, sources, indexes, and approval. |
| Documentation validator suite (ADR-0001–ADR-0004, DOC-001, DOC-002) | Passed | All six executable documentation validators passed after DOC-002 finalization. |
| `python3 -m py_compile` for all six documentation validators | Passed | All validators compiled successfully using isolated temporary bytecode output; the temporary cache was removed. |
| DOC-002 approval negative fixture | Passed | A temporary copy changed back to Proposed exited 1 with the expected not-approved error. |
| SEC-007 unblock review | Passed | The task retains dependencies DB-007, SEC-001, and completed DOC-002, and moved from Blocked to Not Started because the external privacy/retention decision is resolved. |
| Hermes DOC-002 TASK structural/dependency validator | Passed | Verified 229 unique tasks, acyclic existing dependencies, checkbox/status consistency, 6 Completed/0 In Progress/2 Blocked/221 Not Started, DOC-002/SEC-007 states, summary values, and documentation targets. |
| `git diff --check` after DOC-002 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after DOC-002 | Passed | Source hashes remain the exact recorded baselines: PRD `612af4f351e9aac09d46c1d4d118bcff923eb88eb29e95bb05060a7e9d06a3de`, AGENTS `ce01a91767e256e6d7c6bb768f50964a02f1fe13d595ea6851553776be84e23b`, and DESIGN `b72c7f319849c571fcf9a9d69776f9ed5fe53b1b22bd0b199abd85ef96f038a4`. |
| `python3 scripts/validate-doc-003.py` before decision creation | Failed as expected | TDD RED check proved the validator rejected missing `docs/product-decisions/channels.md`. |
| `python3 scripts/validate-doc-003.py` with Proposed status | Failed as expected | The validator correctly refused the channel matrix before explicit product/operations/privacy/procurement/accessibility approval. |
| DOC-003 browser/voice/accessibility review | Passed | Reviewed PRD/AGENTS/DESIGN plus current MDN Notifications, mobile `showNotification`, Page Visibility, Push API, SpeechSynthesis, and W3C WCAG audio-control guidance; the matrix explicitly distinguishes local notification from excluded background Web Push. |
| Stakeholder approval of `CHANNEL_POLICY_V1` | Passed | The authorized product, operations, privacy, procurement, and accessibility decision-maker approved the proposal exactly as written on 2026-08-02; no credential or sensitive identity was recorded. |
| `python3 scripts/validate-doc-003.py` | Passed | Verified MoSCoW scope, REST/SSE authority, local opt-in notifications, five/two thresholds, status events, excluded Push/VAPID/OTP/external channels, approved rotating QR, Indonesian SpeechSynthesis behavior, provider/credential/cost/consent matrix, privacy/accessibility/fallback, sources, indexes, and approval. |
| Documentation validator suite (ADR-0001–ADR-0004, DOC-001–DOC-003) | Passed | All seven executable documentation validators passed after DOC-003 finalization. |
| `python3 -m py_compile` for all seven documentation validators | Passed | All validators compiled successfully using isolated temporary bytecode output; the temporary cache was removed. |
| DOC-003 approval negative fixture | Passed | A temporary copy changed back to Proposed exited 1 with the expected not-approved error. |
| Channel-dependent task review | Passed | PUBLIC-014 moved from Blocked to Not Started under approved local voice rules; NOTIFY-010 remains intentionally Blocked because no WhatsApp/SMS/email provider is approved for MVP/pilot. |
| Hermes DOC-003 TASK structural/dependency validator | Passed | Verified 229 unique tasks, acyclic existing dependencies, checkbox/status consistency, 7 Completed/0 In Progress/1 Blocked/221 Not Started, DOC-003/PUBLIC-014/NOTIFY-010 states, and summary values. |
| `git diff --check` after DOC-003 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after DOC-003 | Passed | Source hashes remain the exact recorded baselines: PRD `612af4f351e9aac09d46c1d4d118bcff923eb88eb29e95bb05060a7e9d06a3de`, AGENTS `ce01a91767e256e6d7c6bb768f50964a02f1fe13d595ea6851553776be84e23b`, and DESIGN `b72c7f319849c571fcf9a9d69776f9ed5fe53b1b22bd0b199abd85ef96f038a4`. |
| `python3 scripts/validate-adr-0005.py` before provider decision | Failed as expected | TDD RED check rejected the missing AWS provider ADR. |
| Original AWS Jakarta provider proposal validation | Failed as expected | The production-completion validator rejected Proposed status before owner approval; the proposal was later deferred without being made authoritative. |
| Free-provider research | Passed | Official current terms were reviewed for AWS/GCP credits, OCI Always Free, Aiven/Supabase/Render/Neon free databases, Vercel Hobby, GitHub Actions, and GHCR; none meets all ARCH-005 production acceptance criteria at USD 0. |
| Project owner free-baseline direction | Passed | The owner explicitly selected local Docker Compose plus included GitHub Actions/GHCR use with no public deployment. This is recorded only as a non-production decision, not as production operations/security/database/finance approval. |
| `python3 scripts/validate-adr-0005.py --interim` | Passed | Validated the accepted USD 0 local-only baseline, eight researched free-provider boundaries, deferred AWS proposal, README/index links, and Blocked ARCH-005 state. |
| `python3 scripts/validate-adr-0005.py` production gate | Expected Blocked | Must exit nonzero while production providers, SLA, managed PostgreSQL, backup, observability, RPO/RTO, ownership, and budget remain unresolved. |
| `python3 scripts/validate-repository-boundaries.py` before SETUP-001 structure | Failed as expected | TDD RED check rejected the missing `backend` directory before any repository boundary artifact existed. |
| `python3 scripts/validate-repository-boundaries.py --setup-only` | Passed | Verified real top-level backend/frontend/API/E2E/deploy/docs boundaries, ownership documents, layer/module rules, README link, and absence of premature Go/Next/OpenAPI/Compose/source artifacts. |
| `python3 scripts/validate-repository-boundaries.py` | Passed | Verified the persistent boundary check independently of the one-time no-bootstrap assertion. |
| SETUP-001 boundary negative fixtures | Passed | A temporary premature `backend/go.mod` was rejected in setup mode, and a domain package importing a repository implementation was rejected as a forbidden inward dependency. |
| Documentation/boundary validator suite after SETUP-001 | Passed | ADR-0001–ADR-0004, interim ADR-0005, DOC-001–DOC-003, and SETUP-001 boundary validation all passed. |
| `python3 -m py_compile` for nine validators after SETUP-001 | Passed | All documentation/boundary validators compiled with isolated temporary bytecode; the cache was removed. |
| Hermes SETUP-001 TASK structural/dependency validator | Passed | Verified 229 unique tasks, acyclic dependencies, checkbox/status consistency, 8 Completed/0 In Progress/2 Blocked/219 Not Started, SETUP-001 Completed, and exact blockers ARCH-005/NOTIFY-010. |
| `git diff --check` after SETUP-001 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after SETUP-001 | Passed | Source hashes remain exact baselines: PRD `612af4f351e9aac09d46c1d4d118bcff923eb88eb29e95bb05060a7e9d06a3de`, AGENTS `ce01a91767e256e6d7c6bb768f50964a02f1fe13d595ea6851553776be84e23b`, and DESIGN `b72c7f319849c571fcf9a9d69776f9ed5fe53b1b22bd0b199abd85ef96f038a4`. |
| `go test ./internal/platform/process` before lifecycle implementation | Failed as expected | TDD RED failed to compile because `Run` did not exist. |
| Process lifecycle TDD cycles | Passed | Verified blocking until cancellation, exact start/stop output, startup-output error propagation, and shutdown-output error propagation; each behavior was observed failing before its minimal implementation. |
| `python3 scripts/validate-setup-009.py` before composition roots | Failed as expected | Acceptance RED first rejected missing `cmd/api/main.go`, then rejected missing `cmd/worker/main.go` after the API tracer bullet passed. |
| API and worker SIGTERM smoke tests | Passed | Both built binaries reported start, handled SIGTERM, reported stop, and exited zero without feature/domain behavior. |
| SETUP-009 negative fixture | Passed | A temporary worker wired to SIGHUP instead of required SIGTERM was rejected by the completion gate. |
| `python3 scripts/validate-setup-009.py` | Passed | Verified module/toolchain/dependency pins, tested lifecycle package, API/worker signal wiring, Go tests/builds, runtime smoke tests, boundary rules, and exact no-feature bootstrap scope. |
| Go canonical gates after SETUP-009 | Passed | Go 1.26.5 ran clean `gofmt -d`, `go vet ./...`, `go test ./...`, `go test -race ./...`, `go build ./cmd/api ./cmd/worker`, and `go mod verify`. |
| Direct Go dependency matrix after SETUP-009 | Passed | Verified golang-migrate v4.19.1, google/uuid v1.6.0, pgx v5.10.0, and testcontainers-go v0.43.0 as direct modules. |
| Documentation/boundary/bootstrap validator suite after SETUP-009 | Passed | ADR-0001–ADR-0004, interim ADR-0005, DOC-001–DOC-003, repository boundaries, and SETUP-009 all passed. |
| `python3 -m py_compile` for ten validators after SETUP-009 | Passed | All validators compiled with isolated temporary bytecode and no cache remained. |
| Hermes SETUP-009 TASK structural/dependency validator | Passed | Verified 229 unique tasks, acyclic dependencies, checkbox/status consistency, 9 Completed/0 In Progress/2 Blocked/218 Not Started, SETUP-009 Completed, and exact blockers ARCH-005/NOTIFY-010. |
| `git diff --check` after SETUP-009 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after SETUP-009 | Passed | Source hashes remain exact baselines: PRD `612af4f351e9aac09d46c1d4d118bcff923eb88eb29e95bb05060a7e9d06a3de`, AGENTS `ce01a91767e256e6d7c6bb768f50964a02f1fe13d595ea6851553776be84e23b`, and DESIGN `b72c7f319849c571fcf9a9d69776f9ed5fe53b1b22bd0b199abd85ef96f038a4`. |
| Node.js 24.18.1 and pnpm 11.18.0 user-local toolchain | Passed | The official Linux x64 Node archive matched the published SHA-256 checksum, remained isolated from system Node.js 22, and Corepack provided exact pnpm 11.18.0 without sudo. |
| `pnpm install` initial lockfile generation | Passed | Installed the exact ADR-0002 matrix and allowed only reviewed `sharp@0.34.5` to execute its installation check; the generated lockfile was not hand-edited. |
| `pnpm test` before application-shell implementation | Failed as expected | TDD RED could not resolve `@/src/components/app-shell`, proving the shell behavior test preceded production component code. |
| AppShell component test | Passed | React Testing Library verifies Indonesian customer/staff/admin/display navigation, semantic banner/navigation/main/footer landmarks, stable links, and observable content. |
| `python3 scripts/validate-setup-010.py` before App Router composition | Failed as expected | Acceptance RED rejected missing `frontend/app/layout.tsx` before route and layout source existed. |
| ESLint typed-config regression | Failed then passed | The exact lint loop exposed typed rules leaking onto `eslint.config.mjs`; scoping `recommendedTypeChecked` to `.ts/.tsx` fixed the root cause without suppressing rules. |
| SETUP-010 responsive-browser fixture | Failed then passed | Chrome at 320 CSS pixels first exposed a missing `/favicon.ico`; App Router icon metadata removed the console 404. All four routes then returned success with Indonesian language, no horizontal overflow, keyboard focus on the first link, and no browser errors. |
| SETUP-010 visual review at 320 CSS pixels | Passed | The screenshot showed readable Indonesian content, wrapped unclipped navigation, visible keyboard focus, non-color-only status text, and no obvious visual overflow. |
| SETUP-010 Pages Router negative fixture | Passed | A temporary `frontend/pages` directory exited 1 with the expected mixed-router prohibition. |
| Frontend canonical gates after SETUP-010 | Passed | Node.js 24.18.1/pnpm 11.18.0 passed frozen install, zero-warning ESLint, strict TypeScript, Vitest, and Next.js 16.2.12 Turbopack production build for `/`, `/staff/login`, `/admin/operations`, `/display/[locationCode]`, and `/icon.svg`. |
| `python3 scripts/validate-setup-010.py` | Passed | Verified exact runtime/dependency/script pins, one frozen pnpm lockfile, sharp-only build permission, App Router-only route groups, Indonesian viewport metadata, Tailwind/reduced-motion CSS, tests, and canonical gates. |
| Documentation/boundary/bootstrap validator suite after SETUP-010 | Passed | ADR-0001–ADR-0004, interim ADR-0005, DOC-001–DOC-003, repository boundaries, SETUP-009, and SETUP-010 all passed. |
| `python3 -m py_compile` for eleven validators after SETUP-010 | Passed | All validators compiled with isolated temporary bytecode and no cache remained. |
| Hermes SETUP-010 TASK structural/dependency validator | Passed | Verified 229 unique tasks, acyclic dependencies, checkbox/status consistency, 10 Completed/0 In Progress/2 Blocked/217 Not Started, SETUP-010 Completed, and exact blockers ARCH-005/NOTIFY-010. |
| `git diff --check` after SETUP-010 | Passed | No whitespace errors were found. |
| `sha256sum PRD.md AGENTS.md DESIGN.md` after SETUP-010 | Passed | Source hashes remain exact baselines: PRD `612af4f351e9aac09d46c1d4d118bcff923eb88eb29e95bb05060a7e9d06a3de`, AGENTS `ce01a91767e256e6d7c6bb768f50964a02f1fe13d595ea6851553776be84e23b`, and DESIGN `b72c7f319849c571fcf9a9d69776f9ed5fe53b1b22bd0b199abd85ef96f038a4`. |
| QUEUE-017 dependency reconciliation | Passed | Acceptance requires canonical queue policy, queue schema constraints/PostgreSQL tests, and OpenAPI mapping; missing edges to QUEUE-005, DB-004, and SETUP-004 were restored so the task cannot be completed prematurely from DOC-001 alone. |
| AUDIT-001 catalog unit test before implementation | Failed as expected | Go compilation rejected the missing typed catalog API before `catalog.go` existed. |
| AUDIT-001 redaction unit test before implementation | Failed as expected | Go compilation rejected the missing `Redact` and `AllowedFields` API before `redact.go` existed. |
| `python3 scripts/validate-audit-001.py` before documentation | Failed as expected | Completion validator rejected missing `docs/architecture/audit-catalog.md`. |
| Repository boundary validation during AUDIT-001 | Failed then passed | Initial source directly under `internal/audit` violated `<module>/<layer>`; moving the pure policy to `internal/audit/domain` restored the required inward layering. |
| Independent AUDIT-001 security review cycle 1 | Failed as expected | Review identified ambiguous cross-actor context, scalar-value safety gaps in allowlisted before/after fields, and a missing status-override action; completion remained blocked while fixes and regression tests were applied. |
| Independent AUDIT-001 security review cycle 2 | Failed as expected | Re-review identified UUIDv7 contradictions, permissive numeric/queue-prefix shapes, unvalidated non-payload context, incomplete lifecycle action coverage, missing network-context policy, and a false-positive completion validator. |
| AUDIT-001 fix cycle 2 TDD | Failed then passed | Adversarial tests reproduced six-digit OTP admission in policy-minute fields; context tests initially failed to compile without invalid-ID errors; completion-fixture tests first failed against the stale validator, then all passed after UUIDv7, bounded-value, context, lifecycle, network-relevance, and exact-status fixes. |
| AUDIT-001 focused Go gates after fix cycle 2 | Passed | `go test`, race detection, and `go vet` passed for `internal/audit/domain`; 1,000 shuffled runs passed and statement coverage was 86.9%. |
| AUDIT-001 completion validator before backlog completion | Failed as expected | All implementation/documentation/Go checks passed, then the validator rejected `TASK.md` because AUDIT-001 remained checked=false and `Status: In Progress`; status-fixture regression tests separately passed. |
| NOTIFY-002/AUDIT-002 ownership reconciliation | Passed | NOTIFY-002 now validates outbox atomicity only; complete audit atomicity remains explicitly owned by dependent task AUDIT-002, removing the prior semantic sequencing contradiction. |
| AUDIT-001 source and repository preservation before completion | Passed | Full backend format/vet/test/race/build/module gates, SETUP-001/009/010 validators, dependency purity, static security scan, `git diff --check`, and authoritative source hashes passed; ARCH-005 validator remained RED by design because production decisions are unresolved. |
| Independent AUDIT-001 final review after fix cycle 2 | Failed | Review found two remaining blockers: reason validation still accepts unregistered uppercase values that may encode PII, and completion status matching accepts near-matches such as `Completed pending review`. Per the two-cycle review guard, AUDIT-001 remains In Progress pending explicit continuation of a third remediation cycle. |
| AUDIT-001 remediation cycle 3 TDD | Failed then passed | New tests first reproduced acceptance of `CUSTOMER_JANE_DOE`/`UNREGISTERED_REASON` and near-match completion statuses. Exact action-and-actor reason allowlists, defensive-copy coverage, exact status matching, negative fixtures, documentation, and validator markers then passed focused tests. |
| AUDIT-001 full gates after remediation cycle 3 | Passed | Full Go format/vet/test/race/build/module gates, 1,000 shuffled audit-domain runs, 87.3% statement coverage, status-fixture tests, ADR/DOC/repository/SETUP validators, dependency graph checks, authoritative hashes, and `git diff --check` passed. SETUP-010 required the pinned Node.js 24.18.1 PATH and then passed. |
| Independent AUDIT-001 final review after remediation cycle 3 | Passed | Read-only review found no remaining security, logic, test, documentation, or dependency blockers; exact reason allowlists, defensive copies, exact completion matching, and negative fixtures were independently verified. |
| `python3 scripts/validate-doc-006.py` before decision register | Failed as expected | TDD RED rejected missing `docs/architecture/open-questions-register.md` before the traceability artifact existed. |
| DOC-006 validator regression suite | Passed | Five fixtures proved an exact Completed task passes while near-match status, a missing open question, a deferred provider question masquerading as approved, and a missing decision target are rejected. |
| DOC-006 traceability implementation | Passed | The register maps all 12 PRD §23 questions and all 20 DESIGN §42 bullets to one of eight accepted/versioned decision sources or an explicit release boundary; the ADR index now records status, owner, date, supersession, and implementation/evidence links. |
| DOC-006 regression and repository gates before completion | Passed | Five DOC-006 validator fixtures, all accepted ADR/DOC/AUDIT/repository/SETUP validators, full backend format/vet/test/race/build/module gates, SETUP-010 with pinned Node.js 24.18.1, Python syntax checks, authoritative hashes, and `git diff --check` passed. The real completion validator remains RED only because DOC-006 is intentionally In Progress pending independent review. |
| Independent DOC-006 review cycle 1 | Failed | Current 32-row documentation was accurate, but adversarial fixtures proved the validator accepted a production deferral changed to Approved, fabricated evidence, blank decision-index metadata, and a wrong source-question mapping. DOC-006 remained In Progress. |
| DOC-006 fail-closed remediation cycle 1 | Failed then passed | The validator now binds all 32 ordered IDs to exact question identities, canonical dispositions, row-specific decision/evidence markers, blocker semantics, source status, nonblank index metadata, evidence paths, and critical conflict/defer boundaries. The expanded 12-test adversarial suite reproduces and rejects every cycle-1 bypass, all five index metadata omissions, nonexistent evidence paths, source-status drift, and wrong row-specific decision links. |
| Independent DOC-006 review cycle 2 | Failed | Review confirmed all cycle-1 bypasses were closed but found four structural gaps: decision markers did not require Markdown links, canonical source status could be spoofed by stale prose, bare backticked filenames bypassed path checks, and the production release-boundary row was not structurally mandatory. DOC-006 remained In Progress. |
| DOC-006 fail-closed remediation cycle 2 | Failed then passed | Validator now parses row-specific Markdown targets, exact unique canonical source-status fields, slash and bare path-like evidence references, and an exact ordered five-row release-boundary table. The 18-test suite covers every prior bypass, all eight source statuses, stale-status spoofing, all boundary rows, row order, both disposition directions, all index metadata classes, and both evidence-path forms. |
| Independent DOC-006 review cycle 3 | Failed | Content remained accurate, but 18 malformed fixtures bypassed structural checks via wrong task titles, comments/stale prose, unresolved or wrong-path links, incomplete path parsing, non-exact index metadata/order, relocated/extra boundary rows, comment-only conflict text, and authoritative-source reordering. User explicitly authorized a third remediation cycle. |
| DOC-006 fail-closed remediation cycle 3 | Failed then passed | Added exact task identity, HTML-comment exclusion, resolved canonical governing/index links, source-status metadata scoping, fragment-aware evidence paths, exact index and five-row boundary structure, exact conflict semantics, and SHA-256 version pins for authoritative inputs, register/index/root references, and all eight decision sources. Nineteen test methods pass, including an 18-mutation matrix reproducing every cycle-3 bypass. |
| Independent DOC-006 final review after remediation cycle 3 | Passed | Read-only adversarial review ran all 19 tests, independently reproduced and rejected all 18 prior bypasses, verified the exact Completed fixture, matched all 14 canonical hashes, confirmed all 32 question mappings and local links, and found no blocker, logic error, missing blocking test, or file modification. |

## 13. Final Backlog Summary

- **Total tasks:** 229
- **Completed tasks:** 179
- **In-progress tasks:** 23
- **Blocked tasks:** 4
- **Not-started tasks:** 23
- **Must-priority tasks remaining:** 48
- **Current milestone:** Milestone 6 — Production Readiness. The milestones before it lack only items that need repository settings, a provider or a policy decision.
- **Rule for dependencies:** a task is `Completed` when its own criteria are proven. A dependency may still be open where only a repository setting, its provider or its approval is missing.
- **Recommended next task:** the owner decides on ADR-0006 and on the interpretations in `docs/architecture/as-built.md`. In the repository settings, require the CI checks on `main` (SETUP-008, TEST-015).
- **Critical blockers:** ARCH-005: production providers, regions, ownership, recovery goals and budget; expected traffic (PERF-001).
- **Highest technical risk:** behavior under real traffic and on real devices is unmeasured. Local results do not show production capacity.
- **Highest product risk:** the target industry, branches and volumes are unconfirmed, and the policies were not yet used with real customers and officers.
