-- Дата/время собеседования для отклика (для календарного .ics-экспорта).
ALTER TABLE applications ADD COLUMN IF NOT EXISTS interview_at TIMESTAMPTZ;
