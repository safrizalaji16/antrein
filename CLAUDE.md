# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

The binding rules for product, domain, security and scope are in AGENTS.md:

@AGENTS.md

This file adds only what AGENTS.md does not say: how to run things, how the parts fit together, and what tends to go wrong.

## State of the project

The PRD's MVP is implemented and runs locally. Production is blocked (ARCH-005): no provider is chosen, only synthetic data is allowed, and every port binds to loopback. `TASK.md` records the status and evidence of each task. `docs/architecture/as-built.md` describes the system as it is and lists the interpretations that still need the owner's approval. Read it before you change queue behavior.

## Commands

Run `make` from the repository root; `make help` lists everything. Node.js must be exactly 24.24.0 and pnpm 11.18.0, or `make frontend` refuses to run.

```bash
make setup                 # once: deploy/.env with random secrets, frontend packages
make up && make seed       # full stack at https://antrein.localhost; seed needs an empty database
make dev                   # API, worker and Next.js on the host; restart it after a Go change
make check                 # docs + backend + frontend: everything except the browser tests
make e2e                   # Playwright in Google Chrome against the running, seeded stack
make audit                 # known vulnerabilities
make load                  # performance floors of the PRD
make drill                 # backup and restore rehearsal; needs the running stack
```

`make up` and `make dev` both need port 443, so stop one first (`make down`, `make dev-down`). `make e2e` tests the built images: run `make up` again after a code change. Seeded accounts are in `README.md`; their password is `SEED_PASSWORD` in `deploy/.env`.

Single tests:

```bash
cd backend  && go test ./internal/queues/domain -run TestName               # unit, no database
cd backend  && go test ./test/integration -run '^TestName$' -count=1        # starts its own PostgreSQL container
cd frontend && pnpm test src/lib/format.test.ts                             # one file; add -t "name" for one test
cd frontend && pnpm test:e2e supervisor                                     # one browser file
cd frontend && pnpm test:e2e -g "part of the title" --project=journeys      # one browser test
```

`TEST_DATABASE_URL` (superuser of a disposable server) replaces the container and makes repeated integration runs faster.

## Architecture

Caddy serves one HTTPS origin: `/api/*` goes to the Go API, everything else to Next.js. API and worker are separate processes from the same modules and share only PostgreSQL. Next.js serves pages; it has no database access, holds no session and proxies nothing. The browser calls the API directly.

**Backend.** `backend/internal/<module>/{domain,app,repository,transport}` with dependencies pointing inward. `platform/bootstrap` is the only place that wires modules together, for the API, the worker and `antreinctl` alike. `scripts/validate-repository-boundaries.py` (part of `make docs`) fails on a wrong import.

A mutation crosses several packages, and all of these belong to one transaction:

1. `transport` decodes the request and calls a use case in `app`.
2. `app` opens `db.InTx`. The transaction travels in the context: repositories call `DB.Q(ctx)`, and a nested `InTx` joins the outer one. The work function may run again after a deadlock, so it must have no effects outside the database.
3. The ticket changes only through methods of `Ticket` in `queues/domain/ticket.go`, which hold the transition table. The repository then writes with an expected-status condition.
4. The same transaction writes the queue event, the audit record, the outbox event and the idempotent answer.

**Realtime.** Outbox event → worker → `realtime_events` → API → SSE hint → the browser reads the REST resource again. A hint never carries data to render. Without a running worker, screens fall back to polling and deadlines are not enforced.

**Frontend.** `app/` contains routes only; screens live in `src/features/<feature>` and never import from another feature. `src/lib/api/hooks.ts` is the way to the API: `useLive` for data that changes, `useLoad` for one read, `useAction` for mutations (it keeps one idempotency key per user intent). `src/lib/api/types.ts` mirrors `api/openapi.yaml` by hand.

**Tests.** `backend/test/harness` gives every test its own database, connects with the restricted runtime roles, and checks each request and response against `api/openapi.yaml`. Time is controlled: move `env.Clock`, then call `env.Work()` to run the worker jobs once. In the browser tests, the `place` fixture creates a separate location with staff for every test.

## Recipes

- **Endpoint:** change `api/openapi.yaml` first, then the handler, `types.ts` and the tests. A test compares the routes in both directions. A route counts as internal, and must refuse strangers, unless `publicRoutes` in `test/integration/contract_test.go` lists it; internal routes register with the `internal` middleware (signed in) or `holding(permission)`. Use `holding` when the handler would otherwise answer about the input before the use case checks the permission.
- **Schema:** add a new numbered pair in `backend/migrations` and grant the runtime roles only what they need. A missing grant fails the tests.
- **Audit action:** extend `backend/internal/audit/domain` and `docs/architecture/audit-catalog.md` together.
- **Query on `queue_tickets`:** it needs an index that stays fast with months of finished tickets. `make load` fails when a query reads the whole table.

## Pitfalls

- `scripts/validate-doc-006.py` pins SHA-256 hashes of PRD.md, AGENTS.md, DESIGN.md, README.md, the ADR index, ADR-0001 to ADR-0005, the policies and the open questions register. Approved decisions are not edited; a new decision gets a new ADR. After a deliberate change to README.md or the ADR index, update its hash there.
- `scripts/validate-adr-0005.py` without `--interim` must fail while production is blocked. `make docs` checks this.
- A ticket link is a credential. Its path must not reach logs, `Referer`, preload hints, traces or CI artifacts; logs use the route template.
- User-facing text, including API error messages, is Indonesian. Code, comments and technical documents are English.
- No npm package may run an install script. If pnpm adds entries to `allowBuilds` in `pnpm-workspace.yaml`, revert them.
