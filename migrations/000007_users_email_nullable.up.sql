BEGIN;

-- OAuth/Telegram-аккаунты могут не иметь email. UNIQUE-индекс допускает
-- несколько NULL, поэтому уникальность для email-аккаунтов сохраняется.
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;

COMMIT;
