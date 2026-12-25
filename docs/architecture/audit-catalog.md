# Canonical Audit Catalog and Redaction Policy

- **Status:** Implemented
- **Related tasks:** `AUDIT-001` to `AUDIT-005`
- **Sources:** PRD §13.2 and acceptance criterion 14; AGENTS §14; DESIGN §30
- **Implementation:** `backend/internal/audit/domain`

This document defines audit vocabulary and safe before/after payload fields. It does not authorize an operation or replace the queue event history. `backend/internal/audit` stores the records in the transaction of the change they describe, and `GET /api/v1/audit-logs` serves scoped reads (see `api/openapi.yaml`).

## Invariants

1. Every audit action uses exactly one stable code from the catalog below.
2. Every action requires a bare internal UUIDv7 entity identifier and UUIDv7 request or job-run ID. Failed login uses a login-attempt/security-event UUIDv7 rather than username or email. Location-scoped actions also require a UUIDv7 location ID. Public capabilities, booking codes, display numbers, and presentation prefixes are never identifiers here.
3. Authenticated staff/customer actors require an opaque actor ID and must not carry a system actor or policy version. Anonymous actors are accepted only where the catalog permits them and must not carry an actor ID, system actor, or policy version.
4. System jobs use an action-approved stable actor name and policy version. The current queue deadline worker is `queue-deadline-worker` under `QUEUE_POLICY_V1`; system jobs must not carry a user/customer actor ID.
5. Actions marked **reason required** cannot be recorded without an exact action-and-actor-specific code from the canonical allowlist. Syntactically plausible but unregistered values are rejected. Customer cancellation does not require a reason; staff cancellation does. Ordinary counter-session closure does not require a reason.
6. An action code records what happened; it does not authorize that action. In particular, `queue.status_overridden` does not authorize arbitrary status assignment, and `QUEUE_POLICY_V1` still prohibits priority changes, manual reordering, and every unsupported transition.
7. Before/after JSON is reduced using a deny-by-default entity-and-field validator policy. Unknown fields and values outside explicit safe shapes and semantics are omitted; generic secret guessing is only defense in depth, not the admission rule.
8. The contract rejects full phone numbers, customer names, credentials, passwords, hashes, secrets, session/access/ticket tokens, OTPs, check-in proof, internal notes, and arbitrary service fields at the defined construction boundary. Callers remain responsible for sourcing each typed business value from its named domain field rather than deliberately mislabeling data.
9. Critical mutations and their audit records commit atomically: a failed audit write fails the mutation.

## Actor contract

| Actor type | Identity contract |
|---|---|
| `anonymous` | No actor ID, system actor, or policy version; only explicitly allowed unauthenticated security events such as failed login. |
| `customer` | Required opaque customer/public principal ID; never a ticket access token; no system actor or policy version. |
| `user` | Required opaque internal user ID; no system actor or policy version. |
| `system` | Stable worker/job name plus evaluated policy version; user actor ID must be empty. |

All actions require a UUIDv7 `request_id`. System jobs use the UUIDv7 job-run identifier in that field.

### Source IP and user agent

`NetworkContextRelevant` marks authentication events and report exports as candidates for source-IP/user-agent attribution. The domain context accepts neither. The HTTP layer derives the address from the connection, or from the forwarding header only when the peer is inside `TRUSTED_PROXY_CIDRS`, and bounds the user agent. The retention job removes both fields after their retention period.

## Action catalog

`Request` is required for every row and is omitted from the table only to reduce repetition.

| Stable action code | Entity | Allowed actors | Location | Reason |
|---|---|---|:---:|:---:|
| `auth.login_succeeded` | `auth_session` | user | No | No |
| `auth.login_failed` | `auth_session` | anonymous, user | No | No |
| `auth.session_revoked` | `auth_session` | user | No | Yes |
| `queue.check_in_assisted` | `queue_ticket` | user | Yes | Yes |
| `queue.cancelled` | `queue_ticket` | customer, user | Yes | Staff only |
| `queue.called` | `queue_ticket` | user | Yes | No |
| `queue.recalled` | `queue_ticket` | user | Yes | No |
| `queue.skipped` | `queue_ticket` | user | Yes | Yes |
| `queue.restored` | `queue_ticket` | user | Yes | Yes |
| `queue.no_show` | `queue_ticket` | user, system | Yes | Yes |
| `queue.reassigned` | `queue_ticket` | user | Yes | Yes |
| `queue.priority_changed` | `queue_ticket` | user | Yes | Yes |
| `queue.manually_reordered` | `queue_ticket` | user | Yes | Yes |
| `queue.status_overridden` | `queue_ticket` | user | Yes | Yes |
| `queue.registered` | `queue_ticket` | customer, user | Yes | No |
| `queue.checked_in` | `queue_ticket` | customer, user | Yes | No |
| `queue.serving_started` | `queue_ticket` | user | Yes | No |
| `queue.completed` | `queue_ticket` | user | Yes | No |
| `queue.expired` | `queue_ticket` | system | Yes | Yes |
| `counter_session.opened` | `counter_session` | user | Yes | No |
| `counter_session.closed` | `counter_session` | user | Yes | No |
| `report.exported` | `report_export` | user | No | Yes |
| `outbox.redriven` | `outbox_event` | user | No | Yes |
| `organization.updated` | `organization` | user | No | No |
| `location.updated` | `location` | user | Yes | No |
| `location.status_changed` | `location` | user | Yes | Yes |
| `service.updated` | `service` | user | Yes | No |
| `service.status_changed` | `service` | user | Yes | Yes |
| `capacity.updated` | `capacity` | user | Yes | Yes |
| `schedule.updated` | `schedule` | user | Yes | Yes |
| `holiday.updated` | `holiday` | user | Yes | Yes |
| `check_in_policy.updated` | `check_in_policy` | user | Yes | Yes |
| `lateness_policy.updated` | `lateness_policy` | user | Yes | Yes |
| `counter.updated` | `counter` | user | Yes | No |
| `counter_service.updated` | `counter_service` | user | Yes | No |
| `user.created` | `user` | user | No | No |
| `user.status_changed` | `user` | user | No | Yes |
| `user.location_changed` | `user` | user | Yes | Yes |
| `role.changed` | `role` | user | No | Yes |
| `permission.changed` | `permission` | user | No | Yes |
| `queue.deadline_extended` | `queue_ticket` | user | Yes | Yes |
| `queue.capability_rotated` | `queue_ticket` | user | Yes | Yes |
| `user.updated` | `user` | user | No | No |
| `user.role_changed` | `user` | user | No | Yes |
| `user.credential_reset` | `user` | user | No | Yes |

`queue.priority_changed`, `queue.manually_reordered`, `queue.status_overridden`, `role.changed`, `permission.changed` and `organization.updated` are reserved vocabulary. No use case records them: policy forbids the first three, and roles, permissions and the organization change only through migrations.

### Canonical reason-code allowlist

Reason is never free text and must never be derived from a person's name or other customer/staff data. `AllowedReasonCodes(action, actor)` returns the exact typed vocabulary used by `ValidateContext`; all other values, including `CUSTOMER_JANE_DOE` and `UNREGISTERED_REASON`, are rejected.

| Action and actor | Allowed reason codes |
|---|---|
| `auth.session_revoked` / user | `SESSION_SECURITY_RESPONSE`, `ACCOUNT_DEACTIVATED`, `CREDENTIAL_CHANGED`, `USER_LOGOUT`, `ACCESS_CHANGED` |
| `queue.check_in_assisted` / user | `STAFF_ASSISTANCE`, `ACCESSIBILITY_ASSISTANCE` |
| `queue.cancelled` / customer | `CUSTOMER_REQUESTED` when an optional reason is supplied |
| `queue.cancelled` / user | `CUSTOMER_REQUEST_CONFIRMED`, `DUPLICATE_TICKET`, `POLICY_VIOLATION` |
| `queue.skipped` / user | `UNANSWERED_AFTER_THREE_CALLS`, `CUSTOMER_TEMPORARILY_UNAVAILABLE`, `OPERATIONAL_FLOW` |
| `queue.restored` / user | `CUSTOMER_RETURNED`, `SUPERVISOR_APPROVED` |
| `queue.no_show` / user | `UNANSWERED_AFTER_RESTORE`, `CUSTOMER_ABSENT`, `RESTORE_WINDOW_EXPIRED` |
| `queue.no_show` / system | `RESTORE_WINDOW_EXPIRED`, `CHECK_IN_DEADLINE_PASSED` |
| `queue.reassigned` / user | `COUNTER_UNAVAILABLE`, `SERVICE_ROUTING_CORRECTION` |
| `queue.priority_changed` / user | `APPROVED_PRIORITY_ACCOMMODATION`, `OPERATIONAL_CORRECTION` |
| `queue.manually_reordered`, `queue.status_overridden` / user | `OPERATIONAL_CORRECTION` |
| `queue.expired` / system | `BOOKING_WINDOW_EXPIRED`, `RESTORE_WINDOW_EXPIRED`, `NO_CHECK_IN_OPPORTUNITY` |
| `report.exported` / user | `APPROVED_OPERATIONAL_REPORT` |
| `outbox.redriven` / user | `APPROVED_REDRIVE` |
| `holiday.updated` / user | `APPROVED_CONFIGURATION_CHANGE`, `PUBLIC_HOLIDAY`, `STAFF_SHORTAGE`, `FACILITY_ISSUE`, `OPERATIONAL_CLOSURE` |
| Other configuration/status policy actions / user | `APPROVED_CONFIGURATION_CHANGE` |
| `queue.deadline_extended` / user | `CUSTOMER_DELAY_REPORTED`, `ACCESSIBILITY_ASSISTANCE`, `OPERATIONAL_FLOW` |
| `queue.capability_rotated` / user | `CUSTOMER_IDENTITY_VERIFIED`, `SESSION_SECURITY_RESPONSE` |
| `user.status_changed`, `user.credential_reset` / user | `ACCOUNT_ADMINISTRATION` |
| `user.location_changed`, `user.role_changed`, `role.changed`, `permission.changed` / user | `ACCESS_ADMINISTRATION` |

