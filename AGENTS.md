# AGENTS.md

Guidance for AI coding agents working on **Antrein**, the web-based online queue management application. This file applies to the entire repository.

## 1. Project Overview

Antrein lets customers join a service queue online before arriving at the service location. Its purpose is to reduce physical waiting and crowding without making daily queue operations harder for staff.

Primary workflows:

- **Customer:** choose a location, service, and visit date; review availability and estimated wait; submit minimal identity and service data; receive a unique digital ticket; track progress; check in on-site; receive service; or cancel while eligible. Account creation is not required for the MVP.
- **Staff:** authenticate, open a non-overlapping counter session, register walk-ins in the shared sequence, call or recall tickets, skip unanswered tickets with a reason, start service, and complete service.
- **Supervisor:** monitor queues and counters at an assigned location, resolve exceptions, perform permitted interventions with reasons, and review operational performance.
- **Administrator:** configure locations, services, counters, schedules, exceptions, capacity, users, roles, reports, and other authorized settings.
- **Public viewer:** see called queue numbers and destination counters without customer personal data.

Online and walk-in tickets use one sequence. An estimated call time is informational, not a guaranteed appointment.

## 2. Source of Truth

Read `PRD.md` completely before making product, domain, workflow, data-model, or architecture decisions. Do not rely on this summary instead of the PRD.

Use this priority order when sources conflict:

1. `PRD.md`, including its MVP acceptance criteria and explicit business rules.
2. Explicitly approved product decisions, architecture decision records, and API contracts that clarify the PRD without silently changing it.
3. Approved database migrations and repository documentation.
4. Existing tests and implementation conventions.
5. This `AGENTS.md` and `README.md` for working guidance.

`PRD.md` wins over existing behavior unless an explicitly approved change supersedes it. Never invent product requirements, policies, roles, status transitions, or operational defaults unsupported by the PRD. Treat the PRD's open questions as unresolved. If a decision is required, state the assumption and obtain approval rather than presenting it as settled behavior.

## 3. Product Scope

### MVP

The MVP includes:

- Guest ticket creation on responsive web pages.
- Location, service, and visit-date selection.
- Minimal identity, consent, and configurable service fields.
- Atomic issuance of a unique queue number and unguessable ticket code.
- A digital ticket with estimated wait and live queue status.
- On-site check-in; remote check-in is not part of MVP.
- Customer cancellation while eligible.
- Staff authentication, counter sessions, walk-in registration, ticket search, and queue processing.
- Public queue displays without personal data.
- Core location, service, schedule, capacity, counter, user, and role administration.
- Live operations monitoring, basic reports and CSV export where prioritized, audit, security, health checks, monitoring, and backup support.
- In-page real-time updates; browser notifications are a Should-have when permission and browser support exist.

Core queue operations are **booking, check-in, calling, recalling, serving, skipping, no-show, cancellation, and completion**. Implement these as domain operations, not arbitrary status assignments.

### Post-MVP

Do not include the following without explicit scope approval:

- Native mobile applications.
- Online payments.
- Paid WhatsApp or SMS delivery, email delivery, kiosks, or thermal printers.
- Precise time-slot appointments.
- AI-based prioritization or wait prediction.
- CRM, ERP, medical-record, or other enterprise integrations.
- Full offline mode, SSO, SaaS multi-tenancy, loyalty programs, or permanent customer profiles.
- UI languages other than Indonesian.
- Advanced priority rules, surveys, branding, and optimization beyond approved MVP priorities.

The digital ticket remains authoritative to customers even when optional notification channels are introduced.

## 4. User Roles and Permissions

Use role-based access control for every protected backend operation. Apply location restrictions as well as role restrictions. The UI may hide disallowed actions, but backend authorization is mandatory.

- **Customer:** create a guest ticket, view it through its unguessable token, perform an allowed on-site check-in, and cancel it while eligible. A customer has no internal queue-management access.
- **Staff:** corresponds to the PRD's Counter Officer. Operates assigned counters and locations; creates walk-in tickets; searches within granted scope; calls, recalls, skips, starts, and completes tickets. Override powers and broad personal-data access remain limited.
- **Supervisor:** monitors all counters and queues at assigned locations; reviews reports; resolves exceptions; and may cancel, restore eligible skipped tickets, reassign supported tickets, or mark no-show where policy permits. Every intervention requires a reason and audit record.
- **Location Admin:** administers locations within an assigned scope, including services, counters, schedules, exceptions, capacity, and permitted internal accounts. This is a scoped form of the PRD Administrator role; do not grant global access by implication.
- **Super Admin:** administers organization-wide locations, global configuration, internal users, and roles. Use least privilege even for this role. The PRD calls this role `ADMIN`; if code uses another role name, document the mapping.
- **Viewer:** read-only public-display or authorized monitoring access, depending on the explicitly assigned permission set. Public displays show queue numbers and counters only, never customer personal data. Do not infer internal report or audit access from the name `Viewer`.

