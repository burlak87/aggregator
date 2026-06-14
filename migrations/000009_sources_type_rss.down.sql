BEGIN;

-- rss-источники несовместимы со старым ограничением — переводим в website.
UPDATE sources SET type = 'website' WHERE type = 'rss';
ALTER TABLE sources DROP CONSTRAINT sources_type_check;
ALTER TABLE sources ADD CONSTRAINT sources_type_check
    CHECK (type IN ('website', 'telegram'));

COMMIT;
