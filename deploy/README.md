# Deployment

Local, non-production stack under ADR-0005. `SETUP-005` owns PostgreSQL here; Redis is not used. Staging and production definitions stay blocked by ARCH-005.

| File | Purpose |
|---|---|
| `compose.yaml` | Complete stack: PostgreSQL, migration, API, worker, Next.js, Caddy |
| `compose.dev.yaml` | PostgreSQL and Caddy only, for `make dev` |
| `backend.Dockerfile` | One build, three static images without a package manager: `api`, `worker`, `ctl` |
| `frontend.Dockerfile` | Next.js standalone server |
| `Caddyfile` | One HTTPS origin; `/api/*` goes to the API, unbuffered for event streams |
| `postgres/10-roles.sh` | Runtime roles without DDL rights |
| `.env` | Random local secrets, created by `make setup`, never committed |

## Properties

- All published ports are bound to `127.0.0.1`. API, worker, web and metrics are reachable only inside the Compose network.
- Containers run as an unprivileged user with a read-only file system and without capabilities. Caddy may additionally bind port 443.
- Images are pinned by digest.
- The API starts only after the migration has succeeded, and Caddy only when all processes are ready.
- On `SIGTERM`, the API refuses new streams, tells open ones to reconnect and finishes running requests. The worker finishes its current batch; unfinished events are delivered after the restart.
- Caddy writes no access log, because the address of a ticket page is the ticket.

## Certificate

Caddy creates its own authority. `make trust` writes `deploy/local-ca.crt`. In Chrome, open `chrome://certificate-manager`, choose the custom certificates and import the file as a trusted authority. Remove it there when you no longer need it. Without the import the pages work after a warning, except the service worker for browser alerts.

## Ports

If a port is taken, set another one in `deploy/.env`:

| Variable | Default |
|---|---|
| `HTTPS_PORT` | 443; also changes the origin |
| `POSTGRES_PORT` | 55432 |
| `DEV_POSTGRES_PORT` | 55433 |

`make up` and `make dev` both use port 443. Stop one before you start the other.

## Data

`make down` keeps the volumes. `make reset` deletes them. The secrets in `.env` belong to the volume: with new secrets the old names, phone numbers and links cannot be read. Backup and restore: [runbook](../docs/runbooks/backup-restore.md).
