# ADR-0004: SSE Realtime Transport and Redis Launch Scope

- **Status:** Accepted
- **Date:** 2026-08-02
- **Decision owners:** Antrein engineering
- **Related backlog task:** ARCH-004
- **Depends on:** ADR-0001, ADR-0003

## Context and constraints

Antrein needs browser updates for customer tickets, staff dashboards, and public displays. The normal-condition target is for a committed update to be visible within five seconds. The traffic is server-to-browser; all commands and mutations already use REST. Realtime delivery must tolerate disconnects and must never replace PostgreSQL-backed reads or transactional queue rules.

The initial traffic, connection count, deployment provider, and number of production replicas remain unapproved inputs for ARCH-005 and PERF-005. This ADR therefore approves a conservative launch topology with explicit scale triggers and fallback behavior rather than claiming unmeasured capacity.

ADR-0003 makes the browser/API topology same-origin. SSE follows that topology and terminates directly in the Go API behind the shared edge proxy; Next.js is not an SSE relay or competing realtime backend.

## Decision

Use **Server-Sent Events (SSE)** for MVP browser realtime. REST remains the only mutation transport. SSE carries small, privacy-safe notification hints that tell the browser which authoritative REST resource to refetch.

PostgreSQL remains authoritative for tickets, ordering, capacity, counters, sessions, audit history, and durable event history. A dropped, duplicated, delayed, or out-of-order realtime hint must not change correctness.

Redis is not required for the initial launch. The initial non-Redis topology permits one active realtime-serving Go API replica. Redis Pub/Sub becomes required before enabling horizontal realtime fan-out across multiple active SSE-serving replicas, unless a later ADR approves a different measured fan-out mechanism.

## Transport and endpoint contract

The approved same-origin endpoints are:

| Stream | Endpoint | Authorization and scope |
|---|---|---|
| Customer ticket | `GET /api/v1/queues/{publicId}/events` | The unguessable public ticket capability; events are restricted to that ticket. |
| Staff/admin | `GET /api/v1/staff/realtime?locationId=...` | A valid opaque browser session plus backend-enforced permission and location scope. |
| Public display | `GET /api/v1/displays/{locationCode}/events` | Privacy-safe location/display scope; no customer identity or ticket capability is exposed. |

The browser opens these relative URLs from the ADR-0003 same-origin application. Browser CORS remains disabled. Requests with a cross-origin `Origin` or cross-site Fetch Metadata value are rejected even for public streams to reduce resource abuse.

A successful stream uses:

- `Content-Type: text/event-stream; charset=utf-8`;
- `Cache-Control: no-cache, no-transform`;
- no response compression;
- buffering and transformation disabled at the edge, reverse proxy, and CDN;
- an immediate comment or `stream.ready` event followed by a flush;
- Go `http.Flusher` or `http.NewResponseController(...).Flush()` after each complete event block and heartbeat;
- HTTP/2 at the browser-facing edge when supported, with enough negotiated streams for the measured workload.

The Go API owns the SSE handler. It watches `request.Context()` for disconnect/cancellation, uses bounded per-write deadlines, removes the subscription on every exit path, and participates in graceful shutdown. Proxy idle timeouts must be at least 60 seconds and greater than three heartbeat intervals. Generic response write timeouts must not silently truncate long-lived streams.

Each frontend page creates at most one stream for its scope and shares its notifications among widgets. It must close the stream on unmount, sign-out, capability change, or navigation to another scope.

## Event contract and authoritative-state rule

Every durable SSE hint uses the standard fields `id`, `event`, and `data`:

```text
id: 01J...
event: queue.updated
data: {"schemaVersion":1,"eventId":"01J...","scopeVersion":12,"occurredAt":"2026-08-02T03:00:00Z"}

```

The event ID is the stable opaque ID of the PostgreSQL-backed realtime history record. The JSON envelope contains only schema version, event ID, event type where needed, scope version, occurred-at time, and the minimum routing hint already implied by the authorized stream. It does not contain an authoritative queue snapshot.

Allowed browser-facing event families are versioned and privacy-reviewed, including `queue.updated`, `location.updated`, `display.updated`, `service.updated`, `counter.updated`, `stream.ready`, `server.draining`, and `reconcile.required`. Unknown event types are ignored and trigger a safe REST refetch when they imply a version gap.

An SSE message is a notification hint. On every domain update event, the client debounces duplicate hints briefly and performs an immediate authoritative REST refetch. The frontend renders the REST response and its version, not the SSE payload. Older or equal scope versions are ignored after reconciliation; a higher-than-next version is treated as a gap.

No personally identifiable information, phone number, customer name, session credential, public ticket capability, authorization claim, audit payload, or internal database ID may appear in an event payload, Redis channel, Redis payload, metric label, or log. Public-display events use an explicit privacy allowlist.

## Replay and reconnect contract

The server and browser honor `Last-Event-ID`. Native EventSource reconnects may send the header automatically. A manually recreated EventSource keeps only the last validated ID in memory and may send it as a URL-encoded `lastEventId` query parameter because the browser API cannot set custom headers. If both are present they must match; disagreement is rejected and reconciled. The cursor is never persisted in localStorage or used as an authorization credential.

Cursor input is limited to the selected event-ID format and 64 bytes before database lookup. It is never interpolated into SQL.

The replay window is exactly **15 minutes**, with at most **500 events** returned for one reconnect. Events are replayed in deterministic event-ID order only when the cursor belongs to the authorized stream scope and every newer event fits both bounds.

An unknown, malformed, wrong-scope, or expired `Last-Event-ID`, more than 500 pending events, a detected scope-version gap, or unavailable replay history causes `reconcile.required`. The server establishes a new live watermark and the client performs an immediate authoritative REST refetch before treating the stream as current. Reconciliation is a normal recovery path, not a fatal application error.

Each live stream receives a **15-second heartbeat** comment. If no bytes arrive for 35 seconds, the client closes the stale stream, begins polling, and reconnects. Reconnect delay is **1, 2, 4, 8, then 15 seconds**, capped at 15 seconds, with **20% jitter**. A successful connection resets the backoff only after `stream.ready` and the authoritative refetch succeed.

On every reconnect, visibility regain, browser `online` event, sequence gap, or transition from polling to SSE, the client performs an immediate authoritative REST refetch. It never assumes that successful connection establishment proves current state.

## Polling fallback and five-second target

Polling is a required mode, not an optional emergency stub. The client starts **3-second polling** immediately while the SSE stream is connecting, failed, stale, intentionally disabled, rejected for resource limits, or degraded by Redis/proxy failure. Documentation and UI call this **three-second polling**.

Polling uses the same authorized REST read as reconciliation with `ETag` and `If-None-Match`; unchanged state returns `304 Not Modified`. Polls receive up to 10% jitter to avoid synchronization, perform only one request at a time, pause while the browser is offline, and perform an immediate read on online/focus/visibility recovery. Retryable read failures use bounded backoff up to 30 seconds and show a disconnected/stale-data state.

The normal-condition service objective is:

- outbox-to-realtime-history materialization and local/Redis fan-out p95 no more than two seconds after commit;
- stable-stream event plus REST reconciliation visible within five seconds of commit;
- polling fallback detection within one three-second interval plus a read API p95 below 500 ms, satisfying the five-second update target under the PRD baseline.

These are measured SLOs, not proof of untested capacity. PERF-005 must load-test stable SSE, reconnect storms, PostgreSQL polling, proxy behavior, and Redis degradation at approved traffic. Breaching the target raises an alert but never makes the event payload authoritative.

## PostgreSQL outbox and delivery flow

Every relevant queue/counter/service mutation writes a domain event to the PostgreSQL transactional outbox in the same transaction as the authoritative state change. The mutation commits without waiting for a browser, Redis, or an external provider.

An idempotent outbox consumer:

1. claims a bounded batch;
2. creates a privacy-safe row in PostgreSQL realtime history using the outbox event ID as a unique deduplication key;
3. records scope and scope version separately from the public-safe payload;
4. makes the row visible before any ephemeral publication;
5. then invokes the configured fan-out adapter: no ephemeral publish when Redis is disabled, or Redis Pub/Sub after the durable insert when Redis is enabled.

