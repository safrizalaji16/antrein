# Product Requirements Document (PRD)

## Antrein — Web-Based Online Queue Management System

| Information | Details |
|---|---|
| Product name | Antrein |
| Platform | Responsive web (desktop and mobile) |
| Document status | Draft v1.0 |
| Target release | MVP |
| Product owner | To be determined |
| Last updated | August 2, 2026 |

---

## 1. Product Overview

Antrein is a web-based queue management system that lets customers reserve a queue number before arriving at a service location. Customers can select a location and service, view the estimated waiting time, track queue progress in real time, and receive alerts when their turn is approaching.

Operational staff can open daily queues, call or recall customers, skip tickets, start and complete services, and monitor queue conditions. Administrators can configure locations, services, counters, operating hours, capacity, internal users, and reports.

Antrein's core value is not merely moving ticket issuance online. It is reducing physical waiting time without making day-to-day operations more complicated.

## 2. Problem Statement

Conventional queue systems require customers to arrive, collect a number, and wait without knowing when they will be served. This causes several problems:

- Customers spend unnecessary time waiting on-site.
- Waiting areas become overcrowded during peak hours.
- Customers lack a reliable service-time estimate.
- Staff struggle to manage capacity and sudden demand spikes.
- Management lacks structured data on volume, waiting time, service duration, and no-shows.
- Online reservations become ineffective when late arrivals and no-shows are not governed by clear operating rules.

## 3. Goals and Success Metrics

### 3.1 Goals

- Allow customers to join a queue from any device without installing an application.
- Reduce physical waiting time at service locations.
- Provide real-time queue information and service-time estimates.
- Give staff a simple and consistent queue-management workflow.
- Produce operational data for service-quality evaluation.

### 3.2 Initial success metrics

- At least 60% of queue registrations occur online after the initial adoption period.
- Median physical waiting time decreases by at least 30% from the pre-launch baseline.
- At least 95% of queue status changes reach customer devices within five seconds.
- At least 99% of tickets can be processed without administrator intervention.
- Staff can learn the primary dashboard workflow within 30 minutes.

These are initial targets and must be recalibrated after an operational baseline is available.

## 4. Scope

### 4.1 MVP scope

- Guest online queue registration.
- Location, service, and visit-date selection.
- Minimum customer identity collection.
- Unique queue number and ticket-code issuance.
- Digital ticket with real-time queue status.
- Estimated service time.
- Customer-initiated cancellation.
- On-site customer check-in.
- Officer dashboard for calling and processing tickets.
- Administration dashboard for core configuration.
- Public queue display for on-site screens.
- Basic operational history and reports.
- Audit logs for significant internal-user actions.

### 4.2 Out of scope for MVP

- Native Android or iOS applications.
- Online payments.
- Paid WhatsApp or SMS integrations and physical kiosks.
- Appointment scheduling with precise time slots.
- AI-based automatic queue prioritization.
- CRM, ERP, medical-record, or other external-system integrations.
- Languages other than Indonesian in the application UI.
- Loyalty programs and permanent customer profiles.

## 5. User Roles

### 5.1 Customer

A person seeking a service who wants to minimize on-site waiting. The registration flow must be short, clear, and usable without creating an account.

### 5.2 Counter Officer

An internal user serving customers. Officers need a simple dashboard to call, recall, skip, start, and complete tickets.

### 5.3 Supervisor

The person responsible for operations at a location. Supervisors monitor all counters, resolve queue exceptions, and review daily performance.

### 5.4 Administrator

An internal user who manages locations, services, counters, operating hours, capacity, holidays, and internal accounts.

### 5.5 Public Display Viewer

An on-site customer viewing called ticket numbers without seeing another customer's personal information.

## 6. Product Assumptions

