CREATE TABLE IF NOT EXISTS links
(
    id           BIGSERIAL PRIMARY KEY,
    original_url TEXT      NOT NULL,
    short_code   VARCHAR(10) NOT NULL UNIQUE,
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_short_code ON links (short_code);