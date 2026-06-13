BEGIN;

CREATE TABLE application_history (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id uuid NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    old_status     text NOT NULL DEFAULT '',
    new_status     text NOT NULL,
    changed_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX application_history_application_id_idx ON application_history (application_id);

COMMIT;
