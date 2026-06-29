BEGIN;

-- HTML-источники с CSS-конфигом в parser.CardSources (TASK-049 / TASK-056).
-- Воркер парсит их через cardConfigByName по совпадению sources.name.
-- Селекторы выведены из docs/samples и проверены в card_samples_test.go.
INSERT INTO sources (name, url, type, market, is_active) VALUES
    ('superjob.ru',    'https://russia.superjob.ru', 'website', 'cis', true),
    ('rabota.ru',      'https://www.rabota.ru',      'website', 'cis', true),
    ('zarplata.ru',    'https://www.zarplata.ru',    'website', 'cis', true),
    ('rabota.by',      'https://rabota.by',          'website', 'cis', true),
    ('work.ua',        'https://www.work.ua',        'website', 'cis', true),
    ('praca.by',       'https://praca.by',           'website', 'cis', true),
    ('jobs.devby.io',  'https://jobs.devby.io',      'website', 'cis', true),
    -- olx.ua по запросу golang отдаёт объявления маркетплейса (книги), а не вакансии —
    -- селекторы валидны, но источник выключен до уточнения раздела работы
    ('olx.ua',         'https://www.olx.ua',         'website', 'cis', false)
ON CONFLICT (name) DO UPDATE
    SET url = EXCLUDED.url, type = EXCLUDED.type, market = EXCLUDED.market;

COMMIT;
