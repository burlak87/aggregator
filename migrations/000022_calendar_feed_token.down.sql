BEGIN;

DROP INDEX IF EXISTS users_calendar_feed_token_idx;
ALTER TABLE users DROP COLUMN IF EXISTS calendar_feed_token;

COMMIT;
