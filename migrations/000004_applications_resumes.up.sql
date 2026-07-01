BEGIN;

CREATE TABLE applications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    vacancy_id uuid NOT NULL REFERENCES vacancies (id) ON DELETE CASCADE,
    status     text NOT NULL DEFAULT 'sent'
        CHECK (status IN ('sent', 'viewed', 'interview', 'offer', 'rejected')),
    rank       integer NOT NULL DEFAULT 0,
    notes      text NOT NULL DEFAULT '',
    applied_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, vacancy_id)
);

CREATE INDEX applications_user_id_idx ON applications (user_id);

CREATE TABLE resumes (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_url          text NOT NULL DEFAULT '',
    parsed_skills     text[] NOT NULL DEFAULT '{}',
    parsed_experience jsonb  NOT NULL DEFAULT '[]'::jsonb,
    parsed_education  jsonb  NOT NULL DEFAULT '[]'::jsonb,
    is_primary        boolean NOT NULL DEFAULT false,
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX resumes_user_id_idx ON resumes (user_id);
-- не более одного первичного резюме на пользователя
CREATE UNIQUE INDEX resumes_one_primary_per_user ON resumes (user_id) WHERE is_primary;

COMMIT;
