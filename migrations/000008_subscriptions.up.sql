BEGIN;

CREATE TABLE subscriptions (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    plan       text NOT NULL DEFAULT 'free' CHECK (plan IN ('free', 'premium')),
    started_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    payment_id text NOT NULL DEFAULT ''
);

-- Новый пользователь автоматически получает Free-план.
CREATE OR REPLACE FUNCTION create_free_subscription() RETURNS trigger AS $$
BEGIN
    INSERT INTO subscriptions (user_id, plan) VALUES (NEW.id, 'free')
    ON CONFLICT (user_id) DO NOTHING;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_create_free_subscription
    AFTER INSERT ON users
    FOR EACH ROW EXECUTE FUNCTION create_free_subscription();

-- Бэкфилл для уже существующих пользователей.
INSERT INTO subscriptions (user_id, plan)
SELECT id, 'free' FROM users
ON CONFLICT (user_id) DO NOTHING;

COMMIT;
