# Queue Operating Policy Matrix

- **Status:** Approved
- **Date proposed:** 2026-08-02
- **Date approved:** 2026-08-02
- **Approved by:** Authorized Antrein product/operations decision-maker
- **Policy version:** `QUEUE_POLICY_V1`
- **Related backlog task:** DOC-001
- **Source constraints:** PRD §7–§10, AGENTS §5–§7, DESIGN §9, §12, §14, §42

> This document records the approved general-service MVP operating policy. Its values were explicitly approved rather than inferred from illustrative PRD examples.

## Decision authority

Approval must come from a person authorized to decide both product behavior and day-to-day queue operations for the MVP. Engineering may recommend values and enforce safe bounds but may not self-approve fairness, lateness, priority, no-show, or capacity-sharing rules.

After approval:

- Admin configures organization/service defaults within the approved bounds.
- Supervisor applies date-specific operational overrides only for assigned locations and within the approved bounds.
- Officer executes queue operations but cannot alter policy configuration.
- The backend, not the browser, evaluates all times using the location IANA timezone.

## Policy summary

| Policy | Proposed `QUEUE_POLICY_V1` decision |
|---|---|
| Booking horizon | Seven dates total: local today plus the next six dates, described as a 7 calendar days window. |
| Registration cutoff | 30 minutes before the applicable service schedule ends. |
| On-site proof | Rotating signed on-site QR plus staff-assisted check-in fallback. Static location codes are disabled. |
| Check-in window | Opens 60 minutes before estimated call; closes 15 minutes after it, bounded by service hours and never shortened after issuance. |
| Missed arrival | `BOOKED` becomes `NO_SHOW` when a valid check-in opportunity is missed; `EXPIRED` is reserved for no-opportunity/system validity expiry. |
| Calls before skip | Three total calls, at least 60 seconds apart, all within five minutes from the first call. |
| Skipped restoration | One restore cycle within 15 minutes; two calls in that cycle; repeated skip is not allowed. |
| Priority | Disabled for MVP; call order is FIFO by registration time. |
| Capacity pool | `SHARED` between online and walk-in tickets; number sequence is also shared. |
| Cancellation release | Release capacity only when registration is still open for the same service/date at transaction commit. |
| Overrides | Admin owns defaults; scoped Supervisor owns bounded date exceptions; Officer has no configuration authority. Reasons and audit are mandatory. |

## Booking horizon and cutoff

All calculations use the location IANA timezone.

1. Public online booking offers local today plus the next six local dates: **7 calendar days total**.
2. Walk-in registration is limited to local today. It uses the same service/date schedule, capacity pool, cutoff, and number sequence.
3. Booking for a date is possible only when the location/service is active, the recurring schedule and date exception permit it, and registration has not reached its cutoff.
4. Registration closes **30 minutes before** the effective service schedule ends. A date-specific earlier closure takes precedence.
5. At exactly the cutoff instant, new online and walk-in registrations are rejected with `REGISTRATION_CLOSED`.
6. Admin may set a service horizon from **0 through 30 days** total and a cutoff from **0 through 240 minutes** before service end. The launch defaults are seven dates and 30 minutes.
7. Supervisor may tighten or close a specific assigned-location service/date with a mandatory reason, but cannot extend registration beyond service end or beyond Admin bounds.
8. Schedule/horizon changes affect new availability calculations. Existing tickets retain their policy version snapshot and are not silently invalidated.

## Check-in mechanism and window

The approved on-site mechanisms are:

- a **rotating signed on-site QR** physically displayed at the location; and
- **staff-assisted check-in** as the accessibility/device/failure fallback.

Static location codes are disabled because they are easily shared and cannot provide useful on-site freshness. Remote check-in remains outside MVP.

The QR payload is a short-lived signed location/check-in challenge with a **five minutes** maximum validity. It contains no ticket ID or personal data. Scanning proves only possession of a current on-site challenge; the backend still validates the ticket, location, date, status, window, rate limit, and idempotency key.

For every `BOOKED` ticket:

