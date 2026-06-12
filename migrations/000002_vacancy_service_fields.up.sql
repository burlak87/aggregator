BEGIN;

-- Служебные поля ранжирования и shadow-фильтрации (использовались в Cassandra-схеме,
-- переносятся в PostgreSQL в рамках миграции хранилища)
ALTER TABLE vacancies
    ADD COLUMN match_score   integer NOT NULL DEFAULT 0,
    ADD COLUMN rank          integer NOT NULL DEFAULT 0,
    ADD COLUMN shadow_reason text    NOT NULL DEFAULT '',
    ADD COLUMN metadata      jsonb   NOT NULL DEFAULT '{}'::jsonb;

COMMIT;
