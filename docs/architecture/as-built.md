# Architecture as Built

This document describes the MVP that is in the repository. [`DESIGN.md`](../../DESIGN.md) holds the design, the [ADRs](../adr/README.md) hold the decisions, and [`repository-boundaries.md`](repository-boundaries.md) holds the module rules. When this document and the code differ, the code is right and this document has a defect.

## Processes

```text
browser ── HTTPS ── Caddy ─┬─ /api/*  → API (Go)      ─┐
                           └─ other   → Next.js        │
                                                        ├─ PostgreSQL 18
                                        worker (Go)   ─┘
```

| Process | Work | Database role |
|---|---|---|
| `api` | REST, event streams, authentication | `antrein_api`: no DDL, cannot change or delete audit records or queue history |
| `worker` | Outbox delivery, check-in deadlines, restore windows, estimates, alert expiry, retention | `antrein_worker`: no DDL, may delete expired data |
| `antreinctl` | Migrations, first administrator, seed, dead letters, retention on demand | Schema owner; never runs in a serving container |
| Next.js | Pages only. It has no database access and holds no session | None |

Both Go processes are safe to restart at any time. They hold no queue state in memory.

## Data

Five migrations in `backend/migrations` create 28 tables. The important rules live in constraints, not only in code:

| Rule | Enforced by |
|---|---|
| A queue number is unique per service and visit date | Unique key on service, date and sequence |
| One active ticket per phone, service and date | Partial unique index over the phone digest and the active statuses |
| One open session per counter and per officer | Partial unique indexes |
| One called or serving ticket per counter session | Partial unique index |
| Only the nine statuses of the PRD exist | Check constraint |
| Audit records and queue events are append-only | Table grants |

Times are stored in UTC. The visit date, opening hours and the daily reset use the time zone of the location. Both processes embed the time zone database.

Names, phone numbers, custom answers and internal notes are encrypted with AES-256-GCM. Phone search and duplicate detection use an HMAC digest with a separate key. Ticket links hold 256 random bits, of which only a digest is stored.

## Critical transactions

Every transaction retries only on a serialization failure or a deadlock, at most four times.

When a client disconnects, the statement that is running gets one second to finish and an open transaction is rolled back. The database connection survives. Without this rule every closed page would cost one connection, and two clients that kept canceling cut the throughput of twelve others from about 1,400 to 55 requests per second; now it stays near 940. Such requests are logged with status 499, not as server errors.

**Booking** (`queues/app`, online and walk-in)

1. Claim the idempotency key. The same key and body replays the first answer; the same key with another body is refused.
2. Create and lock the `queue_sequences` row of the service and date. All bookings of that day now run one after another.
3. Check schedule, registration window, duplicate and remaining capacity under the lock.
4. Take the next number, then insert the ticket, event, audit record, outbox event and stored answer.

A refused booking rolls back and uses no number.

**Call next**

1. Lock the officer's open session and check that it has no active ticket.
2. Select the oldest `CHECKED_IN` ticket of the counter's services with `FOR UPDATE SKIP LOCKED`.
3. Change it to `CALLED` with an expected-status condition and write call, event, audit record and outbox event.

Two officers who press the button together receive different tickets.

**Every other transition** goes through one state machine in `queues/domain` and one guarded update. No endpoint accepts a status.

## Events and realtime

1. A mutation writes an outbox event in its own transaction.
2. The worker claims due events every 500 ms, updates the alerts and writes `realtime_events` for the affected ticket, location and display.
3. The API reads new `realtime_events` every 400 ms and sends hints to the open streams.
4. The browser reads the REST resource after a hint. It never renders the content of a hint.

A failed event is retried with a growing delay of up to five minutes and becomes a dead letter after eight attempts. If an event waits longer than two seconds, the API ends the streams and browsers poll every three seconds until the worker has caught up.

## Estimates

`ahead` counts earlier tickets that can still be called before this one. For a checked-in ticket these are earlier checked-in tickets; for a booked ticket, earlier booked tickets count too.

The duration is the median of the last 20 completed services within 14 days. With fewer than five samples it is the configured duration. The wait is `ahead × duration ÷ active counters`. Without an active counter there is no estimate, only the flag `NO_ACTIVE_COUNTER`.

## Configuration

`backend/internal/platform/config` validates all variables at start and reports every problem at once, without printing values.

