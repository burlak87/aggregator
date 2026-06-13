BEGIN;

DROP INDEX IF EXISTS vacancies_fingerprint_idx;
DROP TRIGGER IF EXISTS vacancies_set_fingerprint ON vacancies;
DROP FUNCTION IF EXISTS set_vacancy_fingerprint();
ALTER TABLE vacancies DROP COLUMN IF EXISTS fingerprint;

COMMIT;
