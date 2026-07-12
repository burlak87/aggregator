BEGIN;

-- Приватный iCalendar feed для подписки в Google Calendar без хранения
-- Google OAuth-токенов на нашей стороне.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS calendar_feed_token text;

CREATE UNIQUE INDEX IF NOT EXISTS users_calendar_feed_token_idx
    ON users (calendar_feed_token)
    WHERE calendar_feed_token IS NOT NULL;

COMMIT;
