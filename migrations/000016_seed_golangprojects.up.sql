BEGIN;

-- golangprojects.com (TASK-056) — CSS-парсер в parser.CardSources,
-- проверен в card_samples_test.go (40 вакансий из образца).
INSERT INTO sources (name, url, type, market, is_active) VALUES
    ('golangprojects.com', 'https://www.golangprojects.com', 'website', 'global', true)
ON CONFLICT (name) DO UPDATE
    SET url = EXCLUDED.url, type = EXCLUDED.type, market = EXCLUDED.market;

COMMIT;