## Field-level redaction

`Redact(entity, input)` returns a new map and never mutates caller data. A field is retained only when its entity-specific validator accepts both its Go type and documented shape. Internal IDs are bare canonical UUIDv7 values; prefixed decimal IDs, UUIDv1-v6, public capability tokens, and display codes are rejected. Counts and durations use narrow domain bounds, timestamps must be non-zero UTC `time.Time` values, queue prefixes begin with a letter, and dates, clock times, time zones, and booleans have dedicated validators. `location_ids` is the sole approved string-list field and every member must be UUIDv7. Maps, structs, arbitrary arrays, free text, and values that merely happen to be scalar are dropped.

The hard-deny key-fragment check remains defense in depth, but admission never depends on generic secret detection: every retained field has a positive safe-value contract. Free-text/code fields not necessary to reconstruct the audited state (`failure_code`, `report_type`, `event_type`, `last_error_code`, role `name`, and permission `code`) are intentionally excluded. The action and opaque entity ID identify those records without copying potentially sensitive content.

| Entity | Allowed before/after fields |
|---|---|
| `auth_session` | `outcome`, `session_status`, `revoked_at` |
| `queue_ticket` | `status`, `previous_status`, `new_status`, `source`, `service_id`, `location_id`, `counter_id`, `capacity_released`, `policy_version`, `call_number`, `restore_cycle`, `deadline_at`, `deadline_revision` |
| `counter_session` | `status`, `counter_id`, `service_id`, `location_id`, `officer_id`, `opened_at`, `closed_at` |
| `report_export` | `format`, `range_start`, `range_end`, `location_id`, `expires_at` |
| `outbox_event` | `event_version`, `status`, `attempt_count` |
| `organization` | `status`, `timezone` |
| `location` | `status`, `timezone` |
| `service` | `status`, `prefix`, `average_duration_minutes`, `capacity`, `booking_horizon_days`, `cutoff_minutes` |
| `capacity` | `service_id`, `location_id`, `visit_date`, `capacity` |
| `schedule` | `service_id`, `location_id`, `day_of_week`, `start_time`, `end_time`, `capacity`, `status` |
| `holiday` | `location_id`, `service_id`, `date`, `start_time`, `end_time`, `capacity`, `status`, `closure_type` |
| `check_in_policy` | `mechanism`, `opens_before_minutes`, `deadline_after_minutes`, `qr_validity_minutes` |
| `lateness_policy` | `arrival_tolerance_minutes`, `extension_limit_minutes`, `restore_window_minutes` |
| `counter` | `status`, `number`, `location_id` |
| `counter_service` | `counter_id`, `service_id`, `location_id`, `enabled` |
| `user` | `status`, `role_id`, `location_ids` |
| `role` | `status` |
| `permission` | `enabled`, `role_id` |

Unknown entities have an empty allowlist. A hard-deny key check remains in front of the allowlist so later edits cannot accidentally admit key names containing password, credential, secret, token, API key, OTP, phone, customer name, proof, internal note, or additional field.

## Requirement coverage

| Requirement | Catalog coverage |
|---|---|
| PRD §13.2 authentication audit | `auth.login_succeeded`, `auth.login_failed`, `auth.session_revoked` |
| PRD §13.2 configuration audit | organization/location/service/capacity/schedule/holiday/check-in/lateness/counter action groups |
| PRD §13.2 queue mutations/interventions | registration, check-in, service start, completion, expiry, assistance, cancellation, call/recall, skip/restore/no-show, reassignment, priority, manual reorder, and status-override codes |
| PRD acceptance criterion 14 | Typed catalog, deny-by-default payloads and transactional persistence; `backend/test/integration` asserts the records. |
| AGENTS §14 actor/action/entity context | `Definition`, `Context`, and `ValidateContext` enforce actor, request, location, reason, and policy requirements. |
| AGENTS §14 redacted before/after values | Per-entity allowlists and hard sensitive-key denial are tested independently. |
| AGENTS §14 configuration/user/role changes | Configuration, user, role, and permission action groups are present. |
| DESIGN §30 counter/report/outbox administration | Counter sessions, report export, and outbox re-drive have stable codes and context rules. |
| DESIGN §30 system actor | System jobs must name themselves and their policy version and cannot carry a user actor ID. |
| DESIGN §30 source IP/user agent | Relevance metadata is explicit; the HTTP layer extracts trusted values and the retention job removes them. |

## Persistence and access

- **Append-only:** the runtime database roles hold only `INSERT` and `SELECT` on `audit_logs`. The worker role may additionally clear expired addresses and delete expired rows, as `PRIVACY_POLICY_V1` requires. `antreinctl` uses the schema owner and never runs inside a serving container.
- **Scope:** reads need the `audit_logs.read` permission. Location-scoped roles see only records of their own locations.
- **Retention:** 24 months, applied by the retention job; see [`docs/runbooks/data-operations.md`](../runbooks/data-operations.md).