Do not create a new privilege boundary merely from a UI role label. Model capabilities explicitly and preserve the PRD's `OFFICER`, `SUPERVISOR`, and `ADMIN` semantics.

## 5. Queue State Machine

Statuses defined by the PRD:

- `BOOKED`: issued but not checked in.
- `CHECKED_IN`: arrived and eligible to be called.
- `CALLED`: assigned and called to a counter.
- `SERVING`: service is in progress.
- `COMPLETED`: service finished; terminal.
- `SKIPPED`: temporarily skipped after no response.
- `CANCELLED`: cancelled; terminal.
- `NO_SHOW`: customer failed to arrive or respond within policy; terminal.
- `EXPIRED`: no longer valid; terminal.

Implement at least these PRD-supported transitions:

- Booking creates `BOOKED`.
- `BOOKED -> CHECKED_IN` after a valid on-site check-in.
- `BOOKED -> CANCELLED` or `CHECKED_IN -> CANCELLED` after an eligible confirmed cancellation.
- `CHECKED_IN -> CALLED` through an atomic call-next operation.
- Recall of a `CALLED` ticket remains `CALLED` and records another call event/time.
- `CALLED -> SERVING` when service starts.
- `CALLED -> SKIPPED` after the configured unanswered-call policy and with a reason.
- `SKIPPED -> CALLED` when an eligible skipped ticket is restored/recalled under policy.
- `SERVING -> COMPLETED` when service completes.
- An unarrived `BOOKED` ticket may become `NO_SHOW` or `EXPIRED` at the configured end-of-hours/deadline policy.
- An unanswered `CALLED` or `SKIPPED` ticket may become `NO_SHOW` under the configured policy.

The PRD leaves exact lateness, recall, no-show-versus-expired, and some intervention policies open. Do not add transitions to resolve those questions silently. Administrative cancellation or restoration outside the normal flow requires an approved policy, authorization, a mandatory reason, and an audit event.

Reject every transition not allowed by the domain policy, including transitions out of terminal states. Keep transition validation centralized in the domain/service layer. Every critical status change must record previous status, new status, actor or system identity, reason where relevant, and occurrence time.

## 6. Critical Business Rules

- **Queue numbers:** unique within `(location, service, visit_date)`. Default display format is `{PREFIX}-{NUMBER}`, such as `CS-023`. Online and walk-in registrations share the same generator.
- **Daily reset:** reset each sequence by visit date in the location's timezone, not by the server's local date or a raw UTC date boundary.
- **Capacity:** validate service schedule, operating status, registration window, date-specific capacity, and remaining capacity in the same protected operation that creates a ticket. Reject the final over-capacity request under concurrency. Cancellation may restore capacity only when configured policy and operating time allow.
- **Duplicates:** the same phone number cannot hold multiple active tickets for the same service and visit date. Different-service tickets require an explicit administrative policy.
- **Check-in:** permit only mechanisms configured by the location, such as on-site QR, location code, or staff assistance. Remote check-in is excluded from MVP. A ticket that has not checked in is not eligible for call-next.
- **Late arrival:** check-in windows and tolerance are configurable per service. Do not hard-code illustrative PRD values such as 60 minutes, three calls, or five minutes as universal rules.
- **Priority:** default call order is FIFO by registration time among `CHECKED_IN` tickets. Priority handling requires an explicit organizational policy and verifiable eligibility. Audit manual reordering or overrides.
- **Counters:** a counter supports only associated services and cannot have overlapping active sessions. Call-next requires an active, authorized session and an available eligible ticket. Counter availability affects wait estimates.
- **Cancellation:** customer cancellation is confirmed and allowed before `CALLED`/`SERVING`, which normally means `BOOKED` or `CHECKED_IN`. Authorized staff interventions must follow policy and include a reason.
- **No-show:** apply configured deadlines, recall counts, and tolerances. Tickets not checked in by the relevant end-of-hours policy become `NO_SHOW` or `EXPIRED`; unanswered called tickets may be skipped and then marked `NO_SHOW` according to policy.
- **Wait estimate:** use effective tickets ahead, recent average or median duration, and active counters. Recalculate after completion, counter availability changes, cancellation, or supervisor intervention. Label all values as estimates.

## 7. Concurrency and Data Integrity

PostgreSQL is the authoritative store for queue tickets, counters, sessions, transitions, capacity consumption, and ordering.

- Wrap ticket creation in a database transaction covering capacity, duplicate detection, sequence allocation, ticket insertion, and required events.
- Wrap call-next in a database transaction covering eligibility selection, ticket locking/claiming, counter assignment, status change, and event creation.
- Prevent duplicate numbers with atomic sequence allocation plus a database unique constraint on the effective location/service/visit-date/number key.
- Prevent duplicate active bookings with transactional checks and an enforceable database strategy where possible, such as a partial unique index over normalized identity and active states.
- Prevent two staff members from calling the same ticket through row-level locking, `FOR UPDATE SKIP LOCKED` or an equivalent safe claim pattern, and a guarded atomic update.
- Enforce non-overlapping active counter sessions with database constraints or transactional locking, not a read-only precheck.
- Use idempotency keys or equivalent deduplication for retryable ticket creation, check-in, call-next, and other mutation requests where duplicate submission is possible.
- Use atomic updates with expected current-status predicates for transitions.
- Define unique constraints, foreign keys, check constraints, and indexes in migrations.

Redis may support caching, rate limiting, locks with non-critical semantics, or fan-out, but it must not be the authoritative queue state. Rebuild derived cache and real-time state from PostgreSQL.

## 8. Architecture Guidelines

Prefer a modular monolith for the MVP. Do not introduce microservices without a demonstrated scaling, isolation, ownership, or operational requirement.

The approved application stack is:

- **Backend:** Go.
- **Frontend:** Next.js with Tailwind CSS.
- **Database:** PostgreSQL.

Keep backend and frontend boundaries explicit while deploying them as part of the MVP's modular-monolith architecture. Do not replace this stack without explicit approval.

Suggested bounded modules:

- `auth`
- `users`
- `roles`
- `locations`
- `services`
- `counters`
- `schedules`
- `queues`
- `notifications`
- `reports`
- `audit-logs`

Keep business rules out of controllers, route handlers, serializers, and UI components. Separate:

- **Transport:** HTTP, authentication context, serialization, status codes, and real-time connection handling.
- **Application/service:** use-case orchestration and transaction boundaries.
- **Domain:** state transitions, eligibility, capacity, ordering, and policy rules.
- **Repository/infrastructure:** PostgreSQL persistence, external delivery, cache, and event publication.

Dependencies should point toward domain rules. Do not let real-time or notification delivery determine whether an already committed queue state exists.

## 9. Backend Guidelines

- Use Go for the backend. Follow established Go project conventions, keep packages aligned with domain modules, pass `context.Context` through request-scoped operations, and return errors explicitly.
- Follow technology recommendations in `PRD.md` unless the repository establishes another approved detail. The current PRD requires a relational database and SSE or WebSocket capability but does not mandate a Go HTTP framework. Prefer the Go standard library and existing dependencies; add a framework only when it provides a clear project benefit. PostgreSQL is the primary database.
- Use explicit request and response DTOs. Do not expose persistence models directly.
- Validate syntax, types, ranges, consent, authorization, current state, schedule, capacity, duplicates, and policy on the backend.
- Use one documented, consistent error envelope with stable machine-readable codes; do not expose stack traces.
- Create a migration for every schema or constraint change. Include safe upgrade and rollback/mitigation notes where rollback is not straightforward.
- Never embed ad hoc production-data edits in application code. Use reviewed migrations or controlled administrative procedures.
- Store timestamps in UTC. Interpret dates, operating hours, sequence resets, and deadlines using the configured IANA location timezone.
- Add bounded pagination, deterministic ordering, and authorized filtering to list endpoints.
- Rate-limit registration, login, ticket recovery, check-in where abuse is plausible, and sensitive public endpoints.
- Make internal sessions/tokens expiring and revocable.
- Persist notification attempts and failures; retry according to policy without rolling back authoritative ticket state.

## 10. Frontend Guidelines

