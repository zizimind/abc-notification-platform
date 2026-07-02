-- Idempotent push subscription registration: one row per (user, subscription).
CREATE UNIQUE INDEX IF NOT EXISTS devices_push_uniq
    ON devices (user_id, token) WHERE channel = 'push';
