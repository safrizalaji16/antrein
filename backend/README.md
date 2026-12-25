# Backend

Go modular monolith: the API process, the worker process and the operator command `antreinctl`. `SETUP-009` created the processes; the MVP modules fill them.

## Layout

```text
cmd/                     thin entry points
internal/<module>/
  domain/                rules, state machine, repository interfaces; standard library only
  app/                   use cases, permissions, transactions
  repository/            PostgreSQL
  transport/             HTTP handlers and DTOs
internal/platform/       technical adapters; bootstrap wires everything
migrations/              embedded SQL
test/                    harness, integration, concurrency, load
```

Dependencies point inward: `transport` → `app` → `domain`, and `repository` implements interfaces of `domain`. The worker process calls the same `app` layer as the API. `scripts/validate-repository-boundaries.py` rejects violations. See [repository boundaries](../docs/architecture/repository-boundaries.md) and [architecture as built](../docs/architecture/as-built.md), which also lists all configuration variables.

## Commands

```bash
make backend                                   # from the repository root: format, vet, build, all tests with -race
go test ./internal/...                         # unit tests, no database
go test ./test/integration -run TestStream     # one group; starts a PostgreSQL container
LOAD_TEST=1 go test ./test/load -v             # performance floors
go run ./cmd/antreinctl                        # operator commands
```

Integration tests start `postgres:18-alpine` through Docker. Set `TEST_DATABASE_URL` to a superuser URL of a disposable server to skip the container; the tests create and drop their own databases there. Every test uses its own database and connects with the runtime roles, so a missing grant fails a test.

## Adding things

- **An endpoint:** change `api/openapi.yaml` first. The test harness checks each request and response against it, and a test fails when a route is missing from the contract.
- **A table or constraint:** add a new pair of files in `migrations`, grant only what the runtime roles need, and never edit a published migration.
- **A mutation:** go through `InTx`, record the audit entry and the outbox event in the same transaction, and use a guarded status update.
- **An audit action:** extend `internal/audit/domain` and the [audit catalog](../docs/architecture/audit-catalog.md) together.
