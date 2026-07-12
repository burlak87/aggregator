BEGIN;

DROP INDEX IF EXISTS applications_auto_daily_idx;
ALTER TABLE applications DROP COLUMN IF EXISTS auto;
DROP TABLE IF EXISTS auto_apply_settings;

COMMIT;
