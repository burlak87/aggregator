BEGIN;

-- Настройки автооткликов (Premium): фильтры кандидатов, дневной лимит
-- (жёсткий потолок 200/день) и анкета для автозаполнения.
CREATE TABLE auto_apply_settings (
    user_id        uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    enabled        boolean NOT NULL DEFAULT false,
    daily_limit    integer NOT NULL DEFAULT 50 CHECK (daily_limit > 0 AND daily_limit <= 200),
    stacks         text[]  NOT NULL DEFAULT '{}',
    market         text    NOT NULL DEFAULT '',
    specialization text    NOT NULL DEFAULT '',
    salary_min     integer NOT NULL DEFAULT 0,
    -- Анкета автозаполнения: full_name, phone, city, salary_expectation,
    -- about, cover_template (плейсхолдеры {title}/{company})
    questionnaire  jsonb   NOT NULL DEFAULT '{}'::jsonb,
    updated_at     timestamptz NOT NULL DEFAULT now()
);

-- Признак автоотклика в трекере + индекс для подсчёта дневной квоты.
ALTER TABLE applications ADD COLUMN IF NOT EXISTS auto boolean NOT NULL DEFAULT false;
CREATE INDEX applications_auto_daily_idx ON applications (user_id, applied_at) WHERE auto;

COMMIT;
