-- Queue sequences, tickets, calls, and immutable transition history.

-- One row per service day. Its row lock serializes capacity and numbering.
CREATE TABLE queue_sequences (
    service_id    uuid NOT NULL,
    location_id   uuid NOT NULL,
    service_date  date NOT NULL,
    last_value    integer NOT NULL DEFAULT 0 CHECK (last_value >= 0),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (service_id, service_date),
    FOREIGN KEY (service_id, location_id) REFERENCES services (id, location_id)
);

CREATE TABLE queue_tickets (
    id                      uuid PRIMARY KEY,
    location_id             uuid NOT NULL,
    service_id              uuid NOT NULL,
    service_date            date NOT NULL,
    source                  text NOT NULL CHECK (source IN ('ONLINE', 'WALK_IN')),
    queue_sequence          integer NOT NULL CHECK (queue_sequence > 0),
    prefix                  text NOT NULL,
    queue_number            text NOT NULL,
    booking_code            text NOT NULL,

    -- Capability digest only; the raw public token is never persisted.
    public_token_digest     bytea NOT NULL CONSTRAINT uq_queue_public_token UNIQUE,
    public_token_expires_at timestamptz NOT NULL,

    -- AES-256-GCM ciphertext and keyed blind indexes for customer PII.
    customer_name_ct        bytea NOT NULL,
    customer_phone_ct       bytea NOT NULL,
    customer_phone_digest   bytea NOT NULL,
    customer_name_digests   bytea[] NOT NULL DEFAULT '{}',
    additional_fields_ct    bytea,
    internal_note_ct        bytea,
    consent_version         text NOT NULL,
    consented_at            timestamptz NOT NULL,

    status                  text NOT NULL CHECK (status IN ('BOOKED', 'CHECKED_IN', 'CALLED', 'SERVING', 'COMPLETED', 'SKIPPED', 'CANCELLED', 'NO_SHOW', 'EXPIRED')),
    status_reason           text,
    -- QUEUE_POLICY_V1 disables priority; a later policy must relax this check.
    priority                smallint NOT NULL DEFAULT 0 CHECK (priority = 0),
    policy_version          text NOT NULL,
    policy_snapshot         jsonb NOT NULL,

    service_start_at        timestamptz NOT NULL,
    service_end_at          timestamptz NOT NULL,
    check_in_opens_at       timestamptz NOT NULL,
    check_in_deadline_at    timestamptz NOT NULL,
    deadline_revision       integer NOT NULL DEFAULT 0,
    deadline_extended_at    timestamptz,

    booked_at               timestamptz NOT NULL,
    checked_in_at           timestamptz,
    -- The estimate at check-in, kept to measure how accurate estimates are.
    estimated_call_at       timestamptz,
    check_in_method         text CHECK (check_in_method IN ('LOCATION_QR', 'STAFF_ASSISTED')),
    called_at               timestamptz,
    last_called_at          timestamptz,
    serving_at              timestamptz,
    completed_at            timestamptz,
    skipped_at              timestamptz,
    cancelled_at            timestamptz,
    no_show_at              timestamptz,
    expired_at              timestamptz,
    terminal_at             timestamptz,

    call_cycle              smallint NOT NULL DEFAULT 0 CHECK (call_cycle BETWEEN 0 AND 1),
    calls_in_cycle          smallint NOT NULL DEFAULT 0 CHECK (calls_in_cycle BETWEEN 0 AND 3),
    cycle_started_at        timestamptz,
    total_calls             smallint NOT NULL DEFAULT 0 CHECK (total_calls BETWEEN 0 AND 5),

    capacity_consumed_at    timestamptz NOT NULL,
    capacity_released_at    timestamptz,
    assigned_counter_id     uuid REFERENCES counters (id),
    counter_session_id      uuid REFERENCES counter_sessions (id),
    near_turn_threshold     smallint,
    browser_alerts_enabled  boolean NOT NULL DEFAULT false,

    version                 integer NOT NULL DEFAULT 1,
    retention_due_at        timestamptz,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    FOREIGN KEY (service_id, location_id) REFERENCES services (id, location_id),
    CONSTRAINT uq_queue_sequence UNIQUE (service_id, service_date, queue_sequence),
    CONSTRAINT uq_queue_number UNIQUE (service_id, service_date, queue_number),
    CONSTRAINT uq_queue_booking_code UNIQUE (location_id, service_date, booking_code),
    CHECK (service_end_at > service_start_at),
    CHECK (check_in_deadline_at <= service_end_at AND check_in_opens_at <= service_end_at),
    CONSTRAINT ck_active_counter_assignment CHECK (
        status NOT IN ('CALLED', 'SERVING') OR (assigned_counter_id IS NOT NULL AND counter_session_id IS NOT NULL)),
    CONSTRAINT ck_terminal_marker CHECK (
        (status IN ('COMPLETED', 'CANCELLED', 'NO_SHOW', 'EXPIRED')) = (terminal_at IS NOT NULL)),
    CONSTRAINT ck_capacity_release CHECK (capacity_released_at IS NULL OR status = 'CANCELLED')
);

