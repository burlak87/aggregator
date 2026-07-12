BEGIN;

CREATE TABLE IF NOT EXISTS saved_searches (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    label      text NOT NULL,
    url        text NOT NULL,
    query      jsonb NOT NULL DEFAULT '{}'::jsonb,
    email      boolean NOT NULL DEFAULT true,
    telegram   boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, url)
);

CREATE INDEX IF NOT EXISTS saved_searches_user_idx ON saved_searches (user_id, created_at DESC);

COMMIT;
