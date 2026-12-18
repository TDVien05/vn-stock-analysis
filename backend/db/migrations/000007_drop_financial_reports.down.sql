-- Recreates the empty tables of 000003; the dropped data does not come back.
-- Financial statements (BCTC): admins upload a PDF, a model reads it into a draft, an admin reviews and
-- approves it. Only approved statements are public.
CREATE TABLE financial_report_uploads (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    symbol        TEXT        NOT NULL,
    fiscal_year   INT         NOT NULL CHECK (fiscal_year BETWEEN 2000 AND 2100),
    period        TEXT        NOT NULL CHECK (period IN ('Q1', 'Q2', 'Q3', 'Q4', 'FY')),
    consolidated  BOOLEAN     NOT NULL,

    file_key      TEXT        NOT NULL,
    file_name     TEXT        NOT NULL,
    file_size     BIGINT      NOT NULL,

    status        TEXT        NOT NULL DEFAULT 'uploaded'
                  CHECK (status IN ('uploaded', 'extracting', 'pending_review', 'approved', 'failed')),
    error_code    TEXT,
    attempts      INT         NOT NULL DEFAULT 0,

    -- raw_json is what the model returned, untouched. data_json is the working copy in VND that the
    -- admin may edit and that is published on approval. Both are kept to measure the model's accuracy.
    raw_json      JSONB,
    data_json     JSONB,
    checks        JSONB,
    edited_at     TIMESTAMPTZ,

    model             TEXT,
    prompt_version    TEXT,
    pdf_engine        TEXT,
    prompt_tokens     INT,
    completion_tokens INT,
    cost_usd          DOUBLE PRECISION,

    uploaded_by   UUID        NOT NULL REFERENCES users (id),
    reviewed_by   UUID        REFERENCES users (id),
    reviewed_at   TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX financial_report_uploads_symbol_idx ON financial_report_uploads (symbol, created_at DESC);
CREATE INDEX financial_report_uploads_created_idx ON financial_report_uploads (created_at DESC);

-- Approved statements. Consolidated and separate reports of the same period are different rows.
CREATE TABLE financial_statements (
    symbol       TEXT        NOT NULL,
    fiscal_year  INT         NOT NULL,
    period       TEXT        NOT NULL CHECK (period IN ('Q1', 'Q2', 'Q3', 'Q4', 'FY')),
    consolidated BOOLEAN     NOT NULL,
    period_end   DATE,
    data         JSONB       NOT NULL,
    upload_id    UUID        NOT NULL REFERENCES financial_report_uploads (id),
    approved_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (symbol, fiscal_year, period, consolidated)
);
