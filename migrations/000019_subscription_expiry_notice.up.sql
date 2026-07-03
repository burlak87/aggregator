BEGIN;

-- Отметка о том, что пользователю уже отправлено письмо о скором истечении
-- Premium (чтобы не слать повторно). Сбрасывается в NULL при продлении (SetPlan).
ALTER TABLE subscriptions ADD COLUMN expiry_notified_at timestamptz;

COMMIT;
