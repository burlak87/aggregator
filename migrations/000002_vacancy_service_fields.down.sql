BEGIN;

ALTER TABLE vacancies
    DROP COLUMN IF EXISTS match_score,
    DROP COLUMN IF EXISTS rank,
    DROP COLUMN IF EXISTS shadow_reason,
    DROP COLUMN IF EXISTS metadata;

COMMIT;
