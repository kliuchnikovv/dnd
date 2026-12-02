CREATE TABLE IF NOT EXISTS characters (
    id          TEXT PRIMARY KEY,
    user_id     TEXT REFERENCES users(id),
    ruleset     TEXT NOT NULL DEFAULT '',
    sheet       JSONB NOT NULL DEFAULT '{}',
    harm        INT  NOT NULL DEFAULT 0,
    grit        INT  NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