```text
opensAt   = max(serviceStart, estimatedCallAt - 60 minutes)
deadlineAt = min(serviceEnd, estimatedCallAt + 15 minutes)
```

- The check-in window opens **60 minutes before** the current estimated call and includes a **15 minutes after** estimate arrival tolerance.
- If no usable estimate exists because there is no active compatible counter, use service start through service end and display that the estimate is unavailable.
- Once shown on an issued ticket, `opensAt` or `deadlineAt` may move later when the estimate moves later but **never moves earlier**. Neither may move beyond service end.
- The server persists the currently promised deadline/version so a recalculation cannot silently make the customer late.
- Check-in is accepted in the half-open interval `[opensAt, deadlineAt)`. The server clock and location timezone are authoritative.
- A successful valid attempt performs `BOOKED -> CHECKED_IN`; repeat with the same idempotency key returns the existing result without another event.

## Lateness and arrival outcome

1. Public or ordinary Officer-assisted check-in at or after `deadlineAt` is rejected with `CHECK_IN_WINDOW_EXPIRED` and does not change state.
2. Before the current deadline expires, a scoped Supervisor may extend it once by at most 30 minutes, never beyond service end, with a mandatory reason and audit record. This changes the promised deadline explicitly; there is no hidden grace.
3. At `deadlineAt`, a still-`BOOKED` ticket that had a valid check-in opportunity becomes `NO_SHOW` in an idempotent scheduled transition.
4. `NO_SHOW` is terminal. Late arrival cannot restore it to `CHECKED_IN`; staff must create a new walk-in ticket if registration is still open and capacity permits.
5. `EXPIRED` is used only when ticket validity ends without a meaningful customer attendance opportunity, for example when a ticket remained `BOOKED` but the service never opened or the configured date validity ended before any check-in window was available. The automated event stores the explicit system reason.
6. Planned service closure should use controlled cancellation/notification before the date where possible; `EXPIRED` is not a substitute for silently cancelling service.

## Call, recall, skip, restore, and no-show

### Initial call cycle

- `CHECKED_IN -> CALLED` creates call number 1.
- The customer receives **three total calls** in the initial cycle: the first call plus up to two recalls.
- Calls are at least **60 seconds apart** and all occur **within five minutes** measured from call number 1.
- Recall is a `CALLED -> CALLED` event and never changes queue ownership.
- After call 3 remains unanswered, an authorized Officer may perform `CALLED -> SKIPPED` with reason code `UNANSWERED_AFTER_THREE_CALLS` plus optional note.
- Skip before three calls is rejected unless a scoped Supervisor records an explicit exceptional intervention reason.

### Restore cycle

- A skipped ticket is excluded from normal FIFO and is never automatically mixed back into call-next.
- There is **one restore cycle**. An authorized Officer or Supervisor with a compatible available counter may perform `SKIPPED -> CALLED` within **15 minutes** after `skippedAt`, with a mandatory reason and audit record.
- Restoration immediately creates the first call in that cycle. The cycle permits **two calls** total, at least 60 seconds apart and within five minutes from restoration.
- If both restore-cycle calls are unanswered, authorized staff performs `CALLED -> NO_SHOW` with reason `UNANSWERED_AFTER_RESTORE`.
- If no restore occurs within 15 minutes, the scheduler performs `SKIPPED -> NO_SHOW` with reason `RESTORE_WINDOW_EXPIRED`.
- **Repeated skip is not allowed**. A restored ticket cannot return to `SKIPPED`; it either starts service or becomes `NO_SHOW` after the final approved call behavior.
- Starting service remains `CALLED -> SERVING`; completion remains `SERVING -> COMPLETED`.

## Priority eligibility and call order

**Priority is disabled** for `QUEUE_POLICY_V1` because no organization-specific eligibility criteria, evidence, verifier, or appeal process has been approved.

- All eligible tickets have the same effective priority.
- Call-next uses FIFO by `booked_at` among `CHECKED_IN` tickets, then `queue_sequence`, then immutable internal ID as deterministic tie-breakers.
- Check-in time does not replace registration time for ordering.
- **Manual reordering is prohibited** for MVP.
- Supervisor skip/restore actions do not alter the original booking order and are independently audited.
- Adding priority categories later requires a new approved policy version defining categories, evidence, verifier roles, ordering, expiry, audit, and customer-facing explanation before any non-default priority value can be written.

