BEGIN;

DELETE FROM sources WHERE name IN (
    'weworkremotely.com',
    'jobspresso.co',
    'remoteok.com',
    'golang.cafe'
);

COMMIT;
