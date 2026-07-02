CREATE TABLE campaigns (
    id           BIGSERIAL PRIMARY KEY,
    product      TEXT NOT NULL,
    title        TEXT NOT NULL,
    segment_json JSONB NOT NULL,
    channels     TEXT[] NOT NULL,
    priority     TEXT NOT NULL DEFAULT 'normal',
    status       TEXT NOT NULL DEFAULT 'pending',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