## Cancellation and capacity restoration

A customer may cancel their own `BOOKED` or `CHECKED_IN` ticket after confirmation. Authorized staff may do the same with a mandatory reason. A concurrently claimed `CALLED` or `SERVING` ticket cannot be cancelled through the ordinary operation.

Each issued ticket consumes capacity once. Cancellation releases it exactly once only when all of the following are true at the cancellation transaction's commit-time policy check:

1. the ticket is still `BOOKED` or `CHECKED_IN`;
2. the service/date is active and **registration is still open**;
3. the effective registration cutoff has not been reached;
4. the applicable shared pool has not otherwise been closed by a date exception; and
5. `capacity_released_at` is null.

If registration is closed, cancellation still succeeds but does not reopen quota. Customer cancellation uses a stable customer reason code; staff cancellation requires a reason and actor audit.

**No-show, expiry, completion, skip, and service start never restore capacity.** A later policy may change no-show/expiry behavior only through a new version with fairness and operational review.

Availability and cancellation acquire the same service/date lock used for capacity decisions. The system must not expose restored capacity before the cancellation transaction commits.

## Online and walk-in capacity

`QUEUE_POLICY_V1` selects **`SHARED`** capacity for **online and walk-in** sources.

- Both sources use one configured service/date capacity and one daily number sequence.
- Neither source receives a hidden reserve, quota, or ordering advantage.
- Registration-time FIFO applies after check-in regardless of source.
- Capacity consumption and restoration rules are identical for both sources.
- Reports retain the source for adoption/operations metrics but source cannot alter call priority.
- A future `BY_SOURCE` policy requires explicit quotas, exhaustion/borrowing behavior, customer messaging, and fairness approval in a new policy version.

## Configuration ownership and overrides

| Actor | Approved authority | Prohibited authority |
|---|---|---|
| Admin | Configure service horizon/cutoff within global bounds, allowed check-in mechanism, QR key lifecycle, service/date capacity, schedule, and organization policy version. | Cannot edit ticket snapshots or unaudited historical policy. |
| Supervisor | For assigned locations, close/tighten a service/date, extend an unexpired customer deadline once within the approved bound, perform exceptional skip/restore/no-show actions, and record reasons. | Cannot enable priority, static codes, remote check-in, source quotas, unsupported transitions, or retroactively rewrite issued-ticket policy. |
| Officer | Staff-assisted check-in, call/recall, ordinary skip after threshold, permitted restore, serve/complete, and staff cancellation according to policy. | No policy/configuration changes, priority assignment, deadline extension, manual reorder, or arbitrary status override. |
| System worker | Idempotent deadline/no-show/expiry transitions using the ticket snapshot and server time. | No invented defaults, unversioned transition, or Redis/in-memory authority. |

Every privileged override requires a **mandatory reason**, actor, request ID, before/after values, policy version, location scope, and timestamp in audit history. UI role checks are usability only; the backend enforces authority and bounds.

## Policy snapshot and audit contract

Every ticket stores a **policy version snapshot** containing at minimum:

- `QUEUE_POLICY_V1` identifier;
- booking horizon/cutoff source and effective schedule version;
- capacity mode and pool;
- check-in mechanisms, `opensAt`, promised `deadlineAt`, and deadline revision;
- call/recall/restore limits and current counters;
- priority mode;
- capacity-consumed/released markers; and
- approved override IDs affecting that ticket.

Configuration changes apply prospectively. There is **no retroactive change** to issued tickets unless a separately authorized bulk intervention names the affected tickets, customer communication, reason, and rollback/mitigation. Ordinary config edits never rewrite queue history.

Every state transition writes queue event, safe outbox event, and required audit data in the same PostgreSQL transaction. Scheduled transitions record the system actor, policy version, evaluated deadline, and deterministic reason code. Redis and browser state never evaluate policy truth.