With `REDIS_ENABLED=false`, the one active realtime-serving Go API replica tails new realtime-history rows with a bounded cursor/poll interval no greater than 500 ms and fans them to its local in-memory subscribers. It resumes from PostgreSQL after restart. Duplicate outbox processing or ephemeral publication is tolerated; unique event IDs, idempotent history insertion, and scope versions make handling safe.

Realtime history is retained for the 15-minute replay window. Cleanup delay may retain rows longer, but the API refuses replay older than 15 minutes. The pending privacy/retention decision may impose a shorter safe payload or stricter deletion process but may not remove the required reconciliation path.

The in-memory hub is bounded, non-authoritative, and uses a small per-connection output buffer. A slow client is disconnected and moved to reconciliation/polling rather than blocking outbox consumption or dropping unbounded messages into memory.

## Redis launch scope

The default launch setting is `REDIS_ENABLED=false`. Redis is not a dependency of health/readiness, login, queue mutations, queue reads, the outbox, replay history, or one-replica SSE.

The deployment has two approved choices:

1. **Initial/simple topology:** one active realtime-serving Go API replica, local in-process fan-out from PostgreSQL realtime history, with normal process restart and client replay/refetch/polling recovery.
2. **Horizontal realtime topology:** two or more active SSE-serving API replicas require Redis Pub/Sub so a committed hint reaches the local subscribers on every replica. ARCH-005 must provision, secure, observe, and test Redis before enabling this mode.

Horizontal REST capacity may be separated from the single realtime endpoint by routing, but a load balancer must not distribute SSE across multiple active fan-out nodes while Redis is disabled. Sticky sessions alone do not solve event distribution and are not accepted as the fan-out mechanism.

Redis Pub/Sub has at-most-once delivery. It is deliberately used only for low-value, already-committed hints. PostgreSQL realtime history supplies bounded replay and REST supplies truth; Redis Streams are therefore unnecessary for MVP.

Redis never stores authoritative queue state and must not provide distributed locks for queue allocation, capacity, call-next, counter ownership, sessions, audit, idempotency truth, or outbox ownership. PostgreSQL constraints, transactions, and row locks remain the correctness controls.

Scale triggers for enabling Redis are any approved multi-replica SSE topology, measured saturation of the single realtime process, inability to meet the five-second SLO at tested concurrency, or availability requirements that require more than one active SSE node. Provider and sizing choices remain ARCH-005 work.

## Redis outage behavior

When Redis is enabled, a subscriber disconnect, failed health check, or publish-path outage switches realtime to explicit degraded mode:

1. existing SSE nodes emit `reconcile.required` when possible and close affected streams;
2. the multi-replica SSE endpoint returns `503 REALTIME_DEGRADED` with a bounded `Retry-After` while fan-out is unsafe;
3. clients immediately refetch and use three-second polling;
4. queue mutations continue against PostgreSQL and committed outbox events continue to be materialized in realtime history;
5. API and worker readiness remain healthy unless PostgreSQL or another authoritative dependency fails;
6. Redis errors and fallback traffic are metered and alerted without logging payloads or credentials.

After Redis recovers, clients reconnect with jitter, replay no more than the approved window/limit, and perform mandatory reconciliation. The server never claims delivery merely because Redis accepted a Pub/Sub publish. Lost Pub/Sub messages are expected failure semantics.

If Redis fails in the one-replica topology, it has no effect because it is disabled and unused. If operations cannot provide safe polling load during a horizontal Redis outage, the deployment must reduce to one active realtime node or shed SSE with polling and explicit stale-state UI; it must not fail queue mutations merely to preserve push updates.

## Security, privacy, and resource controls

