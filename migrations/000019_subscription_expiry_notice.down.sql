BEGIN;

ALTER TABLE subscriptions DROP COLUMN IF EXISTS expiry_notified_at;

COMMIT;
