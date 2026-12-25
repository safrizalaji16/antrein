# Antrein Open Questions Register

- **Status:** Active decision traceability baseline
- **Related backlog task:** DOC-006
- **Last reconciled:** 2026-08-04
- **Authoritative sources:** `PRD.md` §23 and `DESIGN.md` §42

This register traces every numbered PRD open question and every bullet in the DESIGN product/operational and engineering/provider lists. It does not rewrite either source. No decision record may override `PRD.md` or `AGENTS.md`; a conflict must be escalated and the affected work remains blocked.

## Disposition contract

- **Approved** means an accepted ADR or approved versioned policy answers the question inside its stated boundary. It does not prove that downstream code, configuration, testing, or deployment exists.
- **Deferred** means the choice is intentionally postponed and the cited boundary prohibits dependent release or implementation from guessing it.
- **Unresolved** means an owner must supply an input or approval before the named release gate can pass.
- A documentation example, proposal, interface seam, or validator result is not stakeholder approval.
- Production provider selection remains deferred. ADR-0005 authorizes only synthetic, local, non-production development at a USD 0 provider-spend ceiling.

The evidence column points to the current code, configuration, test, documentation, or backlog boundary affected by the decision. “No” in the release-blocker column means the question itself is settled; downstream implementation tasks can still be incomplete.

## PRD open-question trace

| ID | Question | Disposition | Decision or explicit deferral | Implementation/config/test/docs evidence | Release blocker | Resolution owner |
|---|---|---|---|---|---|---|
| PRD-OQ-01 | Launch industry | Approved | General-service MVP in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | `docs/product-decisions/queue-policies.md`; policy validator `scripts/validate-doc-001.py` | No | Product and operations |
| PRD-OQ-02 | One location or multiple branches | Unresolved | [`ADR-0001`](../adr/0001-go-backend-toolchain.md) preserves organization/location scope, while `ARCH-005` and `PERF-005` explicitly defer the exact launch organization, branch inventory, and traffic | `ARCH-005`, `PERF-005`, and their dependencies in `TASK.md` | Yes: pilot capacity and production topology | Product, operations, and platform owners |
| PRD-OQ-03 | Customer sign-in or OTP | Approved | Guest public capability is the MVP access mechanism; OTP is not approved in [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) and [`PRIVACY_POLICY_V1`](../policies/data-retention.md) | Channel/public-capability policy validators and future `PUBLIC-*`; no provider credential or SDK exists | No | Product, privacy, and operations |
| PRD-OQ-04 | Same-day or advance booking | Approved | Seven local calendar dates total in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | `scripts/validate-doc-001.py`; future schedule and availability tasks | No | Product and operations |
| PRD-OQ-05 | Lateness and recalls | Approved | Exact deadline, three-call initial cycle, restore, and no-show rules in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | `scripts/validate-doc-001.py`; audit reason catalog; future `QUEUE-*` tests | No | Product and operations |
| PRD-OQ-06 | On-site check-in mechanism | Approved | Rotating signed QR plus staff-assisted fallback in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator; `CHANNEL_POLICY_V1`; future `CHECKIN-*` | No | Product, operations, privacy, and accessibility |
| PRD-OQ-07 | Priority categories | Approved | Priority disabled for MVP in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator; backend must reject non-default priority | No | Product and operations |
| PRD-OQ-08 | Online/walk-in capacity | Approved | Shared capacity and shared sequence in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator; future database/queue concurrency tests | No | Product and operations |
| PRD-OQ-09 | Mandatory notification channels | Approved | Digital ticket and visual display are Must; local browser alerts are optional; external channels excluded by [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) | `scripts/validate-doc-003.py`; `NOTIFY-010` remains Blocked | No | Product, operations, privacy, procurement, and accessibility |
| PRD-OQ-10 | Printed tickets, displays, speakers | Approved | Visual display required, local voice optional/default off, printed kiosk excluded by [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) | Channel validator and future display/voice tests | No | Product, operations, procurement, and accessibility |
| PRD-OQ-11 | Expected operational volume | Unresolved | PRD floor is not an approved peak/load profile; `PERF-005` and `ARCH-005` explicitly require measurements and owner-supplied branch/service/counter/officer inputs | `PERF-005`, `ARCH-005`, and production capacity evidence in `TASK.md` | Yes: pilot sizing and production release | Product, operations, and platform owners |
| PRD-OQ-12 | Customer-data retention | Approved | Class-level periods and expiry actions in [`PRIVACY_POLICY_V1`](../policies/data-retention.md) | `scripts/validate-doc-002.py`; future deletion/backup implementation tests | No | Legal/privacy owner |

