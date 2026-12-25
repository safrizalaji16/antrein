# Antrein Technical Design

## 1. Document Overview

### Purpose

This document defines an implementation-ready technical design for Antrein, the web-based online queue application. It translates product requirements into module boundaries, data constraints, transaction designs, APIs, security controls, frontend behavior, deployment topology, and verification requirements.

### Audience

Backend and frontend engineers, database engineers, QA engineers, operators, security reviewers, product stakeholders, and AI coding agents working in this repository.

### Related documents and authority

1. [`PRD.md`](./PRD.md) is the primary source of product scope, behavior, business rules, and MVP acceptance criteria.
2. [`AGENTS.md`](./AGENTS.md) defines approved engineering rules, constraints, and working procedures.
3. This document proposes technical details within those boundaries. If it conflicts with `PRD.md`, the PRD wins. If an engineering recommendation is not yet approved, it remains a recommendation rather than a product requirement.

### Status

**Draft technical design for MVP implementation.** Aside from this `DESIGN.md`, the repository currently contains only `README.md`, `PRD.md`, and `AGENTS.md`; no source code, dependency manifests, migrations, API contract, or deployment configuration exists yet.

### Decision labels

- **Confirmed requirement/decision:** explicitly supported by `PRD.md`, `AGENTS.md`, or another approved repository artifact.
- **Selected design:** the concrete approach specified by this draft; it becomes binding when this design is approved.
- **Recommendation:** a preferred approach that still needs approval or repository bootstrap validation.
- **Assumption:** a temporary premise needed to make progress; it must be verified before dependent behavior ships.
- **Open question:** unresolved; agents must not silently convert it into product behavior.

### Confirmed assumptions

- Backend: Go.
- Frontend: Next.js with Tailwind CSS.
- Database and authoritative queue state: PostgreSQL.
- Architecture: modular monolith for MVP.
- Customers can book without an account and can join before arriving.
- Online and walk-in tickets share one sequence.
- A ticket belongs to one customer, location, service, and service date.
- Location timezones control service dates, schedules, booking cutoffs, and daily sequence reset.
- MVP UI language is Indonesian.
- Customer check-in is on-site; remote check-in is excluded.
- Realtime delivery may use SSE or WebSocket and must have polling fallback.

### Known constraints

- Lateness, recall count, priority eligibility, check-in mechanism, booking horizon, capacity sharing, and retention policies remain configurable or unresolved.
- Main customer pages target three-second loading on a normal mobile connection.
- Read API target is p95 below 500 ms, excluding third parties.
- Status changes should reach clients within five seconds under normal conditions.
- Initial capacity target is at least 1,000 active tickets per location per day.
- MVP availability target is 99.5% monthly.
- Full offline operation is not an MVP capability.

### Open technical questions

