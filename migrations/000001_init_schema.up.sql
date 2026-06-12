BEGIN;

CREATE TABLE users (
    id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email                   text NOT NULL UNIQUE,
    name                    text NOT NULL DEFAULT '',
    avatar                  text NOT NULL DEFAULT '',
    -- хэш пароля для auth_provider = email (bcrypt), NULL для OAuth-аккаунтов
    password_hash           text,
    auth_provider           text NOT NULL DEFAULT 'email'
        CHECK (auth_provider IN ('email', 'google', 'github', 'telegram')),
    telegram_id             bigint UNIQUE,
    subscription_plan       text NOT NULL DEFAULT 'free'
        CHECK (subscription_plan IN ('free', 'premium')),
    subscription_expires_at timestamptz,
    market_preference       text NOT NULL DEFAULT 'cis'
        CHECK (market_preference IN ('cis', 'global')),
    notification_settings   jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sources (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name           text NOT NULL UNIQUE,
    url            text NOT NULL,
    type           text NOT NULL DEFAULT 'website'
        CHECK (type IN ('website', 'telegram')),
    market         text NOT NULL DEFAULT 'cis'
        CHECK (market IN ('cis', 'global')),
    is_active      boolean NOT NULL DEFAULT true,
    last_parsed_at timestamptz
);

CREATE TABLE vacancies (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id  text NOT NULL DEFAULT '',
    source_id    uuid NOT NULL REFERENCES sources (id) ON DELETE CASCADE,
    title        text NOT NULL,
    company      text NOT NULL DEFAULT '',
    location     text NOT NULL DEFAULT '',
    salary_min   integer,
    salary_max   integer,
    currency     text NOT NULL DEFAULT '',
    description  text NOT NULL DEFAULT '',
    requirements text NOT NULL DEFAULT '',
    skills       text[] NOT NULL DEFAULT '{}',
    work_format  text
        CHECK (work_format IS NULL OR work_format IN ('remote', 'office', 'hybrid')),
    level        text
        CHECK (level IS NULL OR level IN ('junior', 'middle', 'senior', 'lead')),
    url          text NOT NULL,
    market       text NOT NULL DEFAULT 'cis'
        CHECK (market IN ('cis', 'global')),
    is_shadow    boolean NOT NULL DEFAULT false,
    published_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX vacancies_url_idx ON vacancies (url);
CREATE INDEX vacancies_source_id_idx ON vacancies (source_id);
CREATE INDEX vacancies_market_idx ON vacancies (market);
CREATE INDEX vacancies_published_at_idx ON vacancies (published_at DESC);

COMMIT;