- Use Next.js with Tailwind CSS. Follow the repository's selected Next.js routing convention consistently; do not mix App Router and Pages Router patterns without an approved migration plan.
- Keep domain and API state separate from presentational components. Use Tailwind utilities consistently and extract reusable components or styles when repetition harms clarity.
- Build mobile-first customer pages supporting screens from 320 px wide; also support major desktop browsers.
- Keep ticket acquisition to no more than five primary steps. Use Indonesian for MVP UI unless scope changes.
- Display queue number, current number, tickets ahead, estimated wait, check-in deadline, and arrival instructions prominently.
- Clearly mark estimated times as estimates, not appointments.
- Do not use color as the only status indicator. Maintain labels, keyboard access, form labels, useful validation messages, contrast, and a WCAG 2.1 AA target for primary journeys.
- Implement loading, empty, offline/disconnected, stale-data, success, and error states. Explain what happened and what the user should do next.
- Disable or protect status-changing controls against double submission.
- Reconnect SSE/WebSocket automatically with backoff. Use polling fallback when real-time transport is unavailable.
- Refetch authoritative state after reconnect and on suspected message gaps.
- Enforce permissions in the UI for usability, but never treat frontend checks as authorization.
- Never show names, phone numbers, or other personal data on public displays.

## 11. API Guidelines

- Follow REST conventions and use `/api/v1` unless the repository adopts another explicitly approved standard.
- Keep resource names, verbs, status codes, pagination, filtering, and errors consistent.
- Preserve the PRD's public-token distinction: public ticket routes use unguessable tokens; internal routes may use protected identifiers.
- Make retryable mutations idempotent where appropriate and define replay behavior.
- Publish and update OpenAPI documentation with API changes.
- Avoid breaking existing contracts. If a breaking change is approved, version or migrate it and update clients, documentation, and tests together.
- Never create a generic endpoint that allows clients to assign arbitrary ticket statuses. Expose intent-specific operations such as `check-in`, `next`, `recall`, `skip`, `start`, `complete`, and `cancel`.

## 12. Real-Time Behavior

SSE and WebSocket are both acceptable. Choose based on current repository conventions and operational simplicity.

Publish timely updates for:

- Ticket status and estimate.
- Currently called and recently called numbers.
- Counter assignment and availability/state.
- Service availability, capacity, and active/closed state where relevant.

Real-time messages notify clients that state changed; they are not authoritative records. Messages should contain stable event identifiers or versions where practical. Clients must refetch PostgreSQL-backed state after reconnecting, after a gap, and before relying on a mutation-sensitive view. Provide polling fallback and target delivery within five seconds under normal conditions.

## 13. Security and Privacy

- Use HTTPS in every deployed environment; secure cookies and transport-dependent controls accordingly.
- Hash passwords with a current adaptive password-hashing algorithm. Never store reversible passwords.
- Do not log passwords, session tokens, access tokens, OTPs, ticket access tokens, or unnecessary customer data.
- Normalize and protect phone numbers. Mask them unless full access is needed for an authorized task.
- Use cryptographically random, unguessable public ticket identifiers. Do not expose internal database IDs in public ticket URLs unless explicitly approved.
- Apply least privilege by role, location, operation, and data field.
- Minimize collected data and apply approved consent, retention, deletion, and encryption policies.
- Protect registration and recovery from abuse with validation, rate limiting, and adaptive CAPTCHA only if justified.
- Record authentication, configuration changes, queue interventions, and sensitive administration actions.

## 14. Audit Logging

For relevant sensitive actions, record:

- Actor identity, including system actor where applicable.
- Action.
- Entity type and identifier.
- Previous and new values, with secrets and unnecessary personal data redacted.
- Reason when policy requires one.
- Timestamp.
- IP address and user agent where relevant and lawful.

Audit queue priority changes/manual reordering, cancellations, skipped-ticket restorations, reassignment, no-show actions, status overrides, service/capacity/schedule/counter configuration, authentication events, and user or role changes.

Audit records must be append-only to ordinary application users and not editable by ordinary staff. Restrict audit viewing to authorized Supervisor/Admin scopes. Creating an audit record should participate in the same transaction as a critical database state change where practical.

## 15. Observability

- Emit structured logs with request IDs/correlation IDs and useful operation context, while excluding secrets and personal data.
- Provide separate liveness/health and readiness endpoints. Readiness must reflect critical dependencies.
- Track booking failures by reason, ticket-creation errors, queue wait time, service duration, no-show rate, cancellation rate, estimate accuracy, API request rate/latency/error rate, active queues/counters, real-time connections/update failures, and notification failures.
- Define alerts for critical failures and operationally useful thresholds.
- Do not log the same error as an error at multiple layers. Add context once and preserve the cause for centralized handling.
- Support automatic database backups and periodically test restoration; verify minimum recovery, monitoring, and health checks in staging before pilot.

