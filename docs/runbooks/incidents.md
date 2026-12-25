# Incidents

## Where to look

| Source | Local address |
|---|---|
| Liveness, readiness | `https://antrein.localhost/healthz` is not published. Use `docker compose --file deploy/compose.yaml ps`, which shows the readiness of each container |
| Metrics | Port 9090 of the `api` and `worker` containers, inside the Compose network only |
| Logs | `make logs`. Every line has a `requestId`; error screens show the same number |

## Signals

Suggested alerts. Thresholds need a review with real traffic.

| Signal | Meaning | Customer impact | First step |
|---|---|---|---|
| `antrein_db_up == 0`, readiness fails | PostgreSQL unreachable or wrong schema version | Nothing can be booked or called. Pages keep the last data and mark it as old | Check the `postgres` container, then `ctl migrate version` |
| `antrein_outbox_oldest_seconds > 5` for one minute | Worker stopped or too slow | Updates arrive through polling, alerts are late | Check the `worker` container; restart it. Waiting events are delivered afterwards |
| `antrein_outbox_dead_letters > 0` | One event fails repeatedly | One alert or live update missing | [Dead letters](data-operations.md#dead-letters) |
| `antrein_stream_rejections_total{reason="process"}` rises | Limit of open streams reached | Pages poll every three seconds | Raise `SSE_MAX_CONNECTIONS` after checking memory and connections |
| Share of `5xx` in `antrein_http_requests_total` over 1 % for five minutes | Program error or overload | Depends on the route label | Search the log for the `requestId` |
| 95th percentile of `antrein_http_request_seconds` over 0.5 s | Database slow or overloaded | Slow pages | `pg_stat_activity`, long transactions |
| `antrein_login_total{outcome="failed"}` or `antrein_rate_limited_total` jumps | Password guessing or abuse | Staff at that address may be limited | Audit log, action `auth.login_failed` |
| `antrein_refresh_reuse_total` rises | A session token was used twice, possibly stolen | That session has ended | Ask the person, reset the password |
| `antrein_retention_last_success_timestamp` older than one day | Deletion job fails | Personal data is kept too long | Worker log, then `ctl retention` |
| `antrein_audit_failures_total` rises | An audit record could not be written, so the change it belongs to was rolled back | The action with that label fails | Search the log for `audit` and the `requestId`; check disk space and the grants on `audit_logs` |
| `antrein_queue_unsettled_tickets > 0` after closing | Customers checked in but were never called | None any more | A Supervisor cancels the tickets with a reason |

## The system is down during opening hours

There must be only one queue at any time.

1. The supervisor announces the outage. Nobody books or registers new customers.
2. Read the last called numbers from any screen that is still open. Displays and counters keep the last data and show its time.
3. Serve customers in the order of their existing numbers. Everybody can see their number on their own ticket page or screenshot. Write down number, counter and time.
4. Do not hand out paper numbers that look like Antrein numbers. Customers without a number wait until the system is back.
5. When the system is back, call the numbers served meanwhile in the application and complete them, starting with the lowest. Then open registration again.

## A ticket link was disclosed

A Supervisor opens the ticket, checks the identity of the customer, and chooses "Buat tautan tiket baru". The old link stops working at once.

## A staff account is compromised

An administrator sets the account to inactive under "Pengguna". All its sessions end at once. Review its actions in the audit log.

## Personal data may have leaked

Stop the exposure, preserve the audit log, and inform the privacy owner immediately. `PRIVACY_POLICY_V1` sets the notification duties. The owner and the contact list must be named before real data is used.
