BEGIN;

CREATE TABLE IF NOT EXISTS user_achievements (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code        text NOT NULL,
    title       text NOT NULL,
    description text NOT NULL DEFAULT '',
    points      integer NOT NULL DEFAULT 0,
    unlocked_at timestamptz,
    progress    integer NOT NULL DEFAULT 0,
    target      integer NOT NULL DEFAULT 1,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, code)
);

CREATE INDEX IF NOT EXISTS user_achievements_unlocked_idx
    ON user_achievements (user_id, unlocked_at)
    WHERE unlocked_at IS NOT NULL;

COMMIT;
