#!/bin/sh
# Runs the API, worker and Next.js on the host behind the local HTTPS proxy.
# Ctrl+C stops all three; "make dev-down" stops PostgreSQL and the proxy.
set -eu
cd "$(dirname "$0")/.."
docker compose --file deploy/compose.dev.yaml up --detach --wait

set -a
. deploy/.env
APP_ENV=development
PUBLIC_APP_URL=https://antrein.localhost
LOG_FORMAT=text
TRUSTED_PROXY_CIDRS=127.0.0.1/32
GOTOOLCHAIN=auto
NEXT_TELEMETRY_DISABLED=1
set +a
address="127.0.0.1:${DEV_POSTGRES_PORT:-55433}/antrein?sslmode=disable"
owner="postgres://antrein_owner:$POSTGRES_PASSWORD@$address"

(cd backend && go build -o bin/ ./cmd/api ./cmd/worker ./cmd/antreinctl)
DATABASE_URL=$owner backend/bin/antreinctl migrate up
DATABASE_URL=$owner backend/bin/antreinctl seed

pids=""
stop() {
	trap - EXIT INT TERM
	[ -z "$pids" ] || kill $pids 2>/dev/null || true
	wait
}
trap stop EXIT
trap 'exit 130' INT TERM

DATABASE_URL="postgres://antrein_api_login:$API_DB_PASSWORD@$address" HTTP_ADDR=127.0.0.1:18080 METRICS_ADDR=127.0.0.1:18081 backend/bin/api &
pids="$pids $!"
DATABASE_URL="postgres://antrein_worker_login:$WORKER_DB_PASSWORD@$address" METRICS_ADDR=127.0.0.1:18082 backend/bin/worker &
pids="$pids $!"
(cd frontend && exec node_modules/.bin/next dev --hostname 127.0.0.1 --port 13000) &
pids="$pids $!"
echo "Antrein: https://antrein.localhost (restart this script after changing Go code)"
wait
