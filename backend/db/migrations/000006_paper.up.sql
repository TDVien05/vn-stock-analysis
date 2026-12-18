-- Virtual trading with play money. Nothing here is a real order or real money.
CREATE TABLE paper_accounts (
    user_id      UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    initial_cash BIGINT      NOT NULL CHECK (initial_cash > 0),
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per filled virtual order. Cash and holdings are computed from these.
CREATE TABLE paper_fills (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES paper_accounts (user_id) ON DELETE CASCADE,
    symbol      TEXT        NOT NULL,
    side        TEXT        NOT NULL CHECK (side IN ('buy', 'sell')),
    quantity    BIGINT      NOT NULL CHECK (quantity > 0),
    price       BIGINT      NOT NULL CHECK (price > 0),
    fee         BIGINT      NOT NULL CHECK (fee >= 0),
    tax         BIGINT      NOT NULL CHECK (tax >= 0),
    filled_at   TIMESTAMPTZ NOT NULL,
    sellable_at TIMESTAMPTZ
);
CREATE INDEX paper_fills_user_idx ON paper_fills (user_id, filled_at);
