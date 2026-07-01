BEGIN;

DELETE FROM sources
WHERE name IN ('hh.ru', 'career.habr.com', 'getmatch.ru', 'geekjob.ru');

COMMIT;
