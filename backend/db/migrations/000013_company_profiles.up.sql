-- Company profiles an admin imports from CSV: market-wide, readable by everyone. Market cap is not stored;
-- it is shares_outstanding x latest price (thousand VND) x 1000, computed in code.
CREATE TABLE company_profiles (
    symbol             TEXT PRIMARY KEY,
    sector             TEXT,
    shares_outstanding BIGINT CHECK (shares_outstanding > 0),
    leaders            JSONB       NOT NULL DEFAULT '[]',
    shareholders       JSONB       NOT NULL DEFAULT '[]',
    imported_by        UUID REFERENCES users (id) ON DELETE SET NULL,
    imported_at        TIMESTAMPTZ NOT NULL
);
