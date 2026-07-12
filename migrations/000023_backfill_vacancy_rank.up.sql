BEGIN;

-- Backfill продуктового рейтинга вакансий в БД. Новые вакансии получают тот
-- же рейтинг в repository.CalculateVacancyRank перед INSERT.
UPDATE vacancies
SET rank = LEAST(100, GREATEST(0,
    20
    + CASE
        WHEN GREATEST(COALESCE(salary_min, 0), COALESCE(salary_max, 0)) >= 300000 THEN 25
        WHEN GREATEST(COALESCE(salary_min, 0), COALESCE(salary_max, 0)) >= 200000 THEN 20
        WHEN GREATEST(COALESCE(salary_min, 0), COALESCE(salary_max, 0)) >= 100000 THEN 15
        WHEN GREATEST(COALESCE(salary_min, 0), COALESCE(salary_max, 0)) > 0 THEN 10
        ELSE 0
      END
    + CASE WHEN NULLIF(BTRIM(company), '') IS NOT NULL THEN 10 ELSE 0 END
    + CASE
        WHEN LENGTH(BTRIM(COALESCE(description, '') || ' ' || COALESCE(requirements, ''))) >= 1000 THEN 20
        WHEN LENGTH(BTRIM(COALESCE(description, '') || ' ' || COALESCE(requirements, ''))) >= 300 THEN 10
        ELSE 0
      END
    + CASE
        WHEN CARDINALITY(skills) >= 5 THEN 15
        WHEN CARDINALITY(skills) > 0 THEN 8
        ELSE 0
      END
    + CASE work_format
        WHEN 'remote' THEN 10
        WHEN 'hybrid' THEN 6
        WHEN 'office' THEN 3
        ELSE 0
      END
    + CASE WHEN relocation THEN 5 ELSE 0 END
    + CASE
        WHEN COALESCE(published_at, created_at) >= now() - interval '7 days' THEN 10
        WHEN COALESCE(published_at, created_at) >= now() - interval '30 days' THEN 5
        ELSE 0
      END
    - CASE WHEN is_shadow THEN 30 ELSE 0 END
));

COMMIT;