- An organization may operate one or more service locations.
- Each location may provide multiple services through multiple counters.
- A customer has an active phone number as the primary contact identifier.
- Customers may join a queue without creating an account.
- One ticket applies to one customer, service, location, and visit date.
- Online and walk-in customers share one sequence to avoid conflicting queues.
- Staff devices and the server have a working internet connection.
- Waiting-time estimates are informational and are not guaranteed appointments.

## 7. Core User Journeys

### 7.1 Customer joins an online queue

1. The customer opens Antrein.
2. The customer selects a service location.
3. The customer selects a service and an available visit date.
4. Antrein displays the current ticket, queue length, estimated wait, operating hours, and remaining capacity.
5. The customer enters their name, phone number, and service-specific information.
6. The customer accepts the terms of service and privacy policy.
7. Antrein validates the data, capacity, schedule, and duplicate-ticket rules.
8. Antrein issues a queue number and unique ticket code.
9. The customer tracks progress from the digital ticket page.
10. The customer arrives and checks in before the configured deadline.
11. An officer calls the ticket.
12. The customer receives the service and the ticket is completed.

### 7.2 Walk-in registration

1. An officer or kiosk registers the customer.
2. Antrein issues a number from the same sequence used by online tickets.
3. The ticket follows the same check-in and processing rules.

### 7.3 Officer processes a ticket

1. The officer signs in and opens a counter session.
2. The officer views tickets that are ready to be called.
3. The officer selects **Call Next**.
4. Antrein assigns the ticket to the counter and changes its status to `CALLED`.
5. The officer may recall the ticket if the customer does not respond.
6. When the customer arrives at the counter, the officer selects **Start Service**.
7. After serving the customer, the officer selects **Complete** and may add an internal note.
8. Antrein updates operational statistics and proceeds to the next ticket.

## 8. Queue Status Model

| Status | Meaning | Primary actor |
|---|---|---|
| `BOOKED` | Ticket issued; customer has not checked in | System/customer |
| `CHECKED_IN` | Customer has arrived and is ready to be called | Customer/officer |
| `CALLED` | Ticket is being called to a counter | Officer |
| `SERVING` | Service is in progress | Officer |
| `COMPLETED` | Service completed | Officer |
| `SKIPPED` | Temporarily skipped because the customer did not respond | Officer |
| `CANCELLED` | Ticket cancelled | Customer/officer |
| `NO_SHOW` | Customer did not arrive within the allowed period | System/officer |
| `EXPIRED` | Ticket is no longer valid | System |

The server must validate every transition. Terminal states are `COMPLETED`, `CANCELLED`, `NO_SHOW`, and `EXPIRED`.

## 9. Functional Requirements

### 9.1 Customer portal

- **FR-CUS-01 — Browse services:** View active locations, services, requirements, operating hours, available dates, remaining capacity, and estimated wait.
- **FR-CUS-02 — Join queue:** Register using full name, phone number, location, service, visit date, configurable service fields, and required consent.
- **FR-CUS-03 — Digital ticket:** Show queue number, unique code or QR code, location, service, visit date, current number, people ahead, estimated call time, check-in deadline, and arrival instructions.
- **FR-CUS-04 — Live tracking:** Open a ticket through an unguessable link without signing in. Fall back to polling if the real-time connection fails.
- **FR-CUS-05 — Check-in:** Support an on-site QR code, location code, or officer-assisted check-in. Remote check-in is excluded from MVP.
- **FR-CUS-06 — Cancellation:** Permit cancellation before `CALLED` or `SERVING`, subject to confirmation.
- **FR-CUS-07 — Ticket recovery:** Reopen a ticket from its unique link, with optional phone-and-OTP recovery when an OTP provider is available.

### 9.2 Officer dashboard