## 16. Testing Requirements

Add tests at the lowest useful level and cover behavior across boundaries:

- **Unit:** queue transition rules, eligibility, duplicate rules, capacity, check-in windows, cancellation, no-show/expiry policy, priority/FIFO ordering, wait estimates, timezone boundaries, and RBAC decisions.
- **Integration:** migrations, constraints, transaction rollback, idempotency, row locks, concurrent ticket creation, counter sessions, call-next, event/audit persistence, and PostgreSQL behavior.
- **API:** authentication, location-scoped authorization, validation, idempotent retries, rate limits where practical, consistent errors, pagination/filtering, and public-data privacy.
- **End-to-end:** guest booking through completion; customer tracking/check-in/cancellation; staff login, counter session, call/recall/skip/start/complete; walk-in shared numbering; supervisor intervention; and public display privacy/live updates.

Required concurrency tests:

1. Multiple requests compete for the final available capacity slot; exactly one succeeds.
2. Concurrent online and walk-in creation never produces duplicate queue numbers.
3. Multiple staff call next simultaneously; one eligible ticket is claimed at most once.

Use a real PostgreSQL instance for tests whose correctness depends on PostgreSQL locking or constraints. Do not replace those tests solely with mocks or an in-memory database. Do not mark work complete while critical tests fail.

## 17. Definition of Done

Work is done only when all applicable items are true:

- The implementation and acceptance criteria match `PRD.md`.
- Code is formatted and linted using repository commands.
- Relevant unit, integration, API, and end-to-end tests pass.
- Required concurrency tests pass against PostgreSQL.
- Database changes include reviewed migrations and constraints.
- Authentication, RBAC, location scope, and field-level privacy are enforced.
- Sensitive actions have audit coverage.
- Error, loading, empty, offline/disconnected, and retry states are handled where relevant.
- Accessibility and responsive behavior are checked for affected primary journeys.
- API, product, architecture, and operating documentation is updated.
- Relevant validation commands and results are reported.
- No known critical or high-severity issue remains in the delivered scope.
- Notification failures are observable and do not corrupt queue state.

## 18. Change Management

- Before implementation, cite the related PRD section, functional requirement, business rule, acceptance criterion, or MVP priority.
- Update documentation, OpenAPI, migrations, and tests when behavior changes.
- State assumptions clearly when the PRD is ambiguous. Record an approved decision before making an open question into permanent behavior.
- Prefer backward-compatible schema, API, and event changes.
- Do not expand scope, add a post-MVP capability, or alter queue fairness rules without explicit approval.
- Preserve online/walk-in sequence compatibility and existing public ticket access during migrations.

## 19. Agent Working Procedure

1. Read `AGENTS.md`.
2. Read all of `PRD.md`.
3. Inspect the current repository structure.
4. Review existing conventions, migrations, contracts, and tests.
5. Identify affected modules, roles, transitions, concurrency boundaries, and business rules.
6. Write a short implementation plan tied to specific PRD requirements.
7. Make the smallest coherent change; avoid unrelated refactors.
8. Add or update tests, including integration/concurrency coverage when data integrity is involved.
9. Run the repository's formatter, linter, type checker, tests, migration checks, and build as applicable.
10. Update documentation and report commands run, results, assumptions, and remaining risks.

If repository code conflicts with the PRD, do not silently preserve or rewrite it. Identify the conflict and seek an approved resolution.

## 20. Prohibited Practices

- Do not bypass authentication, RBAC, location scope, or ownership checks.
- Do not implement queue state changes directly in controllers or HTTP handlers.
- Do not use in-memory state, a process-local lock, Redis, or real-time messages as the only queue storage.
- Do not generate queue numbers using `COUNT(*)`, `MAX(number) + 1`, or another unprotected read-then-write pattern.
- Do not call the next ticket with an unlocked select followed by an unconditional update.
- Do not silently ignore notification failures; persist and monitor them, while keeping the digital ticket authoritative.
- Do not expose stack traces, internal errors, internal IDs, or customer personal data to public clients/displays.
- Do not add microservices without a clear operational requirement and approval.
- Do not add dependencies when the standard library or existing dependencies are sufficient.
- Do not hard-code unresolved lateness, check-in, priority, capacity-sharing, recall, retention, or notification policies.
- Do not mutate terminal tickets or allow arbitrary client-supplied status changes.
- Do not claim a feature is complete without running and reporting the relevant tests.
- Do not modify `PRD.md` as a side effect of implementation work.
