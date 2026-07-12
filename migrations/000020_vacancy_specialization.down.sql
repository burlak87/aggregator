BEGIN;

DROP INDEX IF EXISTS vacancies_specialization_idx;
DROP INDEX IF EXISTS vacancies_industry_idx;

ALTER TABLE vacancies
    DROP COLUMN IF EXISTS specialization,
    DROP COLUMN IF EXISTS industry,
    DROP COLUMN IF EXISTS relocation;

COMMIT;