## DESIGN product/operational trace

| ID | Question | Disposition | Decision or explicit deferral | Implementation/config/test/docs evidence | Release blocker | Resolution owner |
|---|---|---|---|---|---|---|
| DESIGN-P-01 | Exact check-in mechanism | Approved | Rotating signed QR and audited staff assistance in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Queue policy validator and `CHANNEL_POLICY_V1` | No | Product and operations |
| DESIGN-P-02 | Check-in timing, late arrival, recalls, no-show/expired | Approved | Exact bounded behavior in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator and canonical audit reasons | No | Product and operations |
| DESIGN-P-03 | Priority eligibility and ordering | Approved | Disabled for MVP; registration-time FIFO in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator and future call-next tests | No | Product and operations |
| DESIGN-P-04 | Booking horizon and cutoff | Approved | Seven dates and 30-minute cutoff with explicit bounds in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator and future availability tests | No | Product and operations |
| DESIGN-P-05 | Online/walk-in sequence and quota | Approved | One shared sequence and capacity pool in [`QUEUE_POLICY_V1`](../product-decisions/queue-policies.md) | Policy validator and future final-capacity concurrency tests | No | Product and operations |
| DESIGN-P-06 | OTP recovery/provider | Approved | OTP excluded from MVP; verified support recovery only in [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) | Channel validator; `NOTIFY-010` is Blocked; provider/SDK absent | No | Product, privacy, procurement, and support |
| DESIGN-P-07 | Notification thresholds/external channels | Approved | Five/two thresholds; no WhatsApp/SMS/email/Web Push in [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) | Channel validator and future notification dedupe tests | No | Product, privacy, procurement, and operations |
| DESIGN-P-08 | Retention periods | Approved | Versioned schedule in [`PRIVACY_POLICY_V1`](../policies/data-retention.md) | Privacy validator and future retention jobs | No | Legal/privacy owner |
| DESIGN-P-09 | Public-display voice | Approved | Browser/OS SpeechSynthesis, default off, visual fallback in [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) | Channel validator and future accessibility/device UAT | No | Product, operations, and accessibility |
| DESIGN-P-10 | Sensitive fields/uploads | Approved | Specific personal data and unstructured uploads prohibited in [`PRIVACY_POLICY_V1`](../policies/data-retention.md) | Privacy validator; no upload field/storage exists | No | Legal/privacy and product owners |

## DESIGN engineering/provider trace

