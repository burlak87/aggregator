BEGIN;

-- RSS-источники вакансий (TASK-055). Воркер обрабатывает type='rss' через FetchRSS.
-- Ленты проверены вживую 2026-06-29. RemoteOK/GolangCafe требуют ротации User-Agent.
INSERT INTO sources (name, url, type, market, is_active) VALUES
    ('weworkremotely.com', 'https://weworkremotely.com/categories/remote-back-end-programming-jobs.rss', 'rss', 'global', true),
    ('jobspresso.co',      'https://jobspresso.co/?feed=job_feed',                                       'rss', 'global', true),
    ('remoteok.com',       'https://remoteok.com/remote-golang-jobs.rss',                                'rss', 'global', true),
    -- golang.cafe стабильно отдаёт 429 (агрессивный rate-limit) — заведён, но выключен до подтверждения рабочего URL/доступа
    ('golang.cafe',        'https://golang.cafe/golang-developer-jobs.rss',                              'rss', 'global', false)
ON CONFLICT (name) DO UPDATE
    SET url = EXCLUDED.url, type = EXCLUDED.type, market = EXCLUDED.market;

COMMIT;
