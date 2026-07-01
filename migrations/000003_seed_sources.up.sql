BEGIN;

INSERT INTO sources (name, url, type, market, is_active) VALUES
    ('hh.ru',           'https://hh.ru',           'website', 'cis', true),
    ('career.habr.com', 'https://career.habr.com', 'website', 'cis', true),
    ('getmatch.ru',     'https://getmatch.ru',     'website', 'cis', true),
    ('geekjob.ru',      'https://geekjob.ru',      'website', 'cis', true)
ON CONFLICT (name) DO UPDATE
    SET url = EXCLUDED.url, type = EXCLUDED.type, market = EXCLUDED.market;

COMMIT;