- **FR-OFF-01 — Authentication:** Officers sign in using internal credentials, with access restricted by role and location.
- **FR-OFF-02 — Counter session:** Select a location, service, and counter. A counter cannot have overlapping active sessions.
- **FR-OFF-03 — Call next:** Atomically assign and call the next eligible ticket under the active priority policy.
- **FR-OFF-04 — Recall:** Recall the active ticket and record each call time.
- **FR-OFF-05 — Skip:** Mark a ticket `SKIPPED` with a required reason. Eligible skipped tickets may later be recalled.
- **FR-OFF-06 — Start and complete service:** Record service start and completion timestamps and calculate duration.
- **FR-OFF-07 — Walk-in ticket:** Register an on-site customer using the same number generator as the customer portal.
- **FR-OFF-08 — Search:** Find tickets by queue number, ticket code, customer name, or phone number, subject to permissions.

### 9.3 Supervisor and administration dashboard

- **FR-ADM-01 — Locations:** Create, edit, activate, and deactivate locations, including address, time zone, contact information, and operating hours.
- **FR-ADM-02 — Services:** Configure name, queue prefix, supported counters, expected duration, daily capacity, registration window, check-in policy, and additional fields.
- **FR-ADM-03 — Counters:** Create and deactivate counters and associate them with supported services.
- **FR-ADM-04 — Schedule exceptions:** Close registration or override operating hours for specific dates without changing the recurring schedule.
- **FR-ADM-05 — Users and roles:** Manage `ADMIN`, `SUPERVISOR`, and `OFFICER` accounts with location restrictions.
- **FR-ADM-06 — Live monitoring:** View tickets by status, active counters, waiting times, called tickets, and potential congestion.
- **FR-ADM-07 — Queue intervention:** Cancel, restore skipped tickets, reassign supported tickets, or mark `NO_SHOW`, always with a reason.
- **FR-ADM-08 — Reporting:** Filter and export reports by date range, location, service, officer, and status.

### 9.4 Public queue display

- **FR-DSP-01 — Current calls:** Show called queue numbers and destination counters without displaying personal data.
- **FR-DSP-02 — Recent calls:** Show a configurable number of recently called tickets.
- **FR-DSP-03 — Voice call:** Announce ticket and counter numbers when supported by the browser and device configuration.

## 10. Business Rules

### 10.1 Numbering

- A queue number is unique within a location, service, and visit date.
- Default format: `{PREFIX}-{NUMBER}`, for example `CS-023`.
- Sequences reset daily in the location's time zone.
- Number generation must be atomic under concurrent traffic.

### 10.2 Call order

- Default to FIFO by registration time among `CHECKED_IN` tickets.
- Tickets that have not checked in cannot be called.
- Priority queues require an explicit organizational policy and verifiable criteria.
- Every manual intervention must be recorded in the audit log.

### 10.3 Capacity and duplicates

- Registration closes when the configured capacity is reached.
- A cancellation may restore capacity when operating time permits.
- Capacity may vary by location, service, and date.
- The same phone number cannot hold multiple active tickets for the same service and visit date.
- Administrators may allow simultaneous tickets for different services when operationally necessary.

### 10.4 Check-in, lateness, and no-shows

- Check-in begins at a configurable time, such as 60 minutes before the estimated call.
- Tickets not checked in by the end of service hours become `NO_SHOW` or `EXPIRED`.
- A ticket may become `SKIPPED` after a configurable number of unanswered calls, such as three calls within five minutes.
- Tolerances must be configurable per service.

### 10.5 Waiting-time estimate

The initial estimate uses recent average or median service duration:

`estimated_wait = effective_tickets_ahead × average_service_duration ÷ active_counters`

Antrein recalculates the estimate when a service completes, counter availability changes, a ticket is cancelled, or a supervisor intervenes. The UI must clearly label it as an estimate.

## 11. Notifications

### 11.1 MVP

- In-page updates whenever ticket status changes.
- Browser notifications with customer permission and browser support.
- Alerts at configurable thresholds, such as five and two tickets remaining.
- Alerts when a ticket is called, skipped, cancelled, or completed.

### 11.2 Future channels

- WhatsApp template messages.
- SMS.
- Email.

The digital ticket remains the source of truth because third-party delivery may be delayed or fail.

## 12. Role-Based Access Control