The blocking and non-blocking questions are consolidated in [Section 42](#42-open-technical-questions). No unresolved policy is silently fixed by this design.

## 2. System Summary

Antrein lets a customer select a location, service, and visit date; review availability and an estimated wait; submit minimal identity and consent data; receive an unguessable digital ticket; check in on-site; and track the queue until service completes. The customer may cancel while the ticket is eligible.

Staff authenticate, open a counter session, register walk-ins, call the next eligible ticket, recall, skip with a reason, start service, and complete service. Supervisors monitor assigned locations, handle approved interventions, and review performance. Administrators manage locations, services, schedules, exceptions, capacity, counters, internal users, and reports. A public display shows only queue numbers and counters.

The MVP covers guest booking, digital tickets, on-site check-in, realtime tracking, staff processing, shared online/walk-in numbering, core administration, public displays, basic reports, audit logs, security, monitoring, and backup readiness.

Critical technical concerns are:

- **Queue number uniqueness:** enforce transactionally and with database constraints.
- **Queue ordering correctness:** deterministic FIFO among eligible checked-in tickets unless an approved priority policy applies.
- **Concurrency safety:** serialize capacity/number allocation and lock candidate tickets during call-next.
- **Realtime updates:** deliver quickly, tolerate disconnects, and reconcile from PostgreSQL.
- **RBAC:** enforce role, permission, resource, and location scope on the backend.
- **Auditability:** record critical status and administrative changes with actor and before/after values.
- **Timezone correctness:** derive business dates from the configured location timezone, never server-local time.
- **Operational reliability:** preserve state across restarts, make retries idempotent, observe failures, and restore backups.

## 3. Design Goals

- Guarantee no duplicate queue number within location, service, prefix, and service date.
- Guarantee that one queue ticket is claimed by at most one concurrent counter operation.
- Preserve all committed queue state across process, container, Redis, and worker restarts.
- Use PostgreSQL as the authoritative source for tickets, ordering, counters, transitions, capacity, audit, and durable events.
- Deliver realtime updates through SSE with fallback polling and authoritative refetch.
- Keep MVP deployment and operations simple through a modular monolith and a small number of deployable processes.
- Support multiple locations, services, compatible counters, schedules, and IANA timezones.
- Keep transport code thin; domain and application services own business behavior and transaction boundaries.
- Make transitions, availability, ordering, timezone rules, and permissions independently testable.
- Keep module interfaces explicit so integrations or high-load components can be extracted later without preemptive microservices.
- Make sensitive changes attributable and immutable to ordinary users.
- Fail closed for queue mutations when authoritative storage is unavailable.

## 4. Non-Goals

The MVP does not include:

- Native Android or iOS applications.
- Online payment processing.
- Paid WhatsApp or SMS integrations; email delivery is also post-MVP unless explicitly approved.
- Physical kiosks or thermal-printer integration.
- Precise appointment time slots.
- Machine-learning-based priority or wait prediction.
- CRM, ERP, HIS/medical-record, POS, or other enterprise-system integrations.
- Languages other than Indonesian in the UI.
- Loyalty programs or permanent customer profiles.
- SSO, SaaS multi-organization tenancy, or multi-region active-active deployment.
- Full offline queue processing.
- A distributed microservice architecture.
- Advanced white-labeling, advanced analytics, or historical optimization.

Browser notifications, QR check-in, CSV export, schedule exceptions, and voice calls are PRD Should-haves, not reasons to expand the Must-have implementation uncontrollably.

## 5. Architecture

### Selected architecture

Use a **modular monolith** with three deployable processes from one repository:

1. Go API process.
2. Go background worker process sharing the same application/domain packages.
3. Next.js frontend process serving customer, staff, admin, and display routes.

PostgreSQL stores authoritative state. Redis is optional and non-authoritative. The API remains stateless except for active network connections, allowing horizontal replication.

This design is appropriate because the MVP has strongly transactional operations spanning queues, counters, capacity, audit, and events. Keeping those operations in one codebase and PostgreSQL transaction reduces distributed consistency failure modes and operational burden.

### Modules and dependency direction

Modules are authentication, users/RBAC, locations, services, schedules/holidays, counters, queues, notifications, reports, audit logs, realtime, and platform infrastructure. Within a module:

```text
HTTP/SSE transport -> application service -> domain
                                   |          ^
                                   v          |
                         repository interfaces
                                   ^
                                   |
                      PostgreSQL/provider adapters
```

- Domain packages do not import HTTP, SQL drivers, Redis, or notification SDKs.
- Application services own use cases and transaction orchestration.
- Repositories implement persistence interfaces.
- HTTP handlers map DTOs and authentication context to use cases.
- Modules communicate through explicit application interfaces and durable domain events, not direct table mutation.

### Extraction criteria

A module may be extracted only after approval and evidence of at least one of:

- Independent scaling needs that cannot be met by scaling the API/worker.
- Strong isolation or regulatory boundaries.
- Separate ownership and release cadence.
- Provider-specific failure load that threatens queue operations.
- Measured performance bottlenecks with a stable module contract.

Notifications and reporting are the most plausible later extraction candidates. Queue booking and call-next should remain close to PostgreSQL unless a replacement preserves equivalent transactional guarantees.

```mermaid
flowchart LR
    C[Customer Browser] --> FE[Next.js Frontend]
    S[Staff/Admin Browser] --> FE
    D[Public Display] --> FE
    FE -->|HTTPS JSON| API[Go API Modular Monolith]
    FE -->|SSE| API

    subgraph API_Modules[Go Application Modules]
      AUTH[Auth and RBAC]
      MASTER[Locations Services Schedules]
      COUNTER[Counters and Sessions]
      QUEUE[Queue Domain]
      REPORT[Reports]
      AUDIT[Audit]
      RT[Realtime]
    end

    API --> API_Modules
    API_Modules --> PG[(PostgreSQL)]
    WORKER[Go Worker] --> PG
    WORKER --> PROVIDER[Optional Notification Providers]
    WORKER --> REDIS[(Optional Redis)]
    API --> REDIS
    PG -->|Outbox polling| WORKER
    REDIS -. non-authoritative fanout .-> API
```

## 6. Repository Structure

### Actual structure

```text
.
├── AGENTS.md
├── DESIGN.md
├── PRD.md
└── README.md
```

There is no code or established dependency convention. The following structure is proposed and must not be treated as existing until created:

```text
.
├── backend/
│   ├── cmd/
│   │   ├── api/main.go
│   │   └── worker/main.go
│   ├── internal/
│   │   ├── auth/{domain,app,repository,transport}
│   │   ├── users/{domain,app,repository,transport}
│   │   ├── locations/{domain,app,repository,transport}
│   │   ├── services/{domain,app,repository,transport}
│   │   ├── schedules/{domain,app,repository,transport}
│   │   ├── counters/{domain,app,repository,transport}
│   │   ├── queues/{domain,app,repository,transport}
│   │   ├── notifications/{domain,app,repository,worker}
│   │   ├── reports/{app,repository,transport}
│   │   ├── audit/{domain,app,repository,transport}
│   │   ├── realtime/{app,transport}
│   │   └── platform/{config,db,httpserver,logging,clock,ids}
│   ├── migrations/
│   ├── test/
│   │   ├── integration/
│   │   └── concurrency/
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── app/
│   │   ├── (customer)/
│   │   ├── staff/
│   │   ├── admin/
│   │   └── display/
│   ├── src/
│   │   ├── features/
│   │   ├── components/
│   │   ├── lib/api/
│   │   ├── lib/auth/
│   │   └── styles/
│   ├── public/
│   ├── tests/
│   ├── package.json
│   └── next.config.*
├── api/openapi.yaml
├── tests/e2e/
├── deploy/
├── AGENTS.md
├── DESIGN.md
├── PRD.md
└── README.md
```

Rules:

- `domain` contains entities, value objects, policies, transition rules, and repository interfaces; it cannot depend on transport or database packages.
- `app` coordinates use cases and transactions; it may depend on domain and narrow platform interfaces.
- `repository` contains PostgreSQL implementations and SQL; it cannot expose SQL models as API DTOs.
- `transport` contains HTTP/SSE handlers, request/response DTOs, middleware, and OpenAPI mapping.
- `worker` contains background consumers and scheduling adapters; business decisions remain in app/domain.
- Migrations live only in `backend/migrations` and are versioned.
- Go unit tests are colocated as `*_test.go`; cross-module integration and concurrency tests use `backend/test`.
- Next.js uses feature folders for customer, staff, admin, and display behavior. Shared UI remains presentation-only.
- End-to-end tests operate against deployed API, frontend, and PostgreSQL test instances.

## 7. Domain Modules

| Module | Responsibilities and owned entities | Public interfaces | Dependencies | Invariants and events | Security |
|---|---|---|---|---|---|
| Authentication | Credentials, sessions, login attempts | `Login`, `RefreshSession`, `Logout`, `RevokeSessions`, `Authenticate` | Users, clock, password hasher, session repository | Active user only; emits `auth.login_succeeded`, `auth.login_failed`, `auth.session_revoked` | Rate limiting, secure cookies, token hashing, audit |
| Users and roles | Users, roles, permissions, location grants | `CreateUser`, `AssignRole`, `GrantLocation`, `Authorize` | Audit, auth session revocation | No privilege assignment outside actor authority; emits user/role change events | Super Admin/global or scoped admin permissions |
| Locations | Location identity, timezone, contact, operating status | CRUD/activate/deactivate, `GetLocationClock` | Audit | Unique code; valid IANA timezone; emits `location.updated` | Scoped read/manage permissions |
| Services | Service configuration, prefix, duration, capacity, fields, compatible counters | CRUD, `GetServicePolicy` | Locations, schedules, audit | Positive duration/capacity; unique code in location; emits `service.updated`, `service.closed` | Scoped management; public output filtered |
| Schedules and holidays | Recurring hours, date exceptions, closures, overrides | `ResolveServiceDay`, `GetAvailabilityPolicy`, CRUD exceptions | Locations, services, audit | Exceptions override recurrence; local-date semantics | Management requires schedule permission and location scope |
| Counters and sessions | Counters, service compatibility, active officer sessions | `OpenSession`, `CloseSession`, `GetCompatibleActiveCounters` | Locations, services, users, audit | One active session per counter; authorized officer/location; emits `counter.opened`, `counter.closed` | Staff scope and counter compatibility |
| Queues | Sequences, tickets, calls, events, capacity, ordering, transitions | `Book`, `CheckIn`, `Cancel`, `CallNext`, `Recall`, `Skip`, `Start`, `Complete`, `MarkNoShow`, `RestoreSkipped`, `GetTicket` | Locations, services, schedules, counters, audit/outbox | Unique number; valid state; no double claim; active duplicate prevention | Public-token access or scoped queue permission |
| Notifications | Notification intent, template, attempt status | `CreateIntent`, `Dispatch`, `Retry` | Queues, outbox, providers | Queue commit independent of provider success; emits delivery events | Consent, data minimization, secrets isolated |
| Reports | Operational aggregates and CSV export | `QueryQueueReport`, `ExportCSV` | Read-only access to queue/counter data | Waiting time = check-in to serving; deterministic filters | Report permission and location scope; protect productivity data |
| Audit logs | Immutable sensitive-action records | `Append`, `Search` | Actor/request context | Ordinary users cannot update/delete; audit insert joins critical transaction | Supervisor limited read; Admin broader read |
| Realtime | SSE subscriptions and state-change fanout | `SubscribeTicket`, `SubscribeLocation`, `PublishHint` | Outbox, queues, optional Redis | Notifications only; clients reconcile authoritative state | Public token or location-scoped staff/display access |

Events are versioned envelopes. Consumers must tolerate duplicate delivery and ignore unknown additive fields.

## 8. Domain Model

### Main entities

- **Organization:** owner boundary from the PRD conceptual model. MVP is assumed single-organization unless approved otherwise; retain the key to avoid global records.
- **User:** internal staff identity, status, password hash, and session relationships.
- **Role / Permission:** capability-based authorization; roles aggregate permissions.
- **Location:** branch, IANA timezone, operating configuration, and public code.
- **Service:** queue prefix, expected duration, capacity policy, registration/check-in settings, and status.
- **ServiceSchedule / Holiday:** recurring service hours and date-specific closure/override.
- **Counter / CounterService:** service point and compatibility mapping.
- **CounterSession:** exclusive active assignment of an officer to a counter.
- **QueueSequence:** last allocated daily sequence for location/service/prefix/service date.
- **QueueTicket:** customer booking, public token, booking code, queue sequence/number, lifecycle timestamps, source, priority, and capacity release marker.
- **QueueCall:** each call/recall attempt and target counter.
- **QueueEvent:** immutable ticket transition/event history.
- **Notification:** channel intent and delivery status.
- **AuditLog:** immutable administrative/security record.
- **OutboxEvent:** durable event waiting for background publication.

```mermaid
erDiagram
    ORGANIZATIONS ||--o{ LOCATIONS : owns
    ORGANIZATIONS ||--o{ USERS : employs
    USERS }o--o{ ROLES : user_roles
    ROLES }o--o{ PERMISSIONS : role_permissions
    USERS }o--o{ LOCATIONS : user_locations
    LOCATIONS ||--o{ SERVICES : offers
    SERVICES ||--o{ SERVICE_SCHEDULES : scheduled_by
    LOCATIONS ||--o{ HOLIDAYS : has
    SERVICES o|--o{ HOLIDAYS : optionally_overridden
    LOCATIONS ||--o{ COUNTERS : contains
    COUNTERS }o--o{ SERVICES : counter_services
    COUNTERS ||--o{ COUNTER_SESSIONS : opens
    USERS ||--o{ COUNTER_SESSIONS : operates
    SERVICES ||--o{ QUEUE_SEQUENCES : allocates
    LOCATIONS ||--o{ QUEUE_SEQUENCES : scopes
    SERVICES ||--o{ QUEUE_TICKETS : receives
    LOCATIONS ||--o{ QUEUE_TICKETS : receives
    COUNTER_SESSIONS o|--o{ QUEUE_TICKETS : claims
    QUEUE_TICKETS ||--o{ QUEUE_CALLS : called
    QUEUE_TICKETS ||--o{ QUEUE_EVENTS : changes
    QUEUE_TICKETS ||--o{ NOTIFICATIONS : notifies
    USERS o|--o{ AUDIT_LOGS : acts
    QUEUE_TICKETS o|--o{ AUDIT_LOGS : audited
    OUTBOX_EVENTS }o--|| QUEUE_TICKETS : may_reference
```

## 9. Queue State Machine

### Statuses

`BOOKED`, `CHECKED_IN`, `CALLED`, `SERVING`, `COMPLETED`, `SKIPPED`, `CANCELLED`, `NO_SHOW`, and `EXPIRED`. `COMPLETED`, `CANCELLED`, `NO_SHOW`, and `EXPIRED` are terminal.

### Transition contract

| Source | Target | Actor | Preconditions | Database changes | Side effects/event | Audit | Reversible |
|---|---|---|---|---|---|---|---|
| none | `BOOKED` | Customer, Staff, system | Valid schedule/window, capacity, identity, consent, no active duplicate | Allocate sequence; insert ticket/event/outbox | `queue.created` | Staff-created walk-in includes actor; public creation has system/request context | No; may cancel |
| `BOOKED` | `CHECKED_IN` | Customer or Staff | Approved on-site mechanism; within configured window; ticket/service valid | Conditional status update; set `checked_in_at`; event/outbox | `queue.checked_in`; recalculate estimate | Staff-assisted check-in audited; customer event retained | No; may cancel |
| `BOOKED` | `CANCELLED` | Customer or authorized staff | Confirmation; not called/serving; policy allows | Conditional update; set `cancelled_at`, actor/reason, optional `capacity_released_at` | `queue.cancelled`; availability update | Required; reason required for staff | Terminal |
| `CHECKED_IN` | `CANCELLED` | Customer or authorized staff | Same cancellation policy; not concurrently claimed | Conditional update with current-status predicate | `queue.cancelled`; availability/estimate update | Required; reason required for staff | Terminal |
| `CHECKED_IN` | `CALLED` | Staff | Active authorized compatible counter session; ticket wins deterministic locked selection | Set session/counter, `called_at`; insert first `queue_calls`; event/outbox | `queue.called`; display/ticket update | Queue event plus actor/counter; manual priority action separately audited | No; can proceed or skip |
| `CALLED` | `CALLED` | Staff | Same active ticket/session; recall limit/timing policy allows | Insert `queue_calls`; update `last_called_at` and call count | `queue.recalled` | Call record and actor | Self-transition only |
| `CALLED` | `SKIPPED` | Staff | Configured unanswered-call rule met or authorized intervention; reason present | Conditional status update; set `skipped_at/reason`; event/outbox | `queue.skipped`; counter becomes available per policy | Required | Yes, only to `CALLED` under policy |
| `SKIPPED` | `CALLED` | Staff/Supervisor | Ticket remains eligible; approved restoration/recall policy; compatible active counter | Claim and set counter/session; add call; clear operational skip marker but retain history | `queue.called` with restoration metadata | Required with reason for intervention | No; may be skipped again if policy allows |
| `CALLED` | `SERVING` | Staff | Ticket is active ticket at actor's counter; no other serving ticket violates counter policy | Conditional update; set `serving_at` | `queue.serving`; estimate update | Queue event with actor/counter | No |
| `SERVING` | `COMPLETED` | Staff | Actor owns/has permission for active counter session | Conditional update; set `completed_at`, duration | `queue.completed`; reports/estimate update | Queue event with actor/counter | Terminal |
| `BOOKED` | `NO_SHOW` | System or authorized staff | Configured arrival deadline passed; policy selects no-show | Conditional update; set `no_show_at/reason` | `queue.no_show`; metrics | Automated policy version or staff reason | Terminal |
| `BOOKED` | `EXPIRED` | System | Configured validity/end-of-hours rule passed; policy selects expiry | Conditional update; set `expired_at/reason` | `queue.expired` | System policy context | Terminal |
| `CALLED` | `NO_SHOW` | Staff/Supervisor | Approved unanswered-call threshold reached | Conditional update; set `no_show_at/reason`; release counter | `queue.no_show` | Required | Terminal |
| `SKIPPED` | `NO_SHOW` | System or authorized staff | Configured restoration/no-response deadline passed | Conditional update; set `no_show_at/reason` | `queue.no_show` | Policy or actor/reason | Terminal |

Exact no-show-versus-expired behavior, recall limits, late arrival treatment, and repeated skip behavior remain open policies. No other edge is valid without PRD/product approval. Administrative cancellation outside normal states is not enabled by this design.

Every transition uses an expected-current-status condition, appends `queue_events`, writes required audit data, and writes an outbox event in one PostgreSQL transaction. Recall is an event-bearing self-transition, not an arbitrary status rewrite.

```mermaid
stateDiagram-v2
    [*] --> BOOKED: book
    BOOKED --> CHECKED_IN: valid on-site check-in
    BOOKED --> CANCELLED: eligible cancellation
    BOOKED --> NO_SHOW: arrival policy
    BOOKED --> EXPIRED: expiry policy
    CHECKED_IN --> CANCELLED: eligible cancellation
    CHECKED_IN --> CALLED: atomic call-next
    CALLED --> CALLED: recall
    CALLED --> SERVING: start service
    CALLED --> SKIPPED: unanswered + reason
    CALLED --> NO_SHOW: no-show policy
    SKIPPED --> CALLED: restore/recall
    SKIPPED --> NO_SHOW: no-show policy
    SERVING --> COMPLETED: complete
    COMPLETED --> [*]
    CANCELLED --> [*]
    NO_SHOW --> [*]
    EXPIRED --> [*]
```

Transition validation belongs in `internal/queues/domain` and use-case orchestration in `internal/queues/app`, never in HTTP handlers.

## 10. Database Design

Use PostgreSQL migrations and `timestamptz` for instants. Use `date` and local `time` only for business calendar values. Internal primary keys should be UUIDv7 or another non-semantic, application-generated UUID; the exact UUID library must be selected during setup. Public identifiers use independent cryptographically random values.

Every mutable entity table has `created_at` and `updated_at` (`timestamptz`) unless it is explicitly append-only. Relationship tables have at least `created_at` and, for privileged assignments, `created_by`. Append-only operational tables have `created_at` or their more specific occurrence timestamp. The table notes below add lifecycle-specific timestamps.

| Table | Purpose and key columns | Constraints and indexes | Time/deletion/retention |
|---|---|---|---|
| `organizations` | `id` PK, `name`, `status` | status check | Deactivate; no hard delete while referenced |
| `users` | `id`, `organization_id`, `name`, `login`, `password_hash`, `status` | unique normalized login per organization; status check | `created_at`, `updated_at`, `last_login_at`; deactivate, never soft-delete around audit references |
| `roles` | `id`, `organization_id`, `code`, `name`, scope type | unique code per organization | Version changes through audit; deactivate |
| `permissions` | `id`, `code`, description | globally unique permission code | Seeded/versioned; no ordinary deletion |
| `user_roles` | user/role composite | PK pair, FKs | Audit assignment/removal |
| `role_permissions` | role/permission composite | PK pair, FKs | Audit assignment/removal |
| `user_locations` | user/location grant | PK pair, FKs | Audit assignment/removal |
| `locations` | `id`, organization, public `code`, name, address, `timezone`, contact, status | unique location code; timezone validated in app against IANA data; status check | `created_at/updated_at`; deactivate |
| `services` | `id`, location, code, prefix, name, expected duration, daily capacity, shared/by-source capacity policy and optional source quotas, booking/check-in policy, status | unique `(location_id, code)`; positive configured capacities/durations; prefix and policy checks | timestamps; deactivate; audited config |
| `service_schedules` | service, weekday/date scope, local start/end, capacity override, registration window, status | no invalid time range; unique effective schedule key; indexes by service/day | preserve history or effective ranges; no destructive edit after use |
| `holidays` | location, optional service, local date, closure/override, reason | unique scope/date; FK | local `date`; retain operational history |
| `counters` | location, code, name, status | unique `(location_id, code)`; status check | deactivate |
| `counter_services` | counter/service compatibility | PK pair; ensure both share location in app/trigger or composite FK design | Retain history through audit |
| `counter_sessions` | counter, officer, opened/closed instants, status | partial unique index on `counter_id WHERE status='ACTIVE'`; status/time checks; index officer/status | close, never delete operational rows |
| `queue_sequences` | location, service, service date, `last_value` | unique `(location_id, service_id, service_date)`; `last_value >= 0` | `date`; retain at least through ticket retention |
| `queue_tickets` | internal `id`, `public_id`, booking code, location/service/date, source, sequence, prefix snapshot, display number, encrypted/masked identity fields, normalized phone hash, status, priority, policy snapshot, capacity marker, assigned counter/session, lifecycle timestamps | unique public ID; unique booking code; unique service-day sequence and display-number keys; status check; active duplicate partial unique index; one active ticket per assigned counter; priority check; indexes described below | no soft delete; terminal records retained/anonymized by approved policy |
| `queue_calls` | ticket, counter/session, actor, call number, called time | unique `(ticket_id, call_number)`; indexes ticket/time and counter/time | immutable operational history |
| `queue_events` | ticket, previous/new status, event type, actor, reason, metadata | status checks; index ticket/time and event/time | append-only; retention aligned with queue/audit needs |
| `notifications` | ticket, event key, channel, template, destination reference, status, attempts, provider ID/error | unique dedupe key; status/attempt checks; indexes pending/retry time | redact provider payload; retain delivery metadata per policy |
| `audit_logs` | actor/system, action, entity, before/after redacted JSON, reason, request ID, IP, user agent, location | indexes entity/time, actor/time, location/time; DB grants prevent update/delete by app role | immutable; retention requires legal/operational approval |
| `outbox_events` | aggregate, event type/version, JSON payload, occurred/published/next-attempt times, attempt count | unique event ID; pending index `(published_at, next_attempt_at)` | purge/archive only after safe retention window |
| `idempotency_keys` | scope, key hash, request fingerprint, status, response code/body, resource ID | unique `(scope, key_hash)`; status check | `created_at`, `expires_at`; delete after configured retention |
| `auth_sessions` | user, hashed access/refresh secret, expiration, revoked time, metadata | unique token hashes; indexes user/expiry | revoke/expire; purge after security retention |

Recommended queue indexes:

```sql
CREATE UNIQUE INDEX uq_queue_number
ON queue_tickets(location_id, service_id, service_date, prefix, queue_sequence);

CREATE UNIQUE INDEX uq_queue_service_day_sequence
ON queue_tickets(location_id, service_id, service_date, queue_sequence);

CREATE UNIQUE INDEX uq_active_phone_service_day
ON queue_tickets(location_id, service_id, service_date, customer_phone_hash)
WHERE status IN ('BOOKED','CHECKED_IN','CALLED','SERVING','SKIPPED');

CREATE INDEX ix_queue_next
ON queue_tickets(location_id, service_id, status, priority DESC,
                 booked_at ASC, queue_sequence ASC)
WHERE status = 'CHECKED_IN';

CREATE UNIQUE INDEX uq_active_counter_session
ON counter_sessions(counter_id)
WHERE status = 'ACTIVE';

CREATE UNIQUE INDEX uq_active_ticket_per_counter
ON queue_tickets(assigned_counter_id)
WHERE status IN ('CALLED', 'SERVING');

ALTER TABLE queue_tickets ADD CONSTRAINT ck_active_counter_assignment
CHECK (
  status NOT IN ('CALLED', 'SERVING') OR
  (assigned_counter_id IS NOT NULL AND counter_session_id IS NOT NULL)
);
```

The same-service partial phone index is the unconditional minimum rule. To enforce the configurable cross-service policy safely, booking also acquires a PostgreSQL transaction-scoped advisory lock derived from `(location_id, service_date, customer_phone_hash)` and checks active tickets across services. When cross-service bookings are disabled, any active ticket in that location/date scope rejects the booking; when enabled, only the same service conflicts. The lock key must use a stable collision-resistant derivation and two-key advisory-lock form where practical. This policy cannot be enforced by an unlocked application query.

Closing a counter session is rejected while that session owns a `CALLED` or `SERVING` ticket. `assigned_counter_id` and `counter_session_id` are set together when calling and retained as historical assignment after the ticket becomes terminal; the partial index applies only to active counter states.

Use FKs for all ownership and relationship columns. Do not cascade-delete queue, event, call, notification, or audit history. Configuration entities use activation status rather than generic `deleted_at` filtering. PII retention/anonymization is unresolved and requires policy approval.

### Identifier strategy

- **Internal ID:** UUID used only in protected APIs and database relationships.
- **Public ticket ID:** at least 128 bits of CSPRNG entropy encoded URL-safely; used in customer URLs and lookup.
- **Booking code:** separate human-enterable random code, rate-limited and not derived from the internal ID or sequence.
- **Queue number:** display prefix plus zero-padded daily sequence; not a secret and never used alone to authorize ticket access.

## 11. Queue Number Generation

Never use `COUNT(*) + 1`, `MAX(...) + 1`, process memory, or Redis as the number allocator.

### Exact transaction

1. Begin a PostgreSQL transaction.
2. Claim/check the booking idempotency key.
3. Lock and validate active location and service records.
4. Load the IANA location timezone and derive the requested service date in that timezone.
5. Resolve recurring schedule and date exception; validate service/registration window, closure, booking horizon, and capacity.
6. Acquire the phone/date advisory lock used by the configurable duplicate policy.
7. Ensure the daily `queue_sequences` row exists, then lock it with `FOR UPDATE`. This serializes booking/capacity decisions for one immutable location/service/date scope; a mutable service prefix must not create another lock domain.
8. Recheck capacity and active duplicate constraints while holding the locks.
9. Increment `last_value` and use the returned value. Snapshot the service prefix onto the ticket without resetting the sequence if configuration changed.
10. Insert the ticket, queue event, audit record when applicable, and outbox event.
11. Store the idempotent response and commit.
12. After commit, the worker publishes the outbox event. Notification failure cannot undo the booking.

```sql
BEGIN;

-- Idempotency ownership is acquired in this transaction.
INSERT INTO idempotency_keys(scope, key_hash, request_fingerprint, status, expires_at)
VALUES ('queue.book', :key_hash, :fingerprint, 'IN_PROGRESS', :expires_at)
ON CONFLICT DO NOTHING;
-- If not inserted, lock/read the existing row and replay or reject by fingerprint.

-- Serialize the configurable duplicate check for this customer/location/date.
-- The application supplies two stable 32-bit values derived from the exact scope.
SELECT pg_advisory_xact_lock(:identity_lock_key_1, :identity_lock_key_2);
-- Check active tickets across services when cross-service duplicates are disabled;
-- otherwise check the requested service. A hash collision only adds contention.

INSERT INTO queue_sequences
  (location_id, service_id, service_date, last_value)
VALUES (:location_id, :service_id, :service_date, 0)
ON CONFLICT (location_id, service_id, service_date) DO NOTHING;

SELECT last_value
FROM queue_sequences
WHERE location_id = :location_id
  AND service_id = :service_id
  AND service_date = :service_date
FOR UPDATE;

-- Under the same per-service-day lock, calculate remaining capacity and
-- check the active duplicate key. Reject before increment when invalid.

UPDATE queue_sequences
SET last_value = last_value + 1, updated_at = now()
WHERE location_id = :location_id
  AND service_id = :service_id
  AND service_date = :service_date
RETURNING last_value;

INSERT INTO queue_tickets (..., queue_sequence, queue_number, ...)
VALUES (..., :last_value, :prefix || '-' || lpad(:last_value::text, 3, '0'), ...);

INSERT INTO queue_events (...);
INSERT INTO outbox_events (...);
UPDATE idempotency_keys SET status='COMPLETED', response_code=201, response_body=:body ...;
COMMIT;
```

The unique queue index is the final invariant. A unique violation caused by an unexpected race is translated to a retryable internal conflict; retry the whole transaction a bounded number of times for serialization/deadlock errors, with jitter. Do not retry validation, capacity, duplicate, or idempotency-fingerprint errors.

Daily reset requires no destructive reset: a new `(location, service, local service_date)` row starts at zero. A prefix change does not reset or fork that service-day sequence; the issued prefix is a ticket snapshot. Booking timestamps remain UTC; `service_date` is calculated using the location timezone. Idempotent replay returns the original ticket and does not consume another number.

## 12. Capacity and Availability

Resolve availability from:

- Active location and service.
- Recurring service schedule.
- Date-specific holiday, closure, or override, which takes precedence.
- Base daily capacity and date override.
- Booking-days-ahead and same-day cutoff policies, once approved.
- Existing capacity consumption.
- Location-local current date/time.

### Capacity consumption

The PRD confirms that online and walk-in tickets share one number sequence but leaves capacity sharing unresolved. Model capacity policy explicitly as `SHARED` or `BY_SOURCE` (`ONLINE` and `WALK_IN`) in service/date configuration; do not choose or hard-code a default before product approval. Availability and booking receive the ticket source and evaluate the corresponding configured pool. The shared service-day sequence lock remains the serialization point for either policy.

Recommended status-consumption model: set `capacity_consumed_at` when a ticket is created. All issued tickets, including `BOOKED`, `CHECKED_IN`, `CALLED`, `SERVING`, `SKIPPED`, `COMPLETED`, `NO_SHOW`, and `EXPIRED`, continue to count against their selected capacity pool. Only a cancellation that explicitly qualifies for restoration sets `capacity_released_at`; `CANCELLED` consumes capacity when no release was permitted. This matches the PRD statement that cancellation *may* restore capacity and prevents completion from reopening a daily quota. Product approval is required before treating no-show or expiry as automatic capacity restoration.

```text
used_capacity(pool) = count(ticket assigned to pool where capacity_consumed_at is not null
                      and capacity_released_at is null)
remaining(pool) = max(effective_pool_capacity - used_capacity(pool), 0)
```

Protect the final slot by checking and inserting while holding the daily queue-sequence row lock. The sequence row is the serialization point for the same service-day. Booking locks the service configuration row before resolving schedules and exceptions; administrative changes to capacity, schedules, closures, or booking policy must acquire that same service lock so a booking observes either the complete old policy or the complete new policy. Changes that directly alter an active service-day capacity must also lock its sequence row and reject a value below already consumed capacity unless an explicitly approved override procedure exists. The unique active-booking index independently protects duplicate identity. Availability GET responses are advisory; POST booking repeats all checks transactionally.

## 13. Queue Selection Algorithm

Only `CHECKED_IN` tickets are eligible for normal call-next. Filter by session location, services supported by the counter, service date/policy, and approved priority eligibility. Default priority is neutral and FIFO by server-recorded registration time (`booked_at`), then `queue_sequence`, then `id` as a stable tie-breaker. Check-in controls eligibility but does not reorder an eligible ticket.

```sql
BEGIN;

SELECT cs.id, cs.counter_id
FROM counter_sessions cs
WHERE cs.id = :session_id
  AND cs.officer_id = :actor_id
  AND cs.status = 'ACTIVE'
FOR UPDATE;

SELECT id
FROM queue_tickets
WHERE assigned_counter_id = :counter_id
  AND status IN ('CALLED', 'SERVING')
FOR UPDATE;
-- If a row exists, return COUNTER_NOT_AVAILABLE without selecting another ticket.

SELECT qt.id
FROM queue_tickets qt
JOIN counter_services compat
  ON compat.service_id = qt.service_id
 AND compat.counter_id = :counter_id
WHERE qt.location_id = :location_id
  AND qt.service_date = :service_date
  AND qt.status = 'CHECKED_IN'
ORDER BY qt.priority DESC,
         qt.booked_at ASC,
         qt.queue_sequence ASC,
         qt.id ASC
FOR UPDATE SKIP LOCKED
LIMIT 1;

UPDATE queue_tickets
SET status='CALLED', counter_session_id=:session_id,
    assigned_counter_id=:counter_id,
    called_at=COALESCE(called_at, now()), last_called_at=now(), version=version+1
WHERE id=:ticket_id AND status='CHECKED_IN';
-- Require exactly one updated row.

INSERT INTO queue_calls (...);
INSERT INTO queue_events (...);
INSERT INTO outbox_events (...);
COMMIT;
```

Row locking prevents two callers from claiming the same row. `SKIP LOCKED` avoids blocking one counter behind a ticket already being claimed by another. Its tradeoff is that a temporarily locked earlier ticket may be skipped in favor of the next row; transactions must therefore be short, and lock wait/claim metrics must be monitored. Deterministic ordering preserves fairness among unlocked tickets. Priority greater than the default is accepted only from verified policy and audited operations.

Skipped tickets are not automatically mixed into normal FIFO. They return through the explicitly approved restore/recall operation (`SKIPPED -> CALLED`) or a future approved reinsertion policy. If no eligible row exists, commit/rollback without mutation and return `204 No Content` or a documented `NO_ELIGIBLE_QUEUE` response; this API design recommends `204`.

The call-next idempotency key is scoped to the counter session. Replaying it returns the same selected ticket and cannot claim another.

## 14. Check-In Design

- **Customer self check-in:** the customer opens the public ticket and submits an on-site proof accepted by the location.
- **QR check-in:** recommended QR contains a short-lived signed location/check-in challenge, not an internal ticket ID. Scanning it authorizes an attempt but does not bypass ticket and window validation.
- **Staff-assisted:** authorized staff finds the ticket and invokes check-in with actor context and an audit record.
- **Eligibility:** ticket must be `BOOKED`, service/date valid, location mechanism allowed, and current local time within configured start/end tolerance.
- **Late check-in:** reject with `CHECK_IN_WINDOW_EXPIRED` unless an approved staff/supervisor policy allows an override with reason and audit. Exact policy is open.
- **Idempotency:** same key and request returns the original `CHECKED_IN` response. A repeated check-in for an already checked-in ticket may return current state without a second event if the fingerprint is compatible.
- **Security:** public ID plus on-site challenge/location code; rate limit attempts; never trust client location time.
- **Ordering:** normal FIFO uses server-recorded registration time (`booked_at`) among `CHECKED_IN` tickets, as required by the PRD. Check-in makes the ticket eligible but does not replace its registration order; queue sequence breaks ties.
- **Failure:** invalid/expired proof or window causes no state change; database unavailability rejects the mutation.

## 15. Waiting-Time Estimation

Use the explainable MVP formula:

```text
estimated_wait_seconds =
  ceil(eligible_tickets_ahead * effective_service_duration_seconds
       / max(active_compatible_counters, 1))
```

Inputs:

- Tickets ahead under the same eligibility and ordering policy.
- Completed-service durations for the same service/location in a configurable recent window.
- Service `expected_duration` as fallback when insufficient samples exist.
- Active compatible counter sessions.

Recommendation: use a rolling median for resilience to outliers, with a minimum sample threshold; if unavailable, use configured expected duration. Exact sample window and bounds are configuration decisions. Clamp negative values to zero and optionally cap the displayed horizon, but do not hide a genuinely closed/no-counter condition. When no compatible counter is active, return `estimatedAt: null`, a reason such as `NO_ACTIVE_COUNTER`, and the number ahead rather than dividing by one and implying active progress.

Recalculate after check-in, call, completion, cancellation, skip/restoration, counter open/close, and supervisor intervention. Return an ISO 8601 estimated call instant and/or range labeled as an estimate. Do not use machine learning in MVP.

## 16. API Design

Base path: `/api/v1`. JSON uses UTF-8 and camelCase. OpenAPI is mandatory before implementation stabilizes.

### Cross-cutting contract

- Internal authentication uses secure server-side sessions; public ticket endpoints use `publicId` capability plus rate limits.
- Authorization runs at route, use-case, resource, and location scope.
- Mutations accept `Idempotency-Key` where specified.
- Responses include `X-Request-ID`; clients may send a valid request ID, but the server generates one otherwise.
- List endpoints use `pageSize` (bounded), opaque `cursor`, `sort`, and documented filters.
- Successful object responses use `{ "data": ... }`; list responses include `{ "data": [], "page": { "nextCursor": ... } }`.
- Errors use Section 17.

The PRD's initial `/queue-tickets` naming and the requested `/queues` naming describe the same resource. This design selects `/queues`; document the final choice in OpenAPI before client implementation.

### Endpoint surface

| Area | Method and endpoint | Permission/access |
|---|---|---|
| Public | `GET /locations` | Public active data |
| Public | `GET /locations/{code}/services` | Public active data |
| Public | `GET /services/{id}/availability?date=` | Public, rate limited |
| Queue | `POST /queues` | Public or authenticated staff; idempotent |
| Queue | `GET /queues/{publicId}` | Public capability, rate limited |
| Queue | `POST /queues/{publicId}/check-in` | Public capability + on-site proof; idempotent |
| Queue | `POST /queues/{publicId}/cancel` | Public capability; idempotent |
| Queue | `GET /queues/{publicId}/events` | Public SSE capability |
| Auth | `POST /auth/login`, `/auth/refresh`, `/auth/logout` | Internal users |
| Counter | `POST /staff/counter-sessions` | `counters.operate` |
| Counter | `POST /staff/counter-sessions/{id}/close` | Session owner/supervisor |
| Staff queue | `POST /staff/queues/next` | `queues.call`; idempotent |
| Staff queue | `POST /staff/queues/{id}/recall` | `queues.call` |
| Staff queue | `POST /staff/queues/{id}/serve` | `queues.serve` |
| Staff queue | `POST /staff/queues/{id}/complete` | `queues.complete`; idempotent |
| Staff queue | `POST /staff/queues/{id}/skip` | `queues.skip`; reason required |
| Staff queue | `POST /staff/queues/{id}/no-show` | `queues.no_show`; reason required |
| Staff queue | `POST /staff/queues/{id}/restore` | `queues.restore`; eligible skipped tickets only |
| Admin | CRUD `/admin/locations`, `/services`, `/schedules`, `/holidays`, `/counters`, `/users`, `/roles` | Capability + location scope |
| Reports | `GET /reports/queues`, `GET /reports/queues.csv` | `reports.read` |
| Audit | `GET /audit-logs` | `audit_logs.read`, scoped |
| Display | `GET /displays/{locationCode}` and `/events` | Privacy-safe public data |

### Required critical route templates

The OpenAPI contract must include these exact versioned templates:

```text
POST /api/v1/queues
GET /api/v1/queues/{publicId}
POST /api/v1/queues/{publicId}/check-in
POST /api/v1/staff/queues/next
POST /api/v1/staff/queues/{id}/complete
```

### Critical examples

#### Book a queue

```http
POST /api/v1/queues
Idempotency-Key: 01JEXAMPLEBOOK
Content-Type: application/json

{
  "locationId": "018f...",
  "serviceId": "018e...",
  "serviceDate": "2026-08-03",
  "customer": { "name": "Ayu", "phone": "+62812..." },
  "additionalFields": {},
  "consentAccepted": true,
  "source": "ONLINE"
}
```

```json
{
  "data": {
    "publicId": "q_7JrjQKXh9Kf0p4mYw2...",
    "bookingCode": "K8P4ZD",
    "queueNumber": "CS-023",
    "status": "BOOKED",
    "serviceDate": "2026-08-03",
    "checkIn": { "opensAt": "2026-08-03T01:00:00Z", "deadline": "2026-08-03T07:00:00Z" },
    "estimatedCallAt": "2026-08-03T03:20:00Z"
  }
}
```

#### Retrieve public ticket

```http
GET /api/v1/queues/q_7JrjQKXh9Kf0p4mYw2...
```

```json
{
  "data": {
    "publicId": "q_7JrjQKXh9Kf0p4mYw2...",
    "queueNumber": "CS-023",
    "status": "CHECKED_IN",
    "location": { "code": "JKT01", "name": "Jakarta Central" },
    "service": { "code": "CS", "name": "Customer Service" },
    "serviceDate": "2026-08-03",
    "currentCalledNumber": "CS-019",
    "queuesAhead": 3,
    "estimatedCallAt": "2026-08-03T03:20:00Z",
    "customerPhoneMasked": "+62••••••1234",
    "allowedActions": ["CANCEL"]
  }
}
```

#### Check in

```http
POST /api/v1/queues/q_7JrjQKXh9Kf0p4mYw2.../check-in
Idempotency-Key: 01JEXAMPLECHECKIN
Content-Type: application/json

{ "method": "LOCATION_QR", "proof": "signed-short-lived-challenge" }
```

```json
{ "data": { "status": "CHECKED_IN", "checkedInAt": "2026-08-03T02:58:12Z", "queuesAhead": 4 } }
```

#### Call next

```http
POST /api/v1/staff/queues/next
Idempotency-Key: 01JEXAMPLENEXT
Content-Type: application/json
Cookie: antrein_session=...

{ "counterSessionId": "0190...", "serviceId": "018e..." }
```

```json
{
  "data": {
    "id": "0191...",
    "queueNumber": "CS-023",
    "status": "CALLED",
    "counter": { "code": "C-02", "name": "Counter 2" },
    "calledAt": "2026-08-03T03:18:01Z"
  }
}
```

If no ticket is eligible, return `204 No Content`.

#### Complete service

```http
POST /api/v1/staff/queues/0191.../complete
Idempotency-Key: 01JEXAMPLECOMPLETE
Content-Type: application/json
Cookie: antrein_session=...

{ "counterSessionId": "0190...", "internalNote": "Documents verified" }
```

```json
{
  "data": {
    "id": "0191...",
    "status": "COMPLETED",
    "completedAt": "2026-08-03T03:31:44Z",
    "serviceDurationSeconds": 823
  }
}
```

## 17. API Error Model

```json
{
  "error": {
    "code": "QUEUE_CAPACITY_FULL",
    "message": "The queue capacity for this date is full.",
    "details": null,
    "requestId": "req_123"
  }
}
```

| Code | Typical HTTP | Meaning |
|---|---:|---|
| `VALIDATION_ERROR` | 422 | Request fields are invalid; safe field details may be returned |
| `UNAUTHORIZED` | 401 | Missing, invalid, expired, or revoked authentication |
| `FORBIDDEN` | 403 | Authenticated actor lacks permission/scope |
| `RESOURCE_NOT_FOUND` | 404 | Resource absent or intentionally concealed |
| `QUEUE_CAPACITY_FULL` | 409 | No capacity remains |
| `ACTIVE_QUEUE_ALREADY_EXISTS` | 409 | Same phone/service/date has an active ticket |
| `INVALID_QUEUE_TRANSITION` | 409 | Current state does not permit the operation |
| `CHECK_IN_TOO_EARLY` | 409 | Check-in window has not opened |
| `CHECK_IN_WINDOW_EXPIRED` | 409 | Check-in deadline passed |
| `SERVICE_CLOSED` | 409 | Schedule/exception/status prevents operation |
| `COUNTER_NOT_AVAILABLE` | 409 | Counter/session is unavailable or incompatible |
| `IDEMPOTENCY_CONFLICT` | 409 | Same key was reused with a different fingerprint |
| `RATE_LIMIT_EXCEEDED` | 429 | Rate limit exceeded; include `Retry-After` |
| `INTERNAL_ERROR` | 500 | Unexpected server error with request ID only |

Do not return stack traces, SQL text, constraint names, provider secrets, token values, or internal implementation details. Log one structured root error with request context and a redacted cause.

## 18. Idempotency

Require `Idempotency-Key` for public booking and call-next; strongly recommend it for check-in, cancellation, complete, and provider notification creation.

- Hash the raw key before storage.
- Scope keys by operation and authenticated/public principal.
- Fingerprint canonical method, route, actor/resource scope, and normalized request body.
- Insert/claim `idempotency_keys` in the same transaction as the domain mutation.
- Store final HTTP status and safe response body only after the mutation succeeds.
- Same key and fingerprint returns the stored response, including the originally selected ticket for call-next.
- Same key with a different fingerprint returns `IDEMPOTENCY_CONFLICT`.
- An in-progress duplicate waits briefly or returns a documented retry response; it must not execute concurrently.
- Failed validation may be replayed without a durable key; committed domain failures may store their deterministic response.
- Recommended retention is at least 24 hours for customer mutations and one operational day beyond service date for call-next; exact TTL is configurable and requires traffic review.
- Provider notification dedupe uses a durable unique key such as `(ticket_id, domain_event_id, channel, template_version)`.

Redis may cache completed responses, but PostgreSQL owns idempotency correctness.

## 19. Authentication and Authorization

### Authentication design recommendation

Use opaque, CSPRNG server-side session credentials in `Secure`, `HttpOnly`, `SameSite=Lax` cookies. Store only token hashes in PostgreSQL. Use a short-lived access session and a rotating longer-lived refresh session; TTLs are configuration, not hard-coded product policy. Rotation invalidates the prior refresh credential. Logout revokes the current session; password/role/status changes may revoke all user sessions.

Passwords use Argon2id or bcrypt with reviewed parameters. Do not implement hashing manually. Login is rate-limited by normalized account and source IP, uses generic failure messages, and emits security audit/metrics without passwords.

Because cookie authentication is selected, state-changing requests require CSRF protection through same-site deployment plus an origin check and CSRF token. If frontend and API use different sites, explicitly redesign CORS/cookie/CSRF behavior before deployment.

### Authorization layers

1. Route middleware verifies a session and coarse permission.
2. Application service checks permission for the requested operation.
3. Repository/application lookup applies resource and organization scope.
4. Location-bound operations require a matching `user_locations` grant unless the role has approved global scope.
5. Field-level output filtering masks PII based on capability.

### Permission codes

| Permission | Typical roles |
|---|---|
| `locations.read` | Staff, Supervisor, Location Admin, Super Admin |
| `locations.manage` | Location Admin scoped; Super Admin global |
| `services.read` | Staff, Supervisor, Admin |
| `services.manage` | Location Admin scoped; Super Admin |
| `schedules.manage` | Location Admin scoped; Super Admin; limited Supervisor only if explicitly granted |
| `counters.read` | Staff and above |
| `counters.manage` | Location Admin, Super Admin |
| `counters.operate` | Staff, Supervisor, Admin |
| `queues.create_walkin` | Staff and above |
| `queues.read` | Staff limited; Supervisor/Admin scoped or global |
| `queues.call` | Staff and above at authorized location |
| `queues.recall` | Staff and above |
| `queues.skip` | Staff and above; reason required |
| `queues.serve` | Staff and above |
| `queues.complete` | Staff and above |
| `queues.cancel` | Limited staff or higher according to policy |
| `queues.no_show` | Limited staff/Supervisor/Admin according to policy |
| `queues.restore` | Supervisor/Admin unless explicitly delegated |
| `queues.override_priority` | Supervisor/Admin; reason and audit required |
| `reports.read` | Limited Staff, Supervisor, Admin by scope |
| `audit_logs.read` | Limited Supervisor, Admin |
| `users.manage` | Super Admin; scoped Location Admin only if approved |
| `roles.manage` | Super Admin |

The `Viewer` label grants no implicit internal capability. Public display access is privacy-safe and separate.

## 20. Public Ticket Security

Customers access a ticket through an unguessable `publicId` without an account.

- Generate at least 128 bits of random entropy; never encode an internal ID or queue sequence.
- Rate-limit lookup, check-in, cancellation, and recovery separately.
- Return 404 for invalid identifiers without revealing whether a nearby ticket exists.
- Mask phone numbers and omit full names unless essential to the ticket owner experience; never expose service-specific sensitive fields by default.
- Expose queue number, status, location, service, service date, current called number, queues ahead, estimate, check-in deadline/instructions, and allowed actions.
- Do not expose staff notes, internal IDs, audit history, full phone, other customers, priority evidence, or provider errors.
- Permit public-token rotation if exposed. Token expiration after ticket/retention completion is recommended, but the exact recovery and expiration policy requires approval.
- A QR on the digital ticket may encode the public URL; an on-site check-in QR should encode a separate short-lived location proof.

## 21. Real-Time Design

### Selection

**Recommend SSE for MVP** because Antrein's realtime traffic is predominantly server-to-client: status hints, current calls, counter state, and service state. Mutations continue through REST. WebSocket is unnecessary unless a later bidirectional requirement is demonstrated.

### Endpoints and scopes

- `GET /api/v1/queues/{publicId}/events`: public capability, ticket-scoped.
- `GET /api/v1/staff/realtime?locationId=...`: authenticated and location-scoped.
- `GET /api/v1/displays/{locationCode}/events`: privacy-safe location display stream.

Event envelope:

```text
id: 01J...
event: queue.updated
data: {"version":12,"publicId":"q_...","occurredAt":"..."}
```

- Send a heartbeat comment approximately every 15–30 seconds; exact interval is configuration.
- Persist durable event IDs in outbox/event history. Honor `Last-Event-ID` when retained events can be replayed; otherwise send `reconcile.required`.
- Browser reconnect uses exponential backoff with jitter and the last event ID.
- After every reconnect or sequence gap, the client refetches current REST state before rendering authoritative status.
- Polling fallback uses conditional requests/versioning and a bounded interval appropriate to the five-second target.
- Realtime events are notifications, not authoritative state.

For one API replica, an outbox dispatcher can fan out in-process. For horizontal scaling, recommended Redis pub/sub distributes already-committed event hints to SSE nodes. If Redis fails, streams may miss hints; clients poll/reconnect/refetch, while queue mutations continue against PostgreSQL.

## 22. Domain Events and Background Jobs

Event types include:

- `queue.created`
- `queue.checked_in`
- `queue.near_turn`
- `queue.called`
- `queue.recalled`
- `queue.serving`
- `queue.completed`
- `queue.cancelled`
- `queue.skipped`
- `queue.no_show`
- `queue.expired`
- `counter.opened`
- `counter.closed`
- `service.closed`

### Transactional outbox

Use a transactional outbox for MVP. Realtime delivery, notification creation, and derived processing must not be lost between database commit and process publication.

- Insert `outbox_events` in the same transaction as the aggregate mutation.
- A worker polls due rows using `FOR UPDATE SKIP LOCKED`, claims a bounded batch, and publishes/processes them.
- Mark an event published only after local consumers have durably recorded their work or an external broker/fanout accepts it.
- Retry transient failures with exponential backoff and jitter.
- After a configured maximum or age, mark dead-lettered, alert operations, and retain diagnostic metadata without secrets.
- Consumers use event ID/dedupe constraints and are idempotent.
- Retain published events long enough for incident replay and realtime reconciliation; exact retention is configurable.
- Scheduled jobs evaluate expiry/no-show policies, near-turn thresholds, notification retries, and retention. Use database-backed job ownership so worker restart is safe.

## 23. Notification Design

### MVP channels

- In-page updates through REST/SSE.
- Browser notifications only with customer permission and browser support.
- Configurable near-turn alerts and status alerts for called, skipped, cancelled, and completed.

WhatsApp, SMS, and email are future channels unless separately approved.

- Version templates by event type, channel, and language.
- Store statuses such as `PENDING`, `SENDING`, `SENT`, `FAILED_RETRYABLE`, and `FAILED_FINAL`.
- Use a unique dedupe key per event/channel/template.
- Apply bounded provider timeout; never hold a queue transaction open while calling a provider.
- Retry transient errors with backoff; do not retry permanent destination/template errors indefinitely.
- Store provider response codes and redacted errors, not full sensitive payloads.
- Require applicable consent and honor notification preferences.
- Alert on sustained failure rate.

A successful booking remains committed when notification delivery fails. The web ticket is the primary source of truth.

## 24. Redis Usage

Redis is optional. PostgreSQL remains authoritative.

| Use | Key format | TTL/invalidation | Redis failure behavior |
|---|---|---|---|
| Rate limiting | `rl:{operation}:{principalHash}:{window}` | Window TTL | Use conservative in-process fallback for reads; fail closed or apply database/gateway limit for abuse-sensitive mutations |
| Session acceleration | `session:{tokenHash}` | No longer than session expiry; revoke/delete on change | Read PostgreSQL; never accept a cache-only session |
| Public read cache | `ticket:{publicId}:v{version}` or `availability:{service}:{date}` | Seconds; invalidate from committed outbox | Bypass cache and read PostgreSQL |
| Idempotency response cache | `idem:{scope}:{keyHash}` | No longer than DB idempotency record | Read PostgreSQL; correctness unchanged |
| Realtime pub/sub | channels `rt:ticket:{publicId}`, `rt:location:{id}` | No persistence | SSE clients poll/refetch; events remain in outbox |

Do not use Redis for queue numbers, capacity truth, ticket status, call-next ownership, or audit history. PostgreSQL row locks take precedence over distributed locks. Add a Redis lock only for a proven non-database coordination problem and document lease, fencing, and failure semantics.

## 25. Frontend Design

Use Next.js with Tailwind CSS. Recommend App Router for a new repository, subject to approval during bootstrap; use one routing convention consistently.

### Applications and routes

- **Customer:** `/`, `/locations/[code]/services`, `/book`, `/q/[publicId]`, `/q/[publicId]/check-in`.
- **Staff:** `/staff/login`, `/staff/counter`, `/staff/queues`, `/staff/walk-in`.
- **Admin/Supervisor:** `/admin/operations`, `/admin/locations`, `/admin/services`, `/admin/schedules`, `/admin/counters`, `/admin/users`, `/admin/reports`, `/admin/audit`.
- **Display:** `/display/[locationCode]`.

Organize `src/features` by domain, with typed API DTOs generated from or checked against OpenAPI. A single API client adds request ID, credentials, idempotency keys, timeout, and error mapping. Keep server state separate from local form/UI state. The exact server-state library is open; prefer built-in capabilities or an existing dependency before adding one.

- Authentication state comes from a server-validated session endpoint, never only a client role claim.
- Form validation improves UX but backend validation remains authoritative.
- SSE updates invalidate/refetch queries rather than directly becoming the truth.
- Permission-based controls use server-provided capabilities; direct route access must still be rejected by the API.
- Mobile customer UI supports 320 px width. Staff actions are large, unambiguous, and double-submit protected.
- Offline/disconnected banners distinguish cached display from authoritative availability.

The ticket page prominently shows queue number, status label/icon, current called number, queues ahead, estimated call time/range, location, service, check-in action, cancellation action, and ticket QR. It also shows arrival instructions and the estimate disclaimer.

## 26. Frontend State Handling

Apply these states to every major page where relevant:

| State | Required behavior |
|---|---|
| Initial loading | Stable skeleton/spinner with accessible label; do not flash unauthorized controls |
| Empty | Explain absence and next action, e.g. no eligible ticket or no configured service |
| Validation | Associate field errors with inputs; preserve safe input; focus the first invalid field |
| API error | Show safe message and request ID; offer retry only when safe |
| Unauthorized | Redirect internal users to login while preserving safe return path |
| Forbidden | Show lack of permission; do not masquerade as mutation success |
| Offline | Show disconnected banner; disable correctness-sensitive mutations unless they can reach the server |
| Realtime disconnected | Keep last known state labeled stale, reconnect, poll, and refetch |
| Retry | Reuse idempotency key for the same mutation; generate a new key only for a new user intent |
| Mutation success | Render only after server confirmation; update from returned authoritative state, then refetch if needed |

Major-page specifics:

- Booking: availability is advisory until POST succeeds; capacity conflict returns to selection without claiming success.
- Ticket: distinguish terminal, not-yet-check-in, checked-in, called, and serving instructions.
- Staff counter: disable action during request; reconcile active ticket/session after timeout or reconnect.
- Admin lists: loading, empty filters, pagination, validation, conflict, and permission states.
- Display: preserve last calls briefly during reconnect, visibly mark stale/disconnected, and reveal no PII.

## 27. Accessibility

Target WCAG 2.1 AA for primary journeys.

- Use semantic landmarks, headings, lists, forms, tables, and buttons.
- Support complete keyboard navigation and visible focus.
- Give controls and icons accessible names; associate help/error text with form fields.
- Move focus to meaningful headings/errors after route or mutation changes.
- Use touch targets of practical mobile size and adequate spacing.
- Meet text and non-text contrast requirements.
- Announce queue status and validation changes through restrained ARIA live regions.
- Respect `prefers-reduced-motion`; no essential meaning may depend on animation.
- Pair status colors with text and icons.
- Test primary flows with keyboard and at least one screen reader.

## 28. Security Design

- Terminate HTTPS at the reverse proxy/load balancer; redirect HTTP and use HSTS after domain validation.
- Apply CSP, `X-Content-Type-Options`, referrer policy, frame restrictions, and appropriate permissions policy.
- Restrict CORS to explicit origins; do not combine wildcard origin with credentials.
- For cookie sessions, use SameSite cookies, origin validation, and CSRF tokens for mutations.
- Prevent XSS through React escaping, safe rendering, CSP, and prohibition of unsanitized HTML.
- Prevent SQL injection with parameterized queries; never concatenate user input into SQL or sort clauses.
- Validate DTOs, normalize phone/login values, enforce bounds, and encode outputs by context.
- Rate-limit registration, login, recovery, public ticket lookup, check-in, and cancellation.
- Store secrets in environment/secret manager, never source control or logs.
- Use least-privilege database roles: migration role, runtime API role, worker role, and read-only reporting role where feasible.
- Encrypt backups and provider connections. Consider field-level encryption for phone and sensitive service data after risk review.
- Scan Go modules, npm dependencies, containers, and secrets in CI.

Never log passwords, access/refresh/session tokens, OTPs, public ticket tokens, full sensitive customer identifiers, or private uploaded documents. Document upload is not currently in scope.

## 29. Timezone and Date Handling

- Store every instant as PostgreSQL `timestamptz` and serialize as ISO 8601 UTC (`Z`) unless a response explicitly includes a local representation with offset.
- Store location timezone as an IANA name such as `Asia/Jakarta`.
- Store the queue **service date** as PostgreSQL `date`; derive and validate it using the location timezone.
- Store recurring local opening/cutoff values as `time` plus weekday and timezone inherited from location.
- Daily queue reset is a new sequence row for the local service date, not UTC midnight.
- Use Go's timezone database and `time.LoadLocation`; fail configuration validation for unknown zones.
- IANA rules handle daylight-saving changes for locations that observe DST. Resolve ambiguous/nonexistent local times through a documented policy and tests rather than fixed offsets.
- Booking horizon and same-day cutoffs compare server time converted to location-local time.
- Never use application server local timezone as a business rule; run containers in UTC.

Definitions:

| Value | Meaning |
|---|---|
| Service date | Local calendar date on which service is intended; key for capacity and numbering |
| Booking timestamp | UTC instant when creation committed |
| Estimated call timestamp | Recomputed UTC instant/range; informational only |
| Check-in timestamp | UTC instant valid check-in committed |
| Called timestamp | UTC instant first call committed; each recall also has its own call instant |
| Service start timestamp | UTC instant `SERVING` committed |
| Completion timestamp | UTC instant `COMPLETED` committed |

## 30. Audit Logging

Audit records include actor type/ID, action, entity type/ID, redacted before/after values, reason, UTC timestamp, request ID, source IP, user agent, and location context when relevant.

Audit at least:

- Priority changes and manual queue movement.
- Cancellation and whether capacity was restored.
- Skipped-ticket restoration/reassignment.
- No-show actions and policy/actor.
- Service closure/activation.
- Capacity, schedule, holiday, check-in, and lateness-policy changes.
- Counter/service compatibility changes.
- User creation/status/location changes.
- Role and permission changes.
- Authentication success/failure/revocation where appropriate.

Create audit data in the same transaction as a critical state change. Database grants deny update/delete to ordinary API and staff roles. Audit read access is permission- and location-scoped. Redact secrets and unnecessary PII in before/after JSON. Exact audit retention requires legal and organizational approval; until then, do not implement automatic deletion.

## 31. Observability

- Emit structured JSON logs with timestamp, level, service, environment, request ID, route template, actor ID where safe, location ID, duration, outcome, and redacted error category.
- Capture unexpected errors centrally; avoid error-level duplication across repository/service/handler layers.
- `GET /healthz` reports process liveness without dependency checks.
- `GET /readyz` checks ability to serve critical traffic, including PostgreSQL and migration compatibility; Redis/provider health must not make queue API unready unless configured as mandatory.
- Build dashboards for API, database, queues, realtime, workers, and notifications.
- Alert on sustained booking errors, PostgreSQL unavailability, outbox backlog, failed backups, high latency/error rate, and notification/realtime degradation.
- Optional distributed tracing may be added after core metrics/logging; propagate request/correlation IDs first.

Metrics include booking success/failure by reason, active tickets, queue wait time, service duration, no-show/cancellation rates, API latency/error rate, database pool usage/wait, active SSE connections, update delay, notification delivery rate, outbox depth/age, and background-job failures.

## 32. Data Retention and Privacy

Collect only name, phone, consent, and approved service-specific fields required for delivery. Store a normalized keyed phone hash for duplicate detection and protected/encrypted phone value if operational retrieval is required. Mask values in UI, logs, audit payloads, reports, and support tooling unless the actor needs full access.

Exact legal retention periods are unknown and require verification against organizational policy and applicable data-protection law. Before production, approve:

- Active and terminal ticket PII retention.
- Anonymization schedule and irreversible method.
- Whether aggregate reports can retain de-identified facts after ticket anonymization.
- Audit-log retention and legal hold.
- Backup retention and expiry propagation.
- Customer access/deletion procedure and exceptions.

Delete or anonymize PII through controlled jobs with audit and retry. Do not break referential/reporting integrity; replace identity fields while preserving non-identifying operational measures when permitted. Restrict reporting exports and expire generated files.

## 33. Failure Handling

| Failure | Required behavior |
|---|---|
| PostgreSQL unavailable | Readiness fails; reject all queue mutations; do not fall back to Redis or memory; safe cached public reads must be labeled stale if allowed |
| Redis unavailable | Continue PostgreSQL-backed operations; bypass cache/rate-limit fallback as configured; SSE may poll/refetch |
| Notification provider unavailable | Keep queue commit; persist retryable failure; back off and alert |
| Realtime connection fails | Client reconnects with last event ID, polls, and refetches state |
| Worker crashes | PostgreSQL outbox/jobs remain pending; another/restarted worker resumes idempotently |
| Duplicate request | Replay same-key response or return idempotency conflict; constraints prevent duplicate mutation |
| Application restarts | PostgreSQL state survives; sessions survive if valid; clients reconcile counter/ticket state |
| Deployment during active queues | Drain HTTP/SSE, stop accepting new work, finish short transactions, reconnect clients, keep schema backward compatible |
| Counter device disconnects | Counter session remains explicit until timeout/manual close policy; no automatic ticket mutation without approved policy; another device reconciles state |
| Transaction partially fails | PostgreSQL rolls back all ticket/event/audit/outbox changes; return safe error |
| Server clocks differ | Use database/server UTC with NTP monitoring; business timezone conversion is explicit; alert on clock skew |

Use short transaction timeouts and bounded retries for deadlocks/serialization failures. Never report success before commit. Graceful degradation is allowed only for cache, realtime hints, and external notification delivery—not queue correctness.

## 34. Deployment Design

### MVP topology

```mermaid
flowchart TB
    USERS[Browsers and Public Displays] --> LB[Reverse Proxy / Load Balancer\nTLS + Rate Limits]
    LB --> FE1[Next.js Frontend Container]
    LB --> API1[Go API Container]
    API1 --> PG[(Managed PostgreSQL)]
    API1 --> R[(Optional Redis)]
    W[Go Worker Container] --> PG
    W --> R
    W --> NP[Optional Notification Provider]
    API1 --> LOG[Central Logs / Metrics]
    FE1 --> LOG
    W --> LOG
    PG --> B[Encrypted Backup Storage]
```

Maintain development, staging, and production environments with separate databases, secrets, domains, and notification credentials. Staging must exercise migrations, concurrency, backup restore, health checks, and pilot workflows.

- Configuration comes from environment variables/secret manager and is validated at startup.
- Images are immutable and versioned.
- Deployment order: backup/verification, backward-compatible migration, worker/API rollout, frontend rollout, post-deploy checks, then destructive cleanup only in a later release.
- Rollback application images only when compatible with the migrated schema. Use forward fixes for irreversible data migrations.
- API instances drain connections and stop taking new work before termination; SSE reconnects automatically.
- Run automated backups and periodically restore into an isolated environment.
- Low-downtime changes use expand-and-contract schema migrations and rolling deployment.

## 35. Configuration

All mandatory configuration is validated before readiness. Secret values are never printed.

### Application

```text
APP_ENV
HTTP_PORT
PUBLIC_APP_URL
ADMIN_APP_URL
DEFAULT_TIMEZONE          # fallback/config validation only; never overrides a location silently
SHUTDOWN_GRACE_PERIOD
```

### Database

```text
DATABASE_URL
DATABASE_MAX_OPEN_CONNS
DATABASE_MAX_IDLE_CONNS
DATABASE_CONN_MAX_LIFETIME
DATABASE_STATEMENT_TIMEOUT
MIGRATIONS_ENABLED
```

### Redis (optional)

```text
REDIS_ENABLED
REDIS_URL
REDIS_PREFIX
REDIS_CONNECT_TIMEOUT
```

### Authentication

```text
SESSION_COOKIE_NAME
SESSION_ACCESS_TTL
SESSION_REFRESH_TTL
SESSION_SIGNING_KEY
CSRF_SECRET
PASSWORD_HASH_PARAMETERS
LOGIN_RATE_LIMIT
```

### Realtime

```text
SSE_HEARTBEAT_INTERVAL
SSE_MAX_CONNECTIONS
SSE_EVENT_RETENTION
POLLING_FALLBACK_INTERVAL
```

### Notifications

```text
NOTIFICATION_PROVIDER      # web-only for MVP unless another channel is approved
NOTIFICATION_WORKER_COUNT
NOTIFICATION_TIMEOUT
NOTIFICATION_MAX_ATTEMPTS
WHATSAPP_API_URL            # optional post-MVP
WHATSAPP_API_TOKEN          # optional secret, post-MVP
```

### Logging and monitoring

```text
LOG_LEVEL
LOG_FORMAT
METRICS_ENABLED
METRICS_PORT
ERROR_TRACKING_DSN
RATE_LIMIT_ENABLED
```

Production startup fails for missing database, authentication, or public URL configuration. Optional Redis/provider failures are surfaced but follow documented degradation behavior.

## 36. Database Migration Strategy

- Store ordered, versioned migrations in `backend/migrations`; one migration owner/reviewer is identified per change.
- CI creates a fresh PostgreSQL database, applies all migrations, and runs schema/integration tests.
- Prefer forward migrations. A down migration is required only when safe; irreversible changes include explicit recovery/forward-fix notes.
- Use expand-and-contract: add nullable/new structures, deploy dual-compatible code, backfill, switch reads/writes, then enforce/remove in a later release.
- Data migrations are resumable, idempotent, observable, and separate from long blocking schema transactions when needed.
- On large tables, use batched backfills, short lock timeouts, and `CREATE INDEX CONCURRENTLY` outside a transaction when appropriate.
- Apply migrations before code that requires the new schema; retain backward compatibility through rolling deployment.
- Never perform untracked manual schema changes. Emergency changes must be captured immediately as reviewed migrations and incident records.

## 37. Testing Strategy

### Unit Tests

Test queue state transitions, terminal-state rejection, queue ordering, availability, sequence allocation policy, active duplicates, priority validation, check-in windows, late-arrival/no-show policy, cancellation capacity restoration, waiting estimates, timezone boundaries, and permission decisions. Use injected clocks and deterministic IDs.

### Integration Tests

Use real PostgreSQL for repositories, migrations, unique/check/FK constraints, transaction rollback, row locks, active counter-session uniqueness, idempotency rows, outbox processing, session revocation, and reporting queries. Redis/provider adapters may use dedicated test instances or contract fakes where correctness is not authoritative.

### API Tests

Cover DTO validation, authentication, CSRF, authorization, location scope, masking, error envelopes, idempotent replay/conflict, rate limiting, pagination, filtering, sorting, and OpenAPI conformance.

### End-to-End Tests

Cover customer booking/retrieval/check-in/cancellation, walk-in shared numbering, staff counter open/call/recall/skip/serve/complete, no-show, service closure, supervisor restoration, public display privacy, realtime updates, disconnect/reconnect, and polling fallback.

### Concurrency Tests

Run against PostgreSQL with synchronized goroutines/processes:

1. Two or more customers request the final slot; exactly one booking commits.
2. Many online and walk-in requests allocate unique monotonically increasing numbers for the same service-day.
3. Two staff call next simultaneously; each ticket is claimed at most once.
4. Duplicate retries with one idempotency key return one resource/response.
5. Different payloads with one idempotency key return `IDEMPOTENCY_CONFLICT`.

Critical failing tests block completion and deployment.

## 38. Performance and Scalability

PRD targets: customer page load within three seconds, read API p95 below 500 ms excluding third parties, realtime delivery within five seconds, at least 1,000 active tickets per location/day, and 99.5% monthly availability.

- Index queue selection, public token lookup, active duplicate detection, service-day capacity, counter sessions, reports, and outbox polling.
- Use bounded PostgreSQL pools sized across all API/worker replicas; monitor wait and saturation.
- Require cursor pagination for large lists and reports; CSV exports may run asynchronously when measured size warrants it.
- Inspect query plans for queue selection and reports with realistic data distributions.
- Cache public/reference reads only after correctness and invalidation are documented.
- Scale stateless API and Next.js horizontally. Each mutation remains safe through PostgreSQL constraints/locks.
- Scale SSE nodes with Redis pub/sub hints or outbox consumption and client reconciliation.
- Scale workers with `SKIP LOCKED` batch claims and idempotent consumers.
- Load test booking, final-capacity contention, call-next contention, public ticket reads, SSE connections, and reports.

No scale beyond PRD targets is claimed. Peak requests per second, branch count, concurrent staff, and connection count remain inputs to capacity testing.

## 39. Architecture Decision Summary

| Decision | Selected approach | Reason | Tradeoff |
|---|---|---|---|
| Application architecture | Modular monolith; Go API/worker + Next.js frontend | Approved, transaction-friendly, operationally simple | Modules share release and database |
| Primary database | PostgreSQL authoritative state | Strong transactions, constraints, locks | Requires careful schema/index/pool operations |
| Backend/frontend | Go; Next.js + Tailwind CSS | Explicitly approved in `AGENTS.md` | Framework/library details remain open |
| Realtime | SSE recommendation with polling fallback | Mostly server-to-client; simpler than WebSocket | Reconnect/fanout required; REST handles mutations |
| Queue numbering | Daily `queue_sequences` row lock + unique constraint | Atomic and timezone-scoped | Serializes bookings per service-day; acceptable at MVP scale |
| Capacity protection | Same service-day lock and in-transaction recheck | Protects final slot | Availability reads remain advisory |
| Queue claiming | `FOR UPDATE SKIP LOCKED` + same-transaction update | Prevents double claim without long waits | Brief lock can cause temporary skip; transactions must be short |
| Event reliability | PostgreSQL transactional outbox | No event loss after committed mutation | Adds worker/table operations and cleanup |
| Time handling | UTC instants + location IANA timezone + local service date | Correct reset/schedule semantics | Requires explicit conversion/testing |
| Redis | Optional cache/rate-limit/realtime transport only | Improves performance without owning truth | Degraded realtime/cache on outage |
| Authentication | Recommended opaque server-side session cookies with rotation | Revocable and browser-safe | Requires CSRF design and session storage |
| Public ticket access | Independent random public ID | Guest access without enumeration | Token recovery/expiry policy needed |

## 40. Risks and Tradeoffs

| Risk | Impact | Likelihood | Mitigation | Residual risk |
|---|---|---:|---|---|
| Duplicate queue numbers | Customer/operational conflict | Medium without controls | Sequence row lock, unique index, concurrency tests | Low; retries/operations still needed |
| Incorrect ordering | Perceived unfairness | Medium | Deterministic registration-time FIFO among checked-in tickets, policy snapshots, audit, tests | Priority/late policy remains unresolved |
| Concurrent ticket claiming | Two counters serve one ticket | Medium | Row lock, guarded update, idempotency, short transaction | Low; operator intervention may still be needed after device timeout |
| Inaccurate estimates | Late arrival and reduced trust | High | Explainable rolling duration, recalculation, ranges/disclaimer | Medium due to variable service time |
| Realtime instability | Stale screens/tickets | Medium | SSE reconnect, heartbeat, polling, refetch | Temporary delay remains possible |
| Provider failure | Missed optional alerts | Medium | Outbox, retries, metrics, web ticket truth | Customer may not see alert |
| Timezone errors | Wrong date/sequence/cutoff | Medium | IANA zones, UTC instants, local dates, boundary tests | Policy ambiguity around DST edge cases |
| Excessive MVP scope | Delay and quality loss | High | MoSCoW, phase gates, explicit approval | Should-have pressure remains |
| Missing audit data | Unresolvable disputes/security gap | Medium | Same-transaction audit/events, DB immutability, tests | Redaction/retention decisions required |
| Slow reports | Operational/API degradation | Medium | Read indexes, pagination, async export/read replica later | Large historical datasets may require extraction |
| Redis as accidental truth | State loss/inconsistency | Medium | Explicit fallbacks; all invariants in PostgreSQL | Team discipline and review required |
| Tight module coupling | Hard extraction/testing | Medium | Interfaces, dependency rules, no cross-table mutation | Shared database encourages shortcuts |
| Sequence lock contention | Booking latency | Low at stated scale | Scope lock per service-day; short transactions; load test | Hot single service may need later redesign |
| PII exposure | Legal/reputational harm | Medium | Minimization, masking, RBAC, random IDs, encryption review | Legal requirements unresolved |

## 41. Implementation Sequence

1. **Repository and infrastructure setup:** initialize Go module, Next.js/Tailwind app, CI, local PostgreSQL, lint/test/build commands, config validation, and OpenAPI skeleton.
2. **Database schema and migrations:** identifiers, organizations/locations, RBAC, service configuration, queue tables, constraints, idempotency, audit, and outbox. Later phases depend on stable constraints.
3. **Authentication and RBAC:** internal sessions, password hashing, permission/location scope, and audit; required before protected workflows.
4. **Locations, services, schedules, holidays, and counters:** configuration and public read models establish availability inputs.
5. **Availability and capacity:** timezone-correct schedule resolution and transactional capacity model.
6. **Queue booking and safe numbering:** booking transaction, duplicate prevention, idempotency, concurrency tests, and public token security.
7. **Customer ticket page:** public retrieval, prominent status, privacy, loading/error/offline states.
8. **Counter sessions:** exclusive sessions and compatibility checks.
9. **Safe next-ticket claiming:** deterministic selection, locks, call records, idempotency, concurrency tests.
10. **Queue transitions:** recall, skip, serve, complete, cancel, no-show/expiry/restore only under approved policies.
11. **Check-in:** on-site mechanism, windows, proof, ordering effects, and assisted workflow.
12. **Realtime:** outbox-driven SSE, reconnect, reconciliation, display stream, polling fallback.
13. **Notifications:** browser/in-page MVP notifications, retry and failure observability.
14. **Reports:** required metrics, filters, access control, and CSV.
15. **Audit hardening:** immutable access, coverage tests, redaction, search.
16. **Security hardening:** headers, CSRF/CORS, rate limits, secret/dependency scans, PII review.
17. **Load and failure testing:** capacity/claim contention, SSE, pool sizing, worker/restart/provider failures.
18. **Production readiness:** backups/restores, dashboards/alerts, staging pilot, migration/rollback/runbooks, UAT.

Do not build ticket UI before defining stable booking/public-read contracts. Do not build call-next before counter sessions and database constraints. Realtime and notifications consume committed outbox events and therefore follow core transitions.

## 42. Open Technical Questions

### Product/operational decisions required

- Exact check-in mechanism: location QR, location code, staff assistance, or combination.
- Check-in opening time, deadline, late-arrival handling, recall count/timing, and no-show-versus-expired policy.
- Priority categories, evidence, verifier, and ordering algorithm.
- Booking horizon and same-day cutoff.
- Whether online and walk-in share only sequence or also one capacity quota; PRD confirms shared sequence.
- Whether customer OTP recovery is required and which provider exists.
- Notification thresholds and whether any external channel is mandatory at launch.
- Customer, audit, report, and backup retention periods.
- Public-display voice announcement requirement.
- Whether sensitive service-specific fields or document uploads are required; uploads are not currently specified.

### Engineering/provider decisions

- Go HTTP router/framework, SQL access approach, migration tool, validator, logger, and UUID implementation.
- Next.js App Router approval and server-state/form libraries.
- Final approval of SSE recommendation versus WebSocket.
- Session cookie topology, exact access/refresh TTLs, and same-site deployment domains.
- Whether Redis is needed at initial launch or only after horizontal scaling.
- Notification/browser-push implementation and future WhatsApp/SMS/email provider.
- Deployment/cloud provider, managed PostgreSQL, backup service, and observability stack.
- Peak requests per second, branch/service/counter counts, concurrent officers, and SSE connection targets.
- Single-organization deployment confirmation. Multi-organization SaaS is post-MVP.
- Exact outbox retention, idempotency retention, and dead-letter operational process.

These questions do not block schema/interface scaffolding when represented as explicit configuration or adapter boundaries, but policy-dependent transitions must not ship without approved answers.

## 43. Final Technical Summary

Antrein should be implemented as a modular monolith with a Go API and worker, a Next.js/Tailwind frontend, and PostgreSQL as the sole authoritative queue store. Daily queue numbers use a location-timezone service date, a dedicated sequence row locked in the booking transaction, and a final unique constraint. Call-next selects deterministic eligible `CHECKED_IN` tickets using `FOR UPDATE SKIP LOCKED` and updates the selected ticket in the same transaction.

SSE is the recommended MVP realtime mechanism, with polling and mandatory REST refetch after reconnect. A PostgreSQL transactional outbox provides durable event delivery to realtime and notification workers; Redis is optional transport/cache infrastructure and never queue truth. Opaque revocable browser sessions, layered RBAC/location scope, random public ticket IDs, immutable audit records, and backend validation protect sensitive operations.

The main risks are concurrency errors, unresolved queue policies, timezone mistakes, inaccurate estimates, realtime/provider degradation, missing audit data, and MVP scope expansion. Blocking product decisions are the exact check-in/lateness/no-show/priority rules, retention policy, capacity sharing, OTP/notification requirements, and operational volume. Blocking engineering selections are the concrete Go/Next libraries, deployment provider, session topology, and final SSE approval. None may override `PRD.md` or `AGENTS.md` without explicit approval.
