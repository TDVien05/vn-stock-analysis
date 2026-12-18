-- Trading journal: trades the user types in. Private: every query filters by user_id.
-- Money is in VND (not thousands), quantity in shares. Cash flows of dividends and splits are not modelled.
CREATE TABLE journal_trades (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    symbol      TEXT        NOT NULL,
    side        TEXT        NOT NULL CHECK (side IN ('buy', 'sell')),
    trade_date  DATE        NOT NULL,
    price       BIGINT      NOT NULL CHECK (price >= 0),
    quantity    BIGINT      NOT NULL CHECK (quantity > 0),
    fee         BIGINT      NOT NULL DEFAULT 0 CHECK (fee >= 0),
    tax         BIGINT      NOT NULL DEFAULT 0 CHECK (tax >= 0),
    reason      TEXT        NOT NULL DEFAULT '',
    take_profit BIGINT,
    stop_loss   BIGINT,
    emotion     TEXT        NOT NULL DEFAULT '',
    tags        TEXT[]      NOT NULL DEFAULT '{}',
    review      TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX journal_trades_user_idx ON journal_trades (user_id, trade_date, created_at);

CREATE TABLE journal_images (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    trade_id     UUID        NOT NULL REFERENCES journal_trades (id) ON DELETE CASCADE,
    object_key   TEXT        NOT NULL,
    content_type TEXT        NOT NULL,
    size_bytes   BIGINT      NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX journal_images_trade_idx ON journal_images (trade_id);
