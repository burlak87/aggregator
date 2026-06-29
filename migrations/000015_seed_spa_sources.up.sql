BEGIN;

-- SPA-источники (Next.js, парсинг из __NEXT_DATA__) — parser.NextDataSources.
-- Воркер обрабатывает их через NextDataByName.
INSERT INTO sources (name, url, type, market, is_active) VALUES
    ('arc.dev',   'https://arc.dev',   'website', 'global', true),
    ('remote.co', 'https://remote.co', 'website', 'global', true)
ON CONFLICT (name) DO UPDATE
    SET url = EXCLUDED.url, type = EXCLUDED.type, market = EXCLUDED.market;

COMMIT;