| ID | Question | Disposition | Decision or explicit deferral | Implementation/config/test/docs evidence | Release blocker | Resolution owner |
|---|---|---|---|---|---|---|
| DESIGN-E-01 | Go HTTP/SQL/migration/validation/logging/UUID stack | Approved | [`ADR-0001`](../adr/0001-go-backend-toolchain.md) | `backend/go.mod`, process tests, `scripts/validate-adr-0001.py`; adapters/migrations remain downstream | No | Engineering |
| DESIGN-E-02 | Next App Router and frontend libraries | Approved | [`ADR-0002`](../adr/0002-frontend-toolchain.md) | `frontend/package.json`, lockfile, lint/typecheck/test/build, `scripts/validate-adr-0002.py` | No | Engineering |
| DESIGN-E-03 | SSE versus WebSocket | Approved | SSE notification hints plus REST reconciliation in [`ADR-0004`](../adr/0004-sse-realtime-and-redis-scope.md) | `scripts/validate-adr-0004.py`; realtime implementation remains downstream | No | Engineering and operations |
| DESIGN-E-04 | Session topology and TTLs | Approved | Same-origin opaque PostgreSQL sessions in [`ADR-0003`](../adr/0003-browser-authentication-session-topology.md) | `scripts/validate-adr-0003.py`; auth implementation remains downstream | No | Engineering and security |
| DESIGN-E-05 | Redis launch need | Approved | Disabled for one realtime replica; required before horizontal SSE fan-out in [`ADR-0004`](../adr/0004-sse-realtime-and-redis-scope.md) | ADR validator; no Redis dependency currently exists | No | Engineering and operations |
| DESIGN-E-06 | Notifications/browser push/external providers | Approved | Local browser Notification API only; Web Push and external providers excluded in [`CHANNEL_POLICY_V1`](../product-decisions/channels.md) | Channel validator; `NOTIFY-010` remains Blocked | No | Product, privacy, procurement, accessibility, and engineering |
| DESIGN-E-07 | Cloud, PostgreSQL, backup, observability providers | Deferred | Local-only baseline in [`ADR-0005`](../adr/0005-free-local-development-and-deferred-production.md); production selection remains `ARCH-005` Blocked | `scripts/validate-adr-0005.py --interim`; no deployment configuration exists | Yes: any public pilot/staging/production release | Platform, operations, security/privacy, recovery, and finance owners |
| DESIGN-E-08 | Peak load and concurrency targets | Unresolved | PRD floors remain test baselines, not an approved production load profile | `PERF-005`, `ARCH-005`, and measured capacity tasks in `TASK.md` | Yes: pilot sizing and production capacity approval | Product, operations, and platform owners |
| DESIGN-E-09 | Single-organization launch scope | Approved | One explicitly configured organization while retaining organization scoping; SaaS tenancy excluded by [`ADR-0001`](../adr/0001-go-backend-toolchain.md) | ADR validation; future schema must retain organization IDs | No | Product and engineering |
| DESIGN-E-10 | Outbox/idempotency/dead-letter retention and operation | Deferred | Retention is approved in [`PRIVACY_POLICY_V1`](../policies/data-retention.md); dead-letter ownership/replay procedure waits for worker and operations tasks | Privacy validator; `NOTIFY-001`, `OBS-*`, and operations handbook tasks in `TASK.md` | Yes: worker/release operation until replay ownership and runbook exist | Backend, operations, security, and privacy owners |

## Release blockers and explicit deferrals

| Boundary | Current state | What is prohibited until resolution |
|---|---|---|
| Production provider/topology (`ARCH-005`) | Blocked; ADR-0005 is local-only and non-production | Public staging/production, production SLA/RPO/RTO/residency/recovery claims, paid provider resources |
| Operational volume (`PRD-OQ-11`, `DESIGN-E-08`) | Unresolved | Production sizing and pilot capacity approval based only on illustrative or minimum PRD numbers |
| Branch/deployment inventory (`PRD-OQ-02`) | Unresolved | Claiming a final branch topology or capacity model without owner-supplied inventory |
| Dead-letter operations (`DESIGN-E-10`) | Deferred until worker/observability/runbook implementation | Operating a release worker without named replay authority, bounded procedure, audit, and alert ownership |
| External messaging (`NOTIFY-010`) | Explicitly excluded and task Blocked | Vendor SDKs, credentials, templates, recipient collection, costs, or delivery promises |

These boundaries do not block pure contracts or local synthetic development that do not require the missing decision. They do block any dependent behavior that would otherwise invent a provider, volume, owner, legal basis, cost, or production guarantee.

## Change and supersession rules

1. Accepted ADRs and policies are immutable decision history. A materially changed decision receives a new version/ADR that names what it supersedes.
2. The ADR index records status, owner, date, supersession, and implementation/evidence links. Product and privacy indexes retain the versioned policy authority.
3. Code, configuration, tests, and mutable documentation reference the governing decision version; they do not copy values into an untraceable second source.
4. A validator proves repository consistency only. It never constitutes product, operations, security, privacy, legal, procurement, accessibility, recovery, or finance approval.
5. New or reopened PRD/DESIGN questions are added here before dependent implementation proceeds.
6. If an ADR/policy conflicts with `PRD.md` or `AGENTS.md`, the implementation remains blocked until the authoritative source or decision is explicitly reconciled.
