-- Price, volume and news alerts, and the in-app notifications they produce. Prices are in thousand VND
-- like the market cache; for volume_spike, threshold is a multiplier of the 20-day average volume.
CREATE TABLE alerts (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    symbol            TEXT             NOT NULL,
    kind              TEXT             NOT NULL CHECK (kind IN ('price_above', 'price_below', 'volume_spike', 'news')),
    threshold         DOUBLE PRECISION NOT NULL DEFAULT 0,
    email             BOOLEAN          NOT NULL DEFAULT false,
    locale            TEXT             NOT NULL DEFAULT 'vi' CHECK (locale IN ('vi', 'en')),
    active            BOOLEAN          NOT NULL DEFAULT true,
    armed_at          TIMESTAMPTZ      NOT NULL DEFAULT now(),
    last_triggered_at TIMESTAMPTZ,
    created_at        TIMESTAMPTZ      NOT NULL DEFAULT now(),
    UNIQUE (user_id, symbol, kind, threshold)
);
CREATE INDEX alerts_user_idx ON alerts (user_id);
CREATE INDEX alerts_active_idx ON alerts (kind, symbol) WHERE active;

CREATE TABLE notifications (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    alert_id    UUID             REFERENCES alerts (id) ON DELETE SET NULL,
    kind        TEXT             NOT NULL,
    symbol      TEXT             NOT NULL,
    ref         TEXT             NOT NULL, -- dedupe key: fire time, trade day or article URL
    threshold   DOUBLE PRECISION NOT NULL DEFAULT 0,
    value       DOUBLE PRECISION NOT NULL DEFAULT 0, -- price, or volume ratio; 0 for news
    title       TEXT             NOT NULL DEFAULT '',
    url         TEXT             NOT NULL DEFAULT '',
    locale      TEXT             NOT NULL DEFAULT 'vi',
    email_state TEXT             NOT NULL DEFAULT 'none' CHECK (email_state IN ('none', 'pending', 'sending', 'sent', 'failed')),
    email_tries INT              NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT now(),
    read_at     TIMESTAMPTZ,
    UNIQUE (alert_id, ref)
);
CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC);
CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;
CREATE INDEX notifications_email_idx ON notifications (created_at) WHERE email_state = 'pending';
