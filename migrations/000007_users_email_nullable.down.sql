BEGIN;

-- Откат: проставляем плейсхолдер для NULL email, затем возвращаем NOT NULL.
UPDATE users SET email = 'unknown+' || id::text || '@placeholder.local' WHERE email IS NULL;
ALTER TABLE users ALTER COLUMN email SET NOT NULL;

COMMIT;
