CREATE TABLE users (
    id           BIGSERIAL PRIMARY KEY,
    email        TEXT UNIQUE,
    auth_hash    TEXT,
    country      TEXT NOT NULL DEFAULT '',
    locale       TEXT NOT NULL DEFAULT '',
    app_version  TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_active_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE devices (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id),
    channel    TEXT NOT NULL,
    token      TEXT NOT NULL DEFAULT '',
    platform   TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE subscriptions (
    user_id       BIGINT NOT NULL REFERENCES users(id),
    product       TEXT NOT NULL,
    subscribed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, product)
);

CREATE TABLE preferences (
    user_id           BIGINT PRIMARY KEY REFERENCES users(id),
    quiet_hours_start INT,
    quiet_hours_end   INT,
    timezone          TEXT NOT NULL DEFAULT 'Australia/Sydney',
    channel_prefs     JSONB NOT NULL DEFAULT '{}'::jsonb,
    frequency_cap     INT NOT NULL DEFAULT 0
);

CREATE TABLE outbox (
    id           BIGSERIAL PRIMARY KEY,
    aggregate_id BIGINT NOT NULL,
    event_type   TEXT NOT NULL,
    payload      JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);
