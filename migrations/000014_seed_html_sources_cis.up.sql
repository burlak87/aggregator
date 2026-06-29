BEGIN;

-- Доп. СНГ HTML-источники (TASK-056), селекторы в parser.CardSources,
-- проверены в card_samples_test.go на образцах docs/samples.
INSERT INTO sources (name, url, type, market, is_active) VALUES
    ('gorodrabot.kz', 'https://gorodrabot.kz', 'website', 'cis', true),
    ('belmeta.com',   'https://belmeta.com',   'website', 'cis', true),
    ('enbek.kz',      'https://enbek.kz',      'website', 'cis', true)
ON CONFLICT (name) DO UPDATE
    SET url = EXCLUDED.url, type = EXCLUDED.type, market = EXCLUDED.market;

COMMIT;
