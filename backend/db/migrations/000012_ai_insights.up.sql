-- AI analyses kept for their user (max 50 each, newest kept) with a picture of the chart at that moment.
-- Private: every query filters by user_id. The picture lives in MinIO (chart_key); chart_* stay NULL until it is uploaded.
CREATE TABLE ai_insights (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    symbol             TEXT        NOT NULL,
    style              TEXT        NOT NULL,
    margin             BOOLEAN     NOT NULL,
    locale             TEXT        NOT NULL,
    text               TEXT        NOT NULL,
    model              TEXT        NOT NULL,
    prompt_version     TEXT        NOT NULL,
    sections           TEXT[]      NOT NULL DEFAULT '{}',
    verdict            TEXT        NOT NULL DEFAULT '',
    dropped            INT         NOT NULL DEFAULT 0,
    data_state         TEXT        NOT NULL,
    data_session_date  TEXT        NOT NULL DEFAULT '',
    technical          JSONB       NOT NULL,
    generated_at       TIMESTAMPTZ NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    chart_key          TEXT,
    chart_type         TEXT,
    chart_captured_at  TIMESTAMPTZ,
    -- A cached reading served again to the same user is the same row.
    UNIQUE (user_id, symbol, style, margin, locale, generated_at)
);

CREATE INDEX ai_insights_user_idx ON ai_insights (user_id, created_at DESC, id DESC);
