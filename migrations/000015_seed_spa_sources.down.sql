BEGIN;

DELETE FROM sources WHERE name IN ('arc.dev', 'remote.co');

COMMIT;
