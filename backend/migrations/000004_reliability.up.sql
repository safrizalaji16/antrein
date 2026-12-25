-- Idempotency, outbox, realtime history, notifications, audit, and retention.

CREATE TABLE idempotency_keys (
    scope        text NOT NULL,
    key_digest   bytea NOT NULL,
    fingerprint  bytea NOT NULL,
    response     bytea, -- encrypted; may embed a public capability
    created_at   timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL,
    PRIMARY KEY (scope, key_digest)
);
CREATE INDEX ix_idempotency_expiry ON idempotency_keys (expires_at);

CREATE TABLE outbox_events (
    id               uuid PRIMARY KEY,
    event_type       text NOT NULL,
    event_version    smallint NOT NULL,
    ticket_id        uuid,
    location_id      uuid NOT NULL,
    payload          jsonb NOT NULL,
    occurred_at      timestamptz NOT NULL,
    published_at     timestamptz,
    next_attempt_at  timestamptz NOT NULL,
    attempt_count    integer NOT NULL DEFAULT 0,
    last_error       text,
    dead_at          timestamptz
);
CREATE INDEX ix_outbox_pending ON outbox_events (next_attempt_at, id) WHERE published_at IS NULL AND dead_at IS NULL;
CREATE INDEX ix_outbox_published ON outbox_events (published_at) WHERE published_at IS NOT NULL;

CREATE TABLE realtime_scopes (
    scope    text PRIMARY KEY,
    version  bigint NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE realtime_events (
    seq            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id       uuid NOT NULL CONSTRAINT uq_realtime_event UNIQUE,
    outbox_id      uuid NOT NULL,
    scope          text NOT NULL,
    scope_version  bigint NOT NULL,
    event_type     text NOT NULL,
    occurred_at    timestamptz NOT NULL,
    created_at     timestamptz NOT NULL,
    CONSTRAINT uq_realtime_outbox_scope UNIQUE (outbox_id, scope)
);
CREATE INDEX ix_realtime_scope ON realtime_events (scope, seq);
CREATE INDEX ix_realtime_created ON realtime_events (created_at);

-- Alerts for the digital ticket. BROWSER rows exist only after opt-in.
CREATE TABLE notifications (
    id             uuid PRIMARY KEY,
    ticket_id      uuid NOT NULL REFERENCES queue_tickets (id),
    dedupe_key     text NOT NULL CONSTRAINT uq_notifications_dedupe UNIQUE,
    channel        text NOT NULL CHECK (channel IN ('IN_PAGE', 'BROWSER')),
    kind           text NOT NULL CHECK (kind IN ('NEAR_TURN_FIVE', 'NEAR_TURN_TWO', 'CALLED', 'SKIPPED', 'CANCELLED', 'COMPLETED')),
    status         text NOT NULL CHECK (status IN ('PENDING', 'SENT', 'SUPPRESSED', 'FAILED_FINAL')),
    occurred_at    timestamptz NOT NULL,
    resolved_at    timestamptz,
    created_at     timestamptz NOT NULL
);
CREATE INDEX ix_notifications_ticket ON notifications (ticket_id, occurred_at DESC);

CREATE TABLE audit_logs (
    id              uuid PRIMARY KEY,
    action          text NOT NULL,
    entity_type     text NOT NULL,
    entity_id       uuid NOT NULL,
    actor_type      text NOT NULL CHECK (actor_type IN ('anonymous', 'customer', 'user', 'system')),
    actor_id        uuid,
    system_actor    text,
    policy_version  text,
    location_id     uuid,
    reason          text,
    before_data     jsonb,
    after_data      jsonb,
    request_id      uuid NOT NULL,
    ip_address      text,
    user_agent      text,
    occurred_at     timestamptz NOT NULL
);
CREATE INDEX ix_audit_time ON audit_logs (occurred_at DESC, id DESC);
CREATE INDEX ix_audit_location ON audit_logs (location_id, occurred_at DESC);
CREATE INDEX ix_audit_entity ON audit_logs (entity_type, entity_id, occurred_at DESC);
CREATE INDEX ix_audit_actor ON audit_logs (actor_id, occurred_at DESC);

-- De-identified daily totals kept after ticket deletion. Cells below ten
-- records are stored as NULL so small groups cannot be re-identified.
CREATE TABLE ticket_daily_aggregates (
    service_id             uuid NOT NULL REFERENCES services (id),
    location_id            uuid NOT NULL REFERENCES locations (id),
    service_date           date NOT NULL,
    created_count          integer CHECK (created_count >= 10),
    completed_count        integer CHECK (completed_count >= 10),
    cancelled_count        integer CHECK (cancelled_count >= 10),
    no_show_count          integer CHECK (no_show_count >= 10),
    online_count           integer CHECK (online_count >= 10),
    walk_in_count          integer CHECK (walk_in_count >= 10),
    average_wait_minutes   integer,
    average_service_minutes integer,
    created_at             timestamptz NOT NULL,
    PRIMARY KEY (service_id, service_date)
);

CREATE TABLE deletion_ledger (
    id              uuid PRIMARY KEY,
    subject_digest  bytea NOT NULL,
    subject_type    text NOT NULL CHECK (subject_type IN ('queue_ticket', 'user')),
    reason          text NOT NULL,
    deleted_at      timestamptz NOT NULL
);
CREATE INDEX ix_deletion_ledger_time ON deletion_ledger (deleted_at);

CREATE TABLE legal_holds (
    id           uuid PRIMARY KEY,
    ticket_id    uuid NOT NULL REFERENCES queue_tickets (id),
    case_id      text NOT NULL,
    legal_basis  text NOT NULL,
    created_at   timestamptz NOT NULL,
    review_at    timestamptz NOT NULL,
    released_at  timestamptz,
    CHECK (review_at <= created_at + interval '90 days')
);
CREATE INDEX ix_legal_holds_active ON legal_holds (ticket_id) WHERE released_at IS NULL;
