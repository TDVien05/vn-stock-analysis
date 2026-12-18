-- Watchlists: a user keeps several lists of symbols. Symbols that someone watches get realtime data.
CREATE TABLE watchlists (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A user cannot have two lists with the same name (case-insensitive).
CREATE UNIQUE INDEX watchlists_user_name_key ON watchlists (user_id, lower(name));

CREATE TABLE watchlist_items (
    watchlist_id UUID        NOT NULL REFERENCES watchlists (id) ON DELETE CASCADE,
    symbol       TEXT        NOT NULL,
    added_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (watchlist_id, symbol)
);

CREATE INDEX watchlist_items_symbol_idx ON watchlist_items (symbol);
