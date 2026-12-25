-- Services, schedules, date exceptions, counters, and counter sessions.

CREATE TABLE services (
    id                             uuid PRIMARY KEY,
    location_id                    uuid NOT NULL REFERENCES locations (id),
    code                           text NOT NULL CHECK (code ~ '^[A-Z0-9]{2,12}$'),
    prefix                         text NOT NULL CHECK (prefix ~ '^[A-Z][A-Z0-9]{0,3}$'),
    name                           text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    description                    text NOT NULL DEFAULT '' CHECK (char_length(description) <= 300),
    requirements                   text NOT NULL DEFAULT '' CHECK (char_length(requirements) <= 500),
    expected_duration_minutes      integer NOT NULL CHECK (expected_duration_minutes BETWEEN 1 AND 480),
    daily_capacity                 integer NOT NULL CHECK (daily_capacity BETWEEN 1 AND 100000),
    booking_horizon_days           integer NOT NULL DEFAULT 7 CHECK (booking_horizon_days BETWEEN 0 AND 30),
    registration_cutoff_minutes    integer NOT NULL DEFAULT 30 CHECK (registration_cutoff_minutes BETWEEN 0 AND 240),
    check_in_opens_before_minutes  integer NOT NULL DEFAULT 60 CHECK (check_in_opens_before_minutes BETWEEN 0 AND 1440),
    arrival_tolerance_minutes      integer NOT NULL DEFAULT 15 CHECK (arrival_tolerance_minutes BETWEEN 0 AND 1440),
    fields                         jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(fields) = 'array'),
    status                         text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at                     timestamptz NOT NULL DEFAULT now(),
    updated_at                     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_services_code UNIQUE (location_id, code),
    CONSTRAINT uq_services_prefix UNIQUE (location_id, prefix),
    CONSTRAINT uq_services_scope UNIQUE (id, location_id)
);

-- weekday follows ISO 8601: 1 = Monday ... 7 = Sunday, in location local time.
CREATE TABLE service_schedules (
    id                 uuid PRIMARY KEY,
    service_id         uuid NOT NULL REFERENCES services (id),
    weekday            smallint NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    start_time         time NOT NULL,
    end_time           time NOT NULL,
    capacity_override  integer CHECK (capacity_override BETWEEN 1 AND 100000),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_service_schedules_day UNIQUE (service_id, weekday),
    CHECK (end_time > start_time)
);

-- Date exceptions. A NULL service applies to the whole location.
CREATE TABLE holidays (
    id                 uuid PRIMARY KEY,
    location_id        uuid NOT NULL REFERENCES locations (id),
    service_id         uuid,
    service_date       date NOT NULL,
    kind               text NOT NULL CHECK (kind IN ('CLOSED', 'REGISTRATION_CLOSED', 'OVERRIDE')),
    start_time         time,
    end_time           time,
    capacity_override  integer CHECK (capacity_override BETWEEN 1 AND 100000),
    public_note        text NOT NULL DEFAULT '' CHECK (char_length(public_note) <= 120),
    status             text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_by         uuid NOT NULL REFERENCES users (id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (service_id, location_id) REFERENCES services (id, location_id),
    CHECK ((start_time IS NULL) = (end_time IS NULL) AND (end_time IS NULL OR end_time > start_time)),
    CHECK (kind = 'OVERRIDE' OR (start_time IS NULL AND capacity_override IS NULL)),
    CHECK (kind <> 'OVERRIDE' OR start_time IS NOT NULL OR capacity_override IS NOT NULL)
);
CREATE UNIQUE INDEX uq_holidays_scope ON holidays (location_id, service_id, service_date) NULLS NOT DISTINCT WHERE status = 'ACTIVE';

CREATE TABLE counters (
    id           uuid PRIMARY KEY,
    location_id  uuid NOT NULL REFERENCES locations (id),
    number       integer NOT NULL CHECK (number BETWEEN 1 AND 999),
    name         text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    status       text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_counters_number UNIQUE (location_id, number),
    CONSTRAINT uq_counters_scope UNIQUE (id, location_id)
);

-- Composite keys make a cross-location association impossible.
CREATE TABLE counter_services (
    counter_id   uuid NOT NULL,
    service_id   uuid NOT NULL,
    location_id  uuid NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (counter_id, service_id),
    FOREIGN KEY (counter_id, location_id) REFERENCES counters (id, location_id),
    FOREIGN KEY (service_id, location_id) REFERENCES services (id, location_id)
);
CREATE INDEX ix_counter_services_service ON counter_services (service_id);

CREATE TABLE counter_sessions (
    id           uuid PRIMARY KEY,
    counter_id   uuid NOT NULL,
    location_id  uuid NOT NULL,
    officer_id   uuid NOT NULL REFERENCES users (id),
    service_id   uuid, -- NULL serves every service the counter supports
    status       text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'CLOSED')),
    opened_at    timestamptz NOT NULL,
    closed_at    timestamptz,
    FOREIGN KEY (counter_id, location_id) REFERENCES counters (id, location_id),
    -- Counter support is checked while the counter row is locked. A foreign key
    -- to counter_services would block later association changes for history.
    FOREIGN KEY (service_id, location_id) REFERENCES services (id, location_id),
    CHECK ((status = 'CLOSED') = (closed_at IS NOT NULL)),
    CHECK (closed_at IS NULL OR closed_at >= opened_at)
);
CREATE UNIQUE INDEX uq_active_counter_session ON counter_sessions (counter_id) WHERE status = 'ACTIVE';
CREATE UNIQUE INDEX uq_active_officer_session ON counter_sessions (officer_id) WHERE status = 'ACTIVE';
CREATE INDEX ix_counter_sessions_location ON counter_sessions (location_id, opened_at);
