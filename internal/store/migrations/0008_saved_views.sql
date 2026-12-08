CREATE TABLE IF NOT EXISTS saved_views (
    id         bigserial PRIMARY KEY,
    username   text NOT NULL,
    name       text NOT NULL,
    path       text NOT NULL,
    params     text NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS saved_views_user_idx ON saved_views (username, created_at DESC);