- The streams are same-origin HTTPS routes under ADR-0003; no wildcard or credentialed cross-origin SSE policy is introduced.
- Public ticket streams validate the unguessable ticket capability and never accept an internal ID or queue number as authorization.
- Staff streams validate the opaque access session, permission, and exact location at connection time. They are capped at access expiry; session/user/role/location revocation disconnects matching local streams, and missed control hints are caught by a database recheck at least every 30 seconds.
- Display streams expose only the approved public-display allowlist and never names, phone numbers, or private service data.
- Replay queries re-authorize the requested cursor and scope; knowing an event ID grants no access.
- Logs record request ID, safe stream class, outcome, duration, and counts; URL ticket capabilities, cookies, payloads, and user data are redacted or irreversibly hashed where aggregation is required.
- Connection opening is rate-limited. Initial safety limits are 4 concurrent streams per public ticket capability, 3 per staff session, 10 per display location code, and 2,000 live streams per Go API replica. Limits are configuration with these fail-safe defaults, not capacity claims.
- A scope-limit rejection returns `429` with `Retry-After`; a process-cap rejection returns `503` with `Retry-After`. Both cause REST polling, not a blank or falsely current screen.
- Per-connection queue depth is at most 32 hints. A full queue disconnects that client for reconciliation instead of blocking publishers.
- Event payloads and IDs have strict size/type limits. New event fields or types require privacy and compatibility review.
- Graceful deployment sends `server.draining`, flushes, stops accepting new streams, and closes within a bounded drain period; clients refetch and reconnect.

PERF-005 must lower or raise process limits only with memory, file-descriptor, PostgreSQL pool, proxy, and reconnect-storm evidence. HTTP/2 is required at deployed edges where feasible because browser HTTP/1.1 connection limits make multiple-tab SSE unreliable.

## Failure matrix

| Failure | Browser behavior | Server behavior | Correctness result |
|---|---|---|---|
| Stable SSE event | Debounce and refetch REST | Flush safe hint | PostgreSQL response is rendered. |
| Network/proxy disconnect | Poll immediately; reconnect with backoff/jitter | Release resources via request context | No state loss; UI marks stale on read failure. |
| Missing heartbeat for 35 seconds | Close, poll, reconnect | Observe disconnect eventually | Polling closes the silent-gap window. |
| Unknown/expired/wrong-scope cursor | Handle `reconcile.required`; immediate refetch | Skip replay; set live watermark | No unauthorized or incomplete replay. |
| More than 500 missed events | Reconcile instead of replaying backlog | Bound query and memory | Current REST state replaces intermediate hints. |
| Outbox worker delay | Poll authoritative state; show stale indicator if reads fail | Alert when two-second fan-out SLO is breached | Mutation remains committed. |
| Go SSE process restart | Poll, reconnect, replay/refetch | Resume history cursor from PostgreSQL | In-memory hints may vanish; truth does not. |
| Slow browser | Refetch after disconnect | Drop bounded client queue and close | One client cannot block fan-out. |
| Redis outage in horizontal mode | Refetch and three-second polling | Close/degrade SSE; continue DB/outbox work | Queue behavior remains available and correct. |
| PostgreSQL outage | Show unavailable/stale, never claim success | Fail authoritative reads/mutations closed | Redis/SSE cannot invent state. |
| Session or permission revoked | Staff UI signs out/loses scope | Disconnect stream and reject reconnect | Long-lived connection cannot retain access indefinitely. |
| Process connection cap reached | Poll with jitter | `503` + `Retry-After` | Controlled degradation without false freshness. |

## Verification requirements

Implementation tasks must prove:

1. SSE headers, UTF-8 framing, named events, event IDs, flush behavior, 15-second heartbeat, disconnect cleanup, and graceful drain with real Go HTTP handlers.
2. Same-origin authorization and privacy scoping for public ticket, staff location, and display endpoints, including negative cross-scope tests.
3. Safe event envelopes contain no PII, secrets, internal IDs, or authoritative snapshots.
4. Replay succeeds in order inside 15 minutes and 500 events; malformed, unknown, expired, wrong-scope, overflow, and gap cursors emit `reconcile.required` without leaking existence.
5. Every live event, reconnect, and gap causes authoritative REST reconciliation; duplicate/out-of-order hints cannot roll state backward.
6. Three-second conditional polling starts during connection/degradation, meets the normal five-second target, and shows offline/stale states.
7. PostgreSQL outbox/history survives worker/API restarts and duplicate processing.
8. `REDIS_ENABLED=false` starts and passes all correctness tests without a Redis process.
9. Redis Pub/Sub distributes hints to every active SSE replica when enabled; message loss and Redis outage force polling while queue mutations remain available.
10. Connection caps, slow-client queue overflow, reconnect storms, proxy buffering, HTTP/2, file descriptors, memory, PostgreSQL pools, and p95 delivery are load-tested before pilot.
11. Staff access expiry and revocation close active streams and reject replay/reconnect.
12. Logs, metrics, traces, Redis channels, and event payloads pass a privacy/secret review.

Required operational metrics include active streams by safe class, opens/closes, connection duration, heartbeat failures, reconnects, replay count, reconciliation reasons, event lag, outbox lag, polling fallback rate, Redis subscriber health, Pub/Sub publish errors, slow-client drops, limit rejections, and end-to-end commit-to-visible latency.

## Alternatives considered

### WebSocket

Rejected for MVP. Antrein currently needs one-way server-to-browser notifications and keeps mutations in REST. WebSocket adds bidirectional protocol, connection state, authorization refresh, proxy, and operational complexity without an approved bidirectional use case. A later ADR may add it only for a demonstrated requirement.

### Polling only

Rejected as the primary transport because it adds continuous read load and slower average update visibility. It remains a complete correctness-preserving fallback.

### Require Redis at launch

Rejected. It adds provider, credentials, cost, monitoring, backup expectations, and an outage mode before traffic or horizontal fan-out proves the need. The approved one-realtime-replica topology works without it.

### Redis Streams as durable event truth

Rejected. PostgreSQL transactional outbox and realtime history already provide durability and replay. Redis Pub/Sub is intentionally ephemeral; adding a second durable log would create ownership and retention complexity.

### PostgreSQL `LISTEN/NOTIFY` as the fan-out contract

Rejected for MVP as the publicized fan-out/replay mechanism. It can deliver commit-time hints to connected listeners but is not the retained replay history, introduces dedicated connection/notification-queue operations, and does not remove the need for PostgreSQL history and REST reconciliation. A later measured ADR may use it only as another non-authoritative wake-up hint.

### SSE through Next.js route handlers

Rejected. The edge already routes `/api/v1` to Go, and relaying long-lived streams through Next.js adds another buffering, timeout, resource, and failure layer. Next.js consumes SSE but does not issue or proxy it.

## Consequences

Positive consequences:

- MVP uses the simplest standard browser transport for one-way updates.
- Queue correctness and availability do not depend on SSE or Redis.
- Replay, reconciliation, polling, and Redis failure behavior are testable and bounded.
- Launch can omit Redis, while the horizontal scaling trigger is explicit.
- Event privacy is safer because browser events are tiny, scoped hints.

Costs and tradeoffs:

- Clients perform REST reads after notifications, increasing read traffic in exchange for correctness.
- One active realtime replica is a launch constraint while Redis is disabled.
- The outbox consumer, realtime history, in-memory hub, polling state machine, and observability still require careful implementation.
- Native EventSource has limited request customization, so manual reconnect state and cursor handling need tests.
- HTTP/1.1 browser connection limits and proxy buffering require deployment verification.
- Realtime can be temporarily delayed during worker, proxy, process, Redis, or network failures; the UI must communicate stale/disconnected state.

## References

- [WHATWG HTML — Server-sent events, reconnect processing, and Last-Event-ID](https://html.spec.whatwg.org/multipage/server-sent-events.html)
- [MDN — Using server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events)
- [MDN — EventSource](https://developer.mozilla.org/en-US/docs/Web/API/EventSource)
- [Go `net/http` — Flusher and response streaming](https://pkg.go.dev/net/http#Flusher)
- [Redis documentation — Pub/Sub and at-most-once delivery](https://redis.io/docs/latest/develop/pubsub/)
- [PostgreSQL documentation — NOTIFY](https://www.postgresql.org/docs/current/sql-notify.html)
- [PRD.md](../../PRD.md)
- [AGENTS.md](../../AGENTS.md)
- [DESIGN.md](../../DESIGN.md)
- [ADR-0001](0001-go-backend-toolchain.md)
- [ADR-0003](0003-browser-authentication-session-topology.md)