| Variable | Default | Notes |
|---|---|---|
| `DATABASE_URL`, `PUBLIC_APP_URL` | none | Required. The public URL must be an HTTPS origin |
| `SESSION_TOKEN_PEPPER`, `CSRF_SECRET`, `FIELD_ENCRYPTION_KEY`, `PII_DIGEST_KEY`, `PUBLIC_TOKEN_KEY`, `CHECK_IN_QR_KEY`, `DELETION_LEDGER_KEY` | none | Required. 32 random bytes each, base64, all different |
| `APP_ENV` | `production` | `development`, `test`, `staging` or `production` |
| `HTTP_ADDR`, `METRICS_ADDR` | `:8080`, off | Metrics and probes have their own listener; never publish it |
| `TRUSTED_PROXY_CIDRS` | empty | Only these peers may set the client address |
| `DATABASE_MAX_CONNS`, `DATABASE_STATEMENT_TIMEOUT` | 20, `10s` | Per process |
| `SESSION_ACCESS_TTL`, `SESSION_REFRESH_IDLE_TTL`, `SESSION_ABSOLUTE_TTL` | `15m`, `30m`, `12h` | May only be shortened |
| `SSE_HEARTBEAT_INTERVAL`, `SSE_MAX_CONNECTIONS`, `REALTIME_POLL_INTERVAL` | `15s`, 2000, `400ms` | |
| `WORKER_INTERVAL`, `RETENTION_INTERVAL` | `500ms`, `1h` | |
| `LOG_LEVEL`, `LOG_FORMAT`, `SHUTDOWN_GRACE_PERIOD` | `info`, `json`, `15s` | |
| `RATE_LIMIT_ENABLED` | `true` | Can be disabled only in development and test |

`REDIS_ENABLED=true` is refused: this release has one realtime replica, as ADR-0004 decided for the launch. Rate limits are counted in the memory of the API process for the same reason. A second API replica needs the Redis design of ADR-0004 first.

## Measured performance

`make load` on 2026-12-26, on a laptop with an Intel i7-10610U that ran PostgreSQL, API, worker and all clients: 1,000 active tickets at one location, 89,000 finished tickets of the past 89 days, 960 polling clients, 110 open streams and 2 officers.

| Operation | p50 | p95 | PRD floor |
|---|---:|---:|---:|
| Read a ticket | 4.5 ms | 9.6 ms | 500 ms |
| Read availability | 4.5 ms | 9.0 ms | 500 ms |
| Call next | 6.4 ms | 15.0 ms | none |
| Call visible on a display | 0.48 s | 0.79 s | 5 s |
| Book, 50 at once for one service day | 214 ms | 512 ms | none |
| Report of 90 days, 90,000 tickets | 341 ms | 348 ms | none |

No number was duplicated or skipped, no ticket was called twice, and apart from the report no query read the whole ticket table. The test fails if one does, because such a query slows down as history grows. These numbers show that the design meets the PRD floors on one machine. They are not a capacity statement for production, whose infrastructure is not chosen (ARCH-005).

`speed.spec.ts` measures the customer pages in Chrome on a simulated phone: 1.6 Mbit/s, 150 ms latency, a quarter of the processor speed and an empty cache. The value is the time until the largest element is visible.

| Page | Slowest of four runs | PRD goal |
|---|---:|---:|
| Start | 0.98 s | 3 s |
| Services | 2.03 s | 3 s |
| Booking form | 2.02 s | 3 s |
| Ticket | 2.23 s | 3 s |
| Public display | 0.92 s | 3 s |

## Report measures

| Measure | Definition |
|---|---|
| Wait | Check-in to start of service |
| Service duration | Start to completion of service |
| Estimate error | Distance, early or late, between the call time estimated at check-in and the first call. Tickets that checked in while no counter was open have no estimate and do not count |
| No-show rate | `NO_SHOW` divided by `COMPLETED` plus `NO_SHOW`; waiting tickets do not count |
| Utilization | Used capacity divided by the capacity of each service day |

A measure without a sample is empty, not zero. The page and the CSV file read the same query.

## Interpretations that need the owner's confirmation

The PRD and `QUEUE_POLICY_V1` leave these points open. The code uses the narrowest reading.

| Topic | Behavior now |
|---|---|
| Checked-in tickets left at closing time | They stay `CHECKED_IN`, because the policy names no transition. The metric `antrein_queue_unsettled_tickets` reports them and a Supervisor cancels them with a reason |
| The five-minute call window passes before three calls | The officer cannot skip; a Supervisor skips with a reason |
| Reassignment | Only a `CALLED` ticket, only to a free counter that serves its service |
| `NO_SHOW` by staff | Only after one restore. The worker settles all other cases |
| Walk-in registration before its check-in window | The ticket is `BOOKED`; staff check the customer in when the window opens |
| Full names and phone numbers | No screen shows them. `PRIVACY_POLICY_V1` requires a support case process that does not exist yet |
| Custom fields | Choice, number and yes/no only, with a stated purpose. Free text could collect health data |
| Reports of an officer | Own work only |
| Hours that a daylight-saving change skips or repeats | Go picks one of the two possible instants. Indonesian zones never change their clocks; a location in another zone needs a decision first |
| Small groups in reports | Only the retained daily aggregates suppress counts below ten |
| Schedule | One opening window per weekday and service |
