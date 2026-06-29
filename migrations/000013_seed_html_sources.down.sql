BEGIN;

DELETE FROM sources WHERE name IN (
    'superjob.ru',
    'rabota.ru',
    'zarplata.ru',
    'rabota.by',
    'work.ua',
    'praca.by',
    'jobs.devby.io',
    'olx.ua'
);

COMMIT;