| Capability | Customer | Officer | Supervisor | Admin |
|---|:---:|:---:|:---:|:---:|
| Create/cancel own ticket | Yes | Yes | Yes | Yes |
| View own ticket | Yes | Yes | Yes | Yes |
| Process tickets at a counter | No | Yes | Yes | Yes |
| View all tickets at a location | No | Limited | Yes | Yes |
| Override ticket status | No | Limited | Yes | Yes |
| Manage schedules and capacity | No | No | Limited | Yes |
| Manage users and global configuration | No | No | No | Yes |
| View reports | No | Limited | Yes | Yes |
| View audit logs | No | No | Limited | Yes |

## 13. Non-Functional Requirements

### 13.1 Performance and reliability

- Main customer pages load within three seconds on a normal mobile connection.
- Read API response target: p95 below 500 ms, excluding third-party services.
- Status changes reach clients within five seconds under normal conditions.
- Initial capacity target: at least 1,000 active tickets per location per day.
- MVP monthly availability target: at least 99.5%.
- Ticket creation and call operations must be idempotent or protected from duplicate submission.
- Concurrent requests must never produce duplicate queue numbers.
- Database backups must run automatically and restoration must be tested periodically.

### 13.2 Security and privacy

- All traffic uses HTTPS.
- Passwords use a secure password-hashing algorithm.
- Internal sessions or tokens expire and can be revoked.
- Internal endpoints enforce RBAC.
- Public ticket links use cryptographically random tokens rather than sequential IDs.
- Apply rate limits to registration, login, ticket recovery, and sensitive public endpoints.
- Never expose personal data on public displays or application logs.
- Audit authentication, configuration changes, and queue interventions.
- Consent and retention follow organizational policy and applicable data-protection law.

### 13.3 Accessibility and responsiveness

- Support mobile screens from 320 px wide.
- Core functions must be keyboard accessible.
- Do not communicate status using color alone.
- Forms must have labels, clear errors, and adequate contrast.
- Target WCAG 2.1 AA for primary journeys.

### 13.4 Observability

- Structured logs include request IDs.
- Provide health and readiness endpoints.
- Track request rate, error rate, latency, real-time connections, active queues, and notification failures.
- Alert the operations team about critical failures.

## 14. Conceptual Data Model

| Entity | Key fields |
|---|---|
| `Organization` | id, name, status |
| `Location` | id, organization_id, name, address, timezone, operating_hours, status |
| `Service` | id, location_id, name, prefix, average_duration, capacity, check_in_policy, status |
| `Counter` | id, location_id, name/number, status |
| `CounterService` | counter_id, service_id |
| `InternalUser` | id, name, email/username, password_hash, role, status |
| `UserLocation` | user_id, location_id |
| `QueueTicket` | id, public_token, queue_number, customer_name, phone, location_id, service_id, visit_date, source, status, estimated_at, checked_in_at, called_at, serving_at, completed_at |
| `QueueEvent` | id, ticket_id, previous_status, new_status, actor_id, reason, occurred_at |
| `CounterSession` | id, counter_id, officer_id, opened_at, closed_at, status |
| `ServiceSchedule` | id, service_id, date/day, start_time, end_time, capacity, status |
| `Notification` | id, ticket_id, channel, type, status, sent_at, error_message |
| `AuditLog` | id, actor_id, action, entity_type, entity_id, before_data, after_data, ip_address, created_at |

Access to phone numbers and other personal information must be restricted. Field-level encryption should be considered based on organizational risk.

## 15. Initial API Design

### 15.1 Public/customer endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/api/v1/locations` | List active locations |
| `GET` | `/api/v1/locations/{id}/services` | List services at a location |
| `GET` | `/api/v1/services/{id}/availability` | Get capacity and estimate |
| `POST` | `/api/v1/queue-tickets` | Create a queue ticket |
| `GET` | `/api/v1/queue-tickets/{token}` | View ticket and status |
| `POST` | `/api/v1/queue-tickets/{token}/check-in` | Check in |
| `POST` | `/api/v1/queue-tickets/{token}/cancel` | Cancel ticket |
| `GET` | `/api/v1/displays/{locationCode}` | Retrieve privacy-safe public-display data |

