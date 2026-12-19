-- Saved stock-screener filters: a named set of criteria per user (prices in thousand VND, change in percent,
-- volume in shares, value in VND).
CREATE TABLE screener_filters (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    criteria   JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, name)
);
