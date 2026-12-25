-- Organization, locations, RBAC, internal users, and revocable sessions.
-- Rollback: safe only before the first login; see the paired down migration.

CREATE TABLE organizations (
    id          uuid PRIMARY KEY,
    name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    status      text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE locations (
    id                           uuid PRIMARY KEY,
    organization_id              uuid NOT NULL REFERENCES organizations (id),
    code                         text NOT NULL CONSTRAINT uq_locations_code UNIQUE CHECK (code ~ '^[A-Z0-9]{2,12}$'),
    name                         text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    address                      text NOT NULL DEFAULT '' CHECK (char_length(address) <= 300),
    timezone                     text NOT NULL,
    contact                      text NOT NULL DEFAULT '' CHECK (char_length(contact) <= 120),
    arrival_instructions         text NOT NULL DEFAULT '' CHECK (char_length(arrival_instructions) <= 500),
    allow_multi_service_tickets  boolean NOT NULL DEFAULT false,
    display_recent_limit         smallint NOT NULL DEFAULT 6 CHECK (display_recent_limit BETWEEN 1 AND 20),
    status                       text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at                   timestamptz NOT NULL DEFAULT now(),
    updated_at                   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE permissions (
    code         text PRIMARY KEY,
    description  text NOT NULL
);

CREATE TABLE roles (
    id            uuid PRIMARY KEY,
    code          text NOT NULL CONSTRAINT uq_roles_code UNIQUE,
    name          text NOT NULL,
    global_scope  boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE role_permissions (
    role_id     uuid NOT NULL REFERENCES roles (id),
    permission  text NOT NULL REFERENCES permissions (code),
    PRIMARY KEY (role_id, permission)
);

CREATE TABLE users (
    id               uuid PRIMARY KEY,
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    role_id          uuid NOT NULL REFERENCES roles (id),
    name             text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    login            text NOT NULL CHECK (login = lower(login) AND char_length(login) BETWEEN 3 AND 120),
    password_hash    text NOT NULL,
    status           text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    last_login_at    timestamptz,
    deactivated_at   timestamptz,
    anonymized_at    timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_users_login UNIQUE (organization_id, login)
);

CREATE TABLE user_locations (
    user_id      uuid NOT NULL REFERENCES users (id),
    location_id  uuid NOT NULL REFERENCES locations (id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, location_id)
);
CREATE INDEX ix_user_locations_location ON user_locations (location_id);

CREATE TABLE auth_session_families (
    id                   uuid PRIMARY KEY,
    user_id              uuid NOT NULL REFERENCES users (id),
    created_at           timestamptz NOT NULL,
    absolute_expires_at  timestamptz NOT NULL,
    revoked_at           timestamptz,
    revoke_reason        text,
    CHECK (absolute_expires_at > created_at)
);
CREATE INDEX ix_auth_families_active ON auth_session_families (user_id) WHERE revoked_at IS NULL;
CREATE INDEX ix_auth_families_expiry ON auth_session_families (absolute_expires_at);

-- Only keyed digests are stored; raw credentials exist solely in the cookie.
CREATE TABLE auth_credentials (
    id           uuid PRIMARY KEY,
    family_id    uuid NOT NULL REFERENCES auth_session_families (id) ON DELETE CASCADE,
    kind         text NOT NULL CHECK (kind IN ('ACCESS', 'REFRESH')),
    digest       bytea NOT NULL CONSTRAINT uq_auth_credentials_digest UNIQUE,
    issued_at    timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL,
    consumed_at  timestamptz
);
CREATE INDEX ix_auth_credentials_family ON auth_credentials (family_id);
