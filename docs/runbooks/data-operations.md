# Data Operations

`ctl` and `sql` are defined in [README.md](README.md).

## Migrations

`make up` applies pending migrations before API and worker start. By hand:

```bash
ctl migrate version
ctl migrate up
ctl migrate down 1   # drops the objects and the data of the newest migration
```

`/readyz` answers `503` while the schema version differs from the version the program expects. Never change the schema by hand. A new change is a new pair of files in `backend/migrations`; a published migration is never edited.

## First administrator

An empty installation without seed data needs one account. The password comes from standard input, so it does not reach the shell history:

```bash
read -rs PASSWORD; printf '%s\n' "$PASSWORD" | docker compose --file deploy/compose.yaml run --rm -T ctl create-admin admin "Administrator"
```

All other accounts are created in the application.

## Deletion job

The worker runs it every hour. It may run at any time and any number of times:

```bash
ctl retention
```

It deletes ended tickets with their personal data, old alerts, sessions, idempotency keys, delivered events and audit records, and anonymizes accounts 90 days after deactivation. The periods are constants in `backend/internal/retention/domain`, taken from `PRIVACY_POLICY_V1`. Alert when `antrein_retention_last_success_timestamp` is older than one day.

## Legal hold

Only the legal or privacy owner may order a hold. It needs a case number, a legal basis and a review date at most 90 days ahead. There is no screen for it.

```sql
INSERT INTO legal_holds (id, ticket_id, case_id, legal_basis, created_at, review_at)
SELECT uuidv7(), id, 'CASE-NUMBER', 'LEGAL BASIS', now(), now() + interval '90 days'
FROM queue_tickets WHERE booking_code = 'TICKET-CODE' AND service_date = 'YYYY-MM-DD';
```

The statement must report `INSERT 0 1`; ticket codes repeat on other days and locations. The hold stops deletion of that ticket only. It lapses on the review date. Release it earlier with `UPDATE legal_holds SET released_at = now() WHERE case_id = 'CASE-NUMBER'`.

## Dead letters

An event becomes a dead letter after eight failed deliveries. Queue data is already correct at that point; a dead letter only means that an alert or a live update was not sent.

```bash
ctl outbox list
ctl outbox redrive EVENT-ID ADMIN-LOGIN
```

Find the cause in the worker log first. A redrive is audited under the named administrator. Delivering an event twice has no further effect. Undelivered dead letters are deleted after 30 days.

## Data-subject requests

`PRIVACY_POLICY_V1` requires verified identity, a case number and an answer within three days. The application has no workflow for this. Until one exists, no real customer data may be collected.
