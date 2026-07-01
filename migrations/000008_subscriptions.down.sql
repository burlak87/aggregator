BEGIN;

DROP TRIGGER IF EXISTS users_create_free_subscription ON users;
DROP FUNCTION IF EXISTS create_free_subscription();
DROP TABLE IF EXISTS subscriptions;

COMMIT;
