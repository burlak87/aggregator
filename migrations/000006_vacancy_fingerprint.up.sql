BEGIN;

ALTER TABLE vacancies ADD COLUMN fingerprint text;

-- Триггер вычисляет fingerprint при вставке, если он не задан явно.
-- Формула: SHA256(lower(url + title + company)) — совпадает с repository.Fingerprint (Go).
CREATE OR REPLACE FUNCTION set_vacancy_fingerprint() RETURNS trigger AS $$
BEGIN
    IF NEW.fingerprint IS NULL THEN
        NEW.fingerprint := encode(
            sha256(convert_to(lower(coalesce(NEW.url, '') || coalesce(NEW.title, '') || coalesce(NEW.company, '')), 'UTF8')),
            'hex');
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER vacancies_set_fingerprint
    BEFORE INSERT ON vacancies
    FOR EACH ROW EXECUTE FUNCTION set_vacancy_fingerprint();

-- Бэкфилл существующих строк.
UPDATE vacancies
SET fingerprint = encode(
    sha256(convert_to(lower(coalesce(url, '') || coalesce(title, '') || coalesce(company, '')), 'UTF8')),
    'hex')
WHERE fingerprint IS NULL;

ALTER TABLE vacancies ALTER COLUMN fingerprint SET NOT NULL;
CREATE UNIQUE INDEX vacancies_fingerprint_idx ON vacancies (fingerprint);

COMMIT;
