BEGIN;

DROP TABLE IF EXISTS referrals;
DROP INDEX IF EXISTS users_referral_code_idx;
ALTER TABLE users DROP COLUMN IF EXISTS referral_code;

COMMIT;