CREATE UNIQUE INDEX uq_active_phone_service_day ON queue_tickets (service_id, service_date, customer_phone_digest)
    WHERE status IN ('BOOKED', 'CHECKED_IN', 'CALLED', 'SERVING', 'SKIPPED');
CREATE UNIQUE INDEX uq_active_ticket_per_counter ON queue_tickets (assigned_counter_id)
    WHERE status IN ('CALLED', 'SERVING');
CREATE INDEX ix_queue_next ON queue_tickets (location_id, service_date, service_id, booked_at, queue_sequence)
    WHERE status = 'CHECKED_IN';
CREATE INDEX ix_queue_active ON queue_tickets (service_id, service_date) WHERE terminal_at IS NULL;
CREATE INDEX ix_queue_service_day ON queue_tickets (service_id, service_date, status);
CREATE INDEX ix_queue_location_day ON queue_tickets (location_id, service_date, booked_at DESC, id DESC);
CREATE INDEX ix_queue_recent_calls ON queue_tickets (location_id, service_date, last_called_at DESC) WHERE last_called_at IS NOT NULL;
CREATE INDEX ix_queue_deadline ON queue_tickets (check_in_deadline_at) WHERE status = 'BOOKED';
CREATE INDEX ix_queue_restore_window ON queue_tickets (skipped_at) WHERE status = 'SKIPPED';
CREATE INDEX ix_queue_retention ON queue_tickets (retention_due_at) WHERE retention_due_at IS NOT NULL;
CREATE INDEX ix_queue_phone_day ON queue_tickets (location_id, service_date, customer_phone_digest);
CREATE INDEX ix_queue_duration_sample ON queue_tickets (service_id, completed_at DESC) WHERE status = 'COMPLETED';

CREATE TABLE queue_calls (
    id                  uuid PRIMARY KEY,
    ticket_id           uuid NOT NULL REFERENCES queue_tickets (id),
    call_number         smallint NOT NULL CHECK (call_number BETWEEN 1 AND 5),
    call_cycle          smallint NOT NULL CHECK (call_cycle BETWEEN 0 AND 1),
    counter_id          uuid NOT NULL REFERENCES counters (id),
    counter_session_id  uuid NOT NULL REFERENCES counter_sessions (id),
    actor_id            uuid NOT NULL REFERENCES users (id),
    called_at           timestamptz NOT NULL,
    CONSTRAINT uq_queue_calls_number UNIQUE (ticket_id, call_number)
);
CREATE INDEX ix_queue_calls_counter ON queue_calls (counter_id, called_at);

CREATE TABLE queue_events (
    id               uuid PRIMARY KEY,
    ticket_id        uuid NOT NULL REFERENCES queue_tickets (id),
    event_type       text NOT NULL,
    previous_status  text,
    new_status       text NOT NULL,
    actor_type       text NOT NULL CHECK (actor_type IN ('customer', 'user', 'system')),
    actor_id         uuid REFERENCES users (id),
    reason           text,
    counter_id       uuid REFERENCES counters (id),
    request_id       uuid NOT NULL,
    occurred_at      timestamptz NOT NULL
);
CREATE INDEX ix_queue_events_ticket ON queue_events (ticket_id, occurred_at, id);