## Decision table by transition

| Transition/action | Condition under `QUEUE_POLICY_V1` | Actor | Required reason/audit |
|---|---|---|---|
| none -> `BOOKED` | Within 7-date horizon, before 30-minute cutoff, schedule/capacity/duplicate checks pass | Customer/Officer | Consent; staff actor for walk-in |
| `BOOKED -> CHECKED_IN` | Valid five-minute rotating QR or staff assistance, inside persisted window | Customer/Officer | Staff assistance audited |
| `BOOKED -> NO_SHOW` | Valid check-in opportunity existed and promised deadline reached | System | Policy/deadline reason |
| `BOOKED -> EXPIRED` | Validity ended without meaningful check-in opportunity | System | Explicit no-opportunity reason |
| `BOOKED/CHECKED_IN -> CANCELLED` | Not claimed; confirmation; guarded current state | Customer/authorized staff | Staff reason mandatory; release only if registration open |
| `CHECKED_IN -> CALLED` | FIFO winner at compatible active counter | Officer | Queue/counter event |
| `CALLED -> CALLED` | Recall interval/cycle count allows | Officer | Immutable call record |
| `CALLED -> SKIPPED` | Initial three-call threshold met, or exceptional Supervisor action | Officer/Supervisor | Mandatory reason |
| `SKIPPED -> CALLED` | First/only restore within 15 minutes at compatible available counter | Officer/Supervisor | Mandatory reason |
| `SKIPPED -> NO_SHOW` | Restore window reaches 15 minutes | System | `RESTORE_WINDOW_EXPIRED` |
| restored `CALLED -> NO_SHOW` | Two-call restore cycle unanswered | Officer/Supervisor | `UNANSWERED_AFTER_RESTORE` |
| `CALLED -> SERVING` | Ticket belongs to actor's active counter | Officer | Actor/counter event |
| `SERVING -> COMPLETED` | Actor owns/controls active session | Officer | Actor/counter event |

No `SKIPPED -> CHECKED_IN`, terminal-state restoration, repeated skip, arbitrary override endpoint, or client-supplied priority is approved.

## Acceptance examples

1. **Future booking:** At local Monday 09:00, dates Monday through Sunday may be offered if schedules exist. The following Monday is outside the seven-date window.
2. **Cutoff boundary:** For a service ending at 17:00, registration is accepted before 16:30 and rejected at 16:30.
3. **Protected promise:** A ticket initially promised a 10:15 deadline keeps at least 10:15 even if a recalculation predicts an earlier call.
4. **No-show:** A `BOOKED` ticket with a valid 10:15 deadline is atomically marked `NO_SHOW` at 10:15 if it did not check in.
5. **Initial unanswered calls:** Calls at 10:00, 10:01, and 10:02 permit skip after the third unanswered call; calls closer than 60 seconds do not.
6. **Restore:** A ticket skipped at 10:03 may be restored once before 10:18. If not restored, it becomes `NO_SHOW` at 10:18.
7. **No repeated skip:** A restored ticket gets two final calls and then `NO_SHOW`; it cannot return to `SKIPPED`.
8. **Shared capacity:** With shared capacity 100, 70 online plus 30 walk-in issued tickets close both registration sources.
9. **Capacity release:** Cancellation at 16:20 for a 16:30 cutoff releases one slot; cancellation at 16:30 does not reopen quota.
10. **No priority:** A later booking cannot jump an earlier eligible ticket because of a UI or staff-supplied priority value.
11. **Supervisor override:** A deadline extension before expiry requires assigned-location scope, stays within 30 minutes/service end, and produces an audit record.
12. **Configuration change:** Changing tomorrow's cutoff does not rewrite today's issued-ticket snapshots.

## Approval

On 2026-08-02, the authorized Antrein product/operations decision-maker approved `QUEUE_POLICY_V1` exactly as proposed. This approval covers the policy values, ownership, bounds, transition behavior, audit requirements, acceptance examples, and prospective policy-versioning rule in this document.

Any later change requires a new reviewed policy version. Historical tickets and events continue to reference their original snapshot.