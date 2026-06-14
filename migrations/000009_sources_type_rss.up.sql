BEGIN;

ALTER TABLE sources DROP CONSTRAINT sources_type_check;
ALTER TABLE sources ADD CONSTRAINT sources_type_check
    CHECK (type IN ('website', 'telegram', 'rss'));

COMMIT;
