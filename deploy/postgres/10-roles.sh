#!/bin/sh
# Runs once, when the data volume is empty. The migrations grant privileges to the
# group roles; the login roles only inherit them, so the processes can never run DDL.
set -eu
psql --set ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
	--set api_password="$API_DB_PASSWORD" --set worker_password="$WORKER_DB_PASSWORD" <<'SQL'
CREATE ROLE antrein_api NOLOGIN;
CREATE ROLE antrein_worker NOLOGIN;
CREATE ROLE antrein_api_login LOGIN PASSWORD :'api_password' IN ROLE antrein_api;
CREATE ROLE antrein_worker_login LOGIN PASSWORD :'worker_password' IN ROLE antrein_worker;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
SQL
