# ADR-0001: Go Backend Toolchain

- **Status:** Accepted
- **Date:** 2026-08-02
- **Decision owners:** Antrein engineering
- **Related backlog task:** ARCH-001
- **Supersedes:** None

## Context

Antrein is a documentation-only repository. `PRD.md` requires a concurrency-safe online queue system, `AGENTS.md` selects Go and PostgreSQL and prefers the standard library, and `DESIGN.md` selects a modular monolith with separate API and worker processes. Backend bootstrap tasks must not guess incompatible tools or introduce unnecessary framework boundaries.

The toolchain must support explicit transaction boundaries, PostgreSQL row locking, SSE, structured logging, UUIDv7 identifiers, reversible SQL migrations, real-PostgreSQL integration tests, and deterministic unit tests. PostgreSQL remains authoritative; neither process memory nor Redis may become queue state.

## Decision

### Language and toolchain

- Use **Go 1.26.5** for local development, CI, and container builds.
- Future `backend/go.mod` will declare `go 1.26.0` and `toolchain go1.26.5`.
- Pin the patch version in CI and build images. Patch upgrades require normal dependency validation; minor-version upgrades require an ADR review because they can change language, standard-library, and tool behavior.
- Canonical baseline commands will be `go fmt ./...`, `go vet ./...`, `go test ./...`, `go test -race ./...`, and `go build ./cmd/api ./cmd/worker`. Bootstrap tasks may wrap these at the repository root but must preserve their semantics.

Go 1.26.5 was the current stable release listed by the official Go download page when this decision was recorded. The selected external modules require at most Go 1.25, so Go 1.26.5 satisfies their published module directives.

### HTTP transport

- Use the Go standard library **`net/http`** and its method-aware `http.ServeMux` routing.
- Use explicit middleware and DTOs. Handlers own transport concerns only and call application services for business behavior.
- Do not add an HTTP framework at bootstrap. A later ADR may add a narrowly scoped router only if concrete route or middleware limitations are demonstrated.

### PostgreSQL access

- Use **`github.com/jackc/pgx/v5` v5.10.0**, including `pgxpool`, as the PostgreSQL driver, pool, and transaction primitive.
- Use explicit SQL in repository adapters. Do not use an ORM.
- Keep domain and application packages independent of pgx types. Repository adapters translate PostgreSQL errors into application/domain errors.
- Use PostgreSQL transactions and constraints for capacity, queue-number allocation, duplicate prevention, counter sessions, call-next, audit, and outbox correctness.

### Migrations

- Use **`github.com/golang-migrate/migrate/v4` v4.19.1** with versioned SQL up/down files.
- Run migration commands as a separate deployment/CI concern using a migration-specific database role. API and worker runtime roles must not perform DDL.
- Every migration must document rollback or forward-fix/mitigation when reversal is unsafe.

### Validation

- Use explicit application validation implemented with the Go standard library.
- Define validation at DTO boundaries and enforce domain invariants again in application/domain services. Database constraints remain the final integrity guard.
- Do not add a reflection-based validation package during bootstrap. Reconsider only if repeated, measured boilerplate justifies it and error-code mapping remains explicit.

### Logging

- Use the Go standard library **`log/slog`** with JSON output in deployed environments.
- Add request/correlation context once, redact secrets and personal data, and avoid duplicate error-level logging across layers.
- Domain packages do not log; callers decide the operational logging boundary.

### Identifiers

- Use **`github.com/google/uuid` v1.6.0**.
- Use UUIDv7 for internal entity/event identifiers where DESIGN specifies sortable application-generated UUIDs.
- Use independent cryptographically random, URL-safe values with at least 128 bits of entropy for public ticket capabilities and booking codes. Internal UUIDs, queue numbers, and booking codes must not be interchangeable credentials.
- Inject identifier generators into application services for deterministic tests.

### Testing

- Use the Go standard library **`testing`**, `httptest`, fuzzing, and benchmarks for unit and transport tests. Use standard-library comparisons by default rather than an assertion framework.
- Use **`github.com/testcontainers/testcontainers-go` v0.43.0** for integration and concurrency tests that require real PostgreSQL behavior.
- PostgreSQL locking and constraint tests must run against real PostgreSQL; mocks and in-memory databases cannot replace them.
- Use injected clocks and identifier generators. Concurrency tests must synchronize competitors rather than rely on sleeps.
- Add no mocking framework initially; use small handwritten fakes at application ports when useful.

## Approved version matrix

