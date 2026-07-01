BEGIN;

DELETE FROM sources WHERE name IN ('gorodrabot.kz', 'belmeta.com', 'enbek.kz');

COMMIT;