### 15.2 Internal endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/auth/login` | Internal user login |
| `POST` | `/api/v1/counter-sessions` | Open a counter session |
| `POST` | `/api/v1/counter-sessions/{id}/next` | Call the next ticket |
| `POST` | `/api/v1/queue-tickets/{id}/recall` | Recall a ticket |
| `POST` | `/api/v1/queue-tickets/{id}/skip` | Skip a ticket |
| `POST` | `/api/v1/queue-tickets/{id}/start` | Start service |
| `POST` | `/api/v1/queue-tickets/{id}/complete` | Complete service |
| `GET` | `/api/v1/admin/queues` | Monitor and search queues |
| `GET` | `/api/v1/admin/reports/queues` | Retrieve queue reports |

The final API contract must use OpenAPI and a consistent error format.

## 16. Pages and Navigation

### Customer

- Home/location selection.
- Service and date selection.
- Registration and confirmation.
- Digital ticket and live status.
- Check-in.
- Cancellation result or expired ticket.

### Officer

- Login and counter selection.
- Counter dashboard.
- Ticket details and search.
- Walk-in registration.
- Session summary.

### Supervisor/Admin

- Operations dashboard and queue management.
- Locations, services, schedules, counters, and exceptions.
- Users and roles.
- Reports and audit logs.

### Public

- Location-specific queue display.

## 17. Reports and Analytics

MVP provides:

- Counts of created, completed, cancelled, skipped, and no-show tickets.
- Online versus walk-in registrations.
- Average and median waiting time.
- Average and median service duration.
- Volume by hour, day, location, and service.
- Counter and officer productivity with appropriate access restrictions.
- Capacity utilization and no-show rates.

Reports can be filtered and exported to CSV. Waiting time is defined as the period from check-in until service begins.

## 18. MVP Acceptance Criteria

The MVP is ready for a pilot when:

1. A customer can receive a unique ticket through a mobile browser without creating an account.
2. Antrein rejects registration when the service is closed, capacity is exhausted, data is invalid, or duplicate-ticket rules apply.
3. A customer can view the ticket status, current number, tickets ahead, and estimated wait through the ticket link.
4. A customer can check in only through a mechanism permitted by the location.
5. An officer can open a counter and call, recall, skip, start, and complete tickets.
6. Two officers cannot call the same ticket concurrently.
7. Online and walk-in registrations share a duplicate-free number sequence.
8. Status changes appear on ticket pages and public displays within five seconds under normal conditions.
9. Public displays do not reveal names, phone numbers, or other sensitive data.
10. Administrators can manage locations, services, schedules, capacity, counters, and users.
11. Supervisors can monitor active queues and intervene with a recorded reason.
12. Antrein reports volume, waiting time, service duration, cancellations, and no-shows.
13. Every internal endpoint rejects unauthenticated or unauthorized access.
14. Significant actions appear in the audit log.
15. Backup, minimum recovery, logging, monitoring, and health checks have been tested in staging.

## 19. Product Metrics

Primary metrics include online-registration adoption, median physical wait, median post-check-in wait, ticket completion rate, no-show rate, and estimate accuracy.

Guardrails include duplicate-ticket rate, ticket-creation error rate, supervisor interventions, late-arrival rate, real-time update failures, and complaints about queue fairness.

