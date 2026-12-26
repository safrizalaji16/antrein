# Antrein

Antrein is a web application for service queues. Customers take a number before they travel, follow the queue on their phone and check in on site. Staff call, serve and complete tickets from one shared sequence for online and walk-in customers.

The MVP of [`PRD.md`](PRD.md) is implemented and runs locally. It is **not approved for production**: no provider, backup or on-call organization has been chosen (ARCH-005), and only synthetic data may be used.

## Quick start

You need Docker with Compose, GNU Make, Node.js 24.24.0 and pnpm 11.18.0 (through Corepack). Go is needed only for development.

```bash
make setup   # creates deploy/.env with random local secrets and installs packages
make up      # builds and starts everything
make seed    # two example locations, services, schedules and staff; needs an empty database
```

Open <https://antrein.localhost>. The certificate comes from a local authority; `make trust` exports it for import into your browser.

| Page | Address |
|---|---|
| Customer | `/` |
| Staff, supervisor, administrator | `/staff/login` |
| Public display | `/display/JKT` |

Seeded accounts: `petugas1.jkt`, `petugas2.jkt`, `supervisor.jkt`, `admin.jkt`, `petugas1.dps`, `supervisor.dps` and the global `admin`. Their password is `SEED_PASSWORD` in `deploy/.env`.

### Try it

1. Take a number at `/` for Kantor Layanan Jakarta. Keep the ticket page open.
2. In a private window, sign in as `petugas1.jkt`, open **Loket saya** and choose a counter that serves the same service.
3. Under **Daftar antrean**, open the ticket, choose **Catat kedatangan**, select a reason and confirm. Only checked-in tickets can be called.
4. Back in **Loket saya**, press **Panggil berikutnya**. The number appears on `/display/JKT` and on the ticket page.

The [Panduan pengguna](docs/guides/panduan-pengguna.md) explains every role in Indonesian.

### Commands

`make help` lists all commands. The most useful ones:

| Command | Purpose |
|---|---|
| `make down` | Stop the stack and keep its data |
| `make reset` | Stop the stack and **delete** its data; run `make up` and `make seed` to start again |
| `make dev` | API, worker and Next.js on the host with fast reloads |
| `make check` | All validators, linters, types, unit, integration and concurrency tests, production build |
| `make e2e` | Browser journeys against the running stack; needs Google Chrome |
| `make audit` | Known vulnerabilities in Go code and packages |
| `make load` | Performance floors of the PRD on this machine |
| `make drill` | Backup and restore rehearsal |

`make dev` needs Go and Node.js, fills its own separate database, and uses port 443 like `make up`, so run `make down` first. Pages reload by themselves; restart it after a change to Go code. Ctrl+C stops the processes, and `make dev-down` stops its database and proxy.

## Repository

| Path | Content |
|---|---|
| [`backend/`](backend/README.md) | Go modular monolith: API, worker, operator command, migrations, tests |
| [`frontend/`](frontend/README.md) | Next.js application |
| [`api/`](api/README.md) | OpenAPI contract |
| [`deploy/`](deploy/README.md) | Local Compose stack |
| [`tests/e2e/`](tests/e2e/README.md) | Browser journeys |
| `docs/` | Decisions, architecture, policies, runbooks and guides |

## Documents

Authoritative, in this order: [`PRD.md`](PRD.md), the approved decisions below, [`DESIGN.md`](DESIGN.md), [`AGENTS.md`](AGENTS.md). [`TASK.md`](TASK.md) tracks progress and evidence.

As built:

- [Architecture as built](docs/architecture/as-built.md): processes, transactions, realtime, configuration, measured performance, and interpretations that need the owner's confirmation
- [Repository boundaries](docs/architecture/repository-boundaries.md): modules, layers and dependency rules
- [Canonical audit catalog](docs/architecture/audit-catalog.md)
- [Threat model and data inventory](docs/security/threat-model.md)
- [Runbooks](docs/runbooks/README.md)
- [Panduan pengguna](docs/guides/panduan-pengguna.md)

Decisions:

- [ADR-0001: Go Backend Toolchain](docs/adr/0001-go-backend-toolchain.md)
- [ADR-0002: Frontend Toolchain](docs/adr/0002-frontend-toolchain.md)
- [ADR-0003: Browser Authentication and Session Topology](docs/adr/0003-browser-authentication-session-topology.md)
- [ADR-0004: SSE Realtime Transport and Redis Launch Scope](docs/adr/0004-sse-realtime-and-redis-scope.md)
- [ADR-0005: Free Local Development Baseline and Deferred Production Providers](docs/adr/0005-free-local-development-and-deferred-production.md)
- [ADR-0006: Security Refresh and MVP Additions](docs/adr/0006-security-refresh-and-mvp-additions.md)
- [`QUEUE_POLICY_V1`](docs/product-decisions/queue-policies.md), [`PRIVACY_POLICY_V1`](docs/policies/data-retention.md), [`CHANNEL_POLICY_V1`](docs/product-decisions/channels.md)
- [Open Questions Register](docs/architecture/open-questions-register.md)
