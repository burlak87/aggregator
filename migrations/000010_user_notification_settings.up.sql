BEGIN;

ALTER TABLE users ADD COLUMN notification_settings jsonb NOT NULL
    DEFAULT '{"weekly_vacancies": true, "status_change": true, "follow_up": true}'::jsonb;

COMMIT;