| Concern | Selection | Approved version/source |
|---|---|---|
| Go | Go toolchain | 1.26.5 |
| HTTP | `net/http`, `http.ServeMux` | Go 1.26.5 standard library |
| PostgreSQL | `github.com/jackc/pgx/v5` | v5.10.0 |
| Migrations | `github.com/golang-migrate/migrate/v4` | v4.19.1 |
| Validation | Explicit standard-library validation | Go 1.26.5 standard library |
| Logging | `log/slog` JSON handler | Go 1.26.5 standard library |
| UUID | `github.com/google/uuid` | v1.6.0 |
| Unit/HTTP tests | `testing`, `httptest` | Go 1.26.5 standard library |
| PostgreSQL integration tests | `github.com/testcontainers/testcontainers-go` | v0.43.0 |

Transitive versions will be recorded in `backend/go.sum` when SETUP-009 initializes the module. Application manifests must use these direct versions unless this ADR is superseded.

## Compatibility and architecture constraints

- Deploy the MVP as one modular monolith with API and worker processes sharing the same Go module and domain/application code.
- Preserve inward dependency direction: transport and PostgreSQL adapters depend on application/domain contracts, never the reverse.
- Pass `context.Context` through request- and job-scoped operations.
- Store timestamps as UTC instants. Interpret service dates and operating times in each location's configured IANA timezone.
- Keep PostgreSQL authoritative. Redis may later support non-authoritative fan-out, rate limiting, or caching only after ARCH-004.
- Preserve organization identifiers and scoping in the model while initially deploying an explicitly configured organization; this does not introduce SaaS multi-tenancy.
- Use no process-local queue sequence, `COUNT(*) + 1`, `MAX(number) + 1`, or unlocked read-then-write claim pattern.

## Rejected alternatives

- **Gin, Echo, Fiber, or another HTTP framework:** rejected for bootstrap because current requirements fit `net/http`; frameworks add conventions and dependencies before a demonstrated need.
- **GORM or another ORM:** rejected because critical operations require explicit PostgreSQL SQL, locks, predicates, constraints, and transaction control.
- **`database/sql` with a separate PostgreSQL driver:** not selected because pgx provides a cohesive PostgreSQL-native pool and transaction API. Revisit only if interoperability with a required `database/sql` tool becomes necessary.
- **Goose for migrations:** viable, but rejected to keep one focused SQL migration tool with explicit up/down lifecycle and broad CI/container support.
- **Reflection-based validation libraries:** rejected initially to preserve explicit stable error mapping and avoid framework-like DTO coupling.
- **Zap or Zerolog:** rejected because `log/slog` supplies structured logging in the selected standard library.
- **Testify and mocking frameworks:** rejected initially because standard tests and small fakes are sufficient and easier to keep deterministic.
- **Random UUIDv4 for every identifier:** rejected where sortable internal UUIDv7 is useful; public capabilities remain independent CSPRNG secrets rather than UUID identifiers.

## Consequences

### Positive

- Backend bootstrap can use deterministic versions and canonical commands.
- Minimal framework surface keeps business rules outside transport and infrastructure.
- PostgreSQL-specific correctness mechanisms remain directly available and testable.
- Standard logging, validation, and testing reduce dependency and upgrade burden.

### Trade-offs

- Explicit SQL and validation require more deliberate code than ORM or reflection-heavy approaches.
- `net/http` middleware and route organization must be designed consistently by SETUP-003.
- Testcontainers requires a compatible local/CI container runtime for PostgreSQL integration tests.
- Developer machines currently below Go 1.26.5 must use Go toolchain auto-download or install the pinned version before backend bootstrap validation.

## Verification sources

Version availability and compatibility were checked on 2026-08-02 against:

- Go releases: <https://go.dev/dl/>
- Go HTTP package: <https://pkg.go.dev/net/http>
- Go structured logging: <https://pkg.go.dev/log/slog>
- Go testing package: <https://pkg.go.dev/testing>
- pgx releases/module metadata: <https://pkg.go.dev/github.com/jackc/pgx/v5@v5.10.0>
- golang-migrate releases/module metadata: <https://pkg.go.dev/github.com/golang-migrate/migrate/v4@v4.19.1>
- google/uuid releases/module metadata: <https://pkg.go.dev/github.com/google/uuid@v1.6.0>
- testcontainers-go releases/module metadata: <https://pkg.go.dev/github.com/testcontainers/testcontainers-go@v0.43.0>

The official Go module proxy reported pgx and testcontainers-go requiring Go 1.25.0 and golang-migrate requiring Go 1.24.0; all are compatible with Go 1.26.5.

## Follow-up

- SETUP-009 initializes `backend/go.mod` with this version matrix and bootstraps the API and worker.
- SETUP-007 establishes the full real-PostgreSQL test harness.
- SETUP-003 defines shared HTTP middleware and error contracts.
- DB-001 establishes migration lifecycle and database roles.
- Any change to a selected direct tool or major/minor Go version must supersede this ADR and update dependent manifests, commands, and tests together.