## 20. Key Risks and Mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Customer reserves but does not arrive | Wasted capacity | Mandatory check-in, reminders, tolerance window, no-show status |
| Inaccurate estimate | Late arrivals and reduced trust | Dynamic recalculation, display ranges, clearly label estimates |
| Two counters claim one ticket | Confusion and inconsistent data | Database transaction, locking, idempotency key |
| Bot or spam registration | False capacity exhaustion | Rate limiting, phone validation, adaptive CAPTCHA if needed |
| Location internet outage | Operations stop | Connection status, retry, manual fallback procedure; full offline mode is not MVP |
| Online users appear to bypass walk-ins | On-site conflict | One shared sequence and clearly published rules |
| Customer-data exposure | Legal and reputational damage | Data minimization, RBAC, random tokens, encryption, audit, limited retention |
| Unjustified manual reordering | Unfairness and poor auditability | Restricted permissions and mandatory intervention reasons |
| Third-party notification failure | Customers miss calls | Digital ticket as source of truth, retries, delivery monitoring |

## 21. Dependencies

- Frontend and backend hosting.
- Relational database.
- WebSocket or Server-Sent Events capability.
- Email, WhatsApp, or SMS provider if those channels are introduced.
- Domain, HTTPS, monitoring, logging, and backup services.
- Operational decisions on capacity, lateness, priority, and no-shows.

## 22. Delivery Phases

### Phase 0 — Discovery and validation

- Map the current queue process.
- Measure baseline volume, waiting time, service duration, and no-shows.
- Define lateness, check-in, capacity, and priority rules.
- Prototype and test with customers and officers.

### Phase 1 — MVP/Pilot

- Customer portal and digital ticket.
- Real-time updates and counter dashboard.
- Walk-in registration and public display.
- Core administration and reports.
- Audit, security, monitoring, and backup.

### Phase 2 — Operational enhancements

- WhatsApp, SMS, and email.
- Time-slot appointments.
- Satisfaction surveys.
- Advanced priority rules and analytics.
- Kiosk and thermal-printer integration.

### Phase 3 — Integration and scale

- External business-system integrations.
- Internal-user single sign-on.
- Multi-organization tenancy if offered as SaaS.
- Historical-data-based capacity optimization and wait prediction.

## 23. Open Questions

1. Which industry will Antrein serve: clinic, bank, workshop, salon, government office, or general services?
2. Will the organization operate one location or multiple branches?
3. Must customers sign in or verify an OTP, or are a name and phone number sufficient?
4. Are tickets limited to the current day or bookable several days in advance?
5. What are the lateness rules, and how many recalls are allowed?
6. Is on-site check-in mandatory, and which method should be used?
7. Are priority categories required, and who verifies eligibility?
8. Do online and walk-in tickets share capacity or receive separate quotas?
9. Which notification channels are mandatory at launch?
10. Are printed tickets and physical displays or speakers required?
11. What are the expected daily volume, branch count, service count, counter count, and concurrent officer count?
12. How long must customer data be retained?

## 24. Definition of Done

A feature is complete when:

- Its acceptance criteria are satisfied.
- Relevant unit and integration tests pass.
- Critical journeys have end-to-end coverage.
- Permissions, validation, error, loading, and empty states are implemented.
- The UI has been tested on major desktop and mobile browsers.
- Basic accessibility has been reviewed.
- Important operations have appropriate logging and audit coverage.
- API and operating documentation are updated.
- The product owner or operational stakeholder approves UAT.

---

## Appendix A — MVP MoSCoW Priorities

| Priority | Features |
|---|---|
| Must have | Ticket creation, digital ticket, check-in, real-time status, officer dashboard, shared online/walk-in sequence, service configuration, public display, RBAC, audit, basic reports |
| Should have | Browser notifications, QR check-in, CSV export, schedule exceptions, voice calls |
| Could have | OTP, satisfaction survey, location branding, WhatsApp/email reminders |
| Won't have in MVP | Native mobile apps, payments, AI prediction, enterprise integrations, full offline mode |

## Appendix B — UX Principles

- A customer should obtain a ticket in no more than five primary steps.
- The ticket prioritizes queue number, current number, tickets ahead, estimate, and arrival instructions.
- Officer actions that change status must be large, unambiguous, and protected against double submission.
- Every state must explain what happened and what the user should do next.
- Public views must minimize personal data.
