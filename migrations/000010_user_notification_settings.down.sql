BEGIN;

ALTER TABLE users DROP COLUMN IF EXISTS notification_settings;

COMMIT;
