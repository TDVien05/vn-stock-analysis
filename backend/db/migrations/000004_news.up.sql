-- News: articles about a symbol found by a web search (TinySearch), and AI summaries of them.
-- content is the page text read with TinyFetch. It is the summary's input (later also RAG) and is
-- never returned by the API: the page belongs to its publisher, the site shows the snippet and a link.
CREATE TABLE news_articles (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    symbol              TEXT        NOT NULL,
    url                 TEXT        NOT NULL,
    title               TEXT        NOT NULL,
    snippet             TEXT        NOT NULL DEFAULT '',
    source              TEXT        NOT NULL DEFAULT '',
    published_at        TIMESTAMPTZ,
    date_text           TEXT        NOT NULL DEFAULT '',
    content             TEXT,
    content_fetched_at  TIMESTAMPTZ,
    first_seen_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (symbol, url)
);

CREATE INDEX news_articles_symbol_idx ON news_articles (symbol, published_at DESC NULLS LAST);

-- Every generated summary, with what it cost.
CREATE TABLE news_summaries (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    symbol            TEXT        NOT NULL,
    locale            TEXT        NOT NULL CHECK (locale IN ('vi', 'en')),
    summary           TEXT        NOT NULL,
    article_urls      TEXT[]      NOT NULL,
    model             TEXT        NOT NULL,
    prompt_version    TEXT        NOT NULL,
    prompt_tokens     INT         NOT NULL DEFAULT 0,
    completion_tokens INT         NOT NULL DEFAULT 0,
    cost_usd          DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX news_summaries_symbol_idx ON news_summaries (symbol, created_at DESC);
