BEGIN;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS referral_code text;

UPDATE users
SET referral_code = lower(substr(replace(id::text, '-', ''), 1, 10))
WHERE referral_code IS NULL OR referral_code = '';

ALTER TABLE users
    ALTER COLUMN referral_code SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS users_referral_code_idx ON users (referral_code);

CREATE TABLE IF NOT EXISTS referrals (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    referrer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    referred_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code        text NOT NULL,
    status      text NOT NULL DEFAULT 'registered'
        CHECK (status IN ('registered', 'premium')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (referred_id)
);

CREATE INDEX IF NOT EXISTS referrals_referrer_idx ON referrals (referrer_id, created_at DESC);

COMMIT;
