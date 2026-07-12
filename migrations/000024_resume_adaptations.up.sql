BEGIN;

CREATE TABLE IF NOT EXISTS resume_adaptations (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    resume_id     uuid NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    vacancy_id    uuid REFERENCES vacancies (id) ON DELETE SET NULL,
    profile_label text NOT NULL DEFAULT 'A',
    target        text NOT NULL DEFAULT 'ats'
        CHECK (target IN ('ats', 'hh', 'vacancy')),
    content       text NOT NULL,
    download_url  text NOT NULL DEFAULT '',
    is_active     boolean NOT NULL DEFAULT false,
    archived_at   timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS resume_adaptations_user_created_idx
    ON resume_adaptations (user_id, created_at DESC)
    WHERE archived_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS resume_adaptations_one_active_per_profile
    ON resume_adaptations (user_id, profile_label)
    WHERE is_active AND archived_at IS NULL;

COMMIT;
