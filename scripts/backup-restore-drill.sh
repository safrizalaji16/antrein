#!/bin/sh
# Rehearses the restore procedure of docs/runbooks/backup-restore.md on the local
# stack: dump, restore into a scratch database, replay the deletion job, compare.
# It proves the mechanics only; ADR-0005 has no durable backup.
set -eu
cd "$(dirname "$0")/.."
. deploy/.env
compose="docker compose --file deploy/compose.yaml"
scratch=antrein_restore_drill
sql() { $compose exec -T postgres psql --username antrein_owner --dbname "$1" --no-align --tuples-only --quiet --set ON_ERROR_STOP=1 --command "$2"; }

existing=$(sql postgres "SELECT count(*) FROM pg_database WHERE datname = '$scratch'")
if [ "$existing" != 0 ]; then
	echo "database $scratch already exists; inspect it and drop it before the drill" >&2
	exit 1
fi
counts="SELECT 'schema ' || (SELECT version FROM schema_migrations) || ', tickets ' || (SELECT count(*) FROM queue_tickets) || ', events ' || (SELECT count(*) FROM queue_events) || ', audit ' || (SELECT count(*) FROM audit_logs) || ', users ' || (SELECT count(*) FROM users)"

started=$(date +%s)
sql postgres "CREATE DATABASE $scratch"
trap 'sql postgres "DROP DATABASE $scratch WITH (FORCE)"' EXIT
before=$(sql antrein "$counts")
$compose exec -T postgres sh -c "pg_dump --username antrein_owner --format custom antrein | pg_restore --username antrein_owner --dbname $scratch --exit-on-error"
after=$(sql antrein "$counts")
restored=$(sql "$scratch" "$counts")
echo "source:   $before"
echo "restored: $restored"
if [ "$restored" != "$before" ] && [ "$restored" != "$after" ]; then
	echo "the restored database differs from its source, which now has: $after" >&2
	exit 1
fi

# A restored copy may contain data that was already deleted, so the deletion job
# runs before anyone may use it.
$compose run --rm --env DATABASE_URL="postgres://antrein_owner:$POSTGRES_PASSWORD@postgres:5432/$scratch?sslmode=disable" ctl retention
writable=$(sql "$scratch" "SELECT has_table_privilege('antrein_api', 'audit_logs', 'UPDATE') OR has_table_privilege('antrein_api', 'audit_logs', 'DELETE')")
if [ "$writable" != f ]; then
	echo "the audit log is not append-only in the restored database" >&2
	exit 1
fi
echo "restore drill passed in $(($(date +%s) - started)) s"
