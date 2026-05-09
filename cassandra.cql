-- Создание Keyspace (если еще нет)
CREATE KEYSPACE IF NOT EXISTS aggregator
WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

-- Таблица вакансий
CREATE TABLE IF NOT EXISTS aggregator.jobs (
    source text,          -- Источник (hh.ru, linkedin и т.д.)
    id timeuuid,          -- Уникальный ID (TimeUUID сохраняет время создания)
    title text,
    description text,
    salary int,
    published timestamp,

    -- Динамические данные: сюда пишем любые доп. поля от разных источников
    -- Ключ: название поля, Значение: контент
    metadata map<text, text>,

    PRIMARY KEY (source, id)
) WITH CLUSTERING ORDER BY (id DESC);

-- Индекс для поиска по ID во всех источниках (если понадобится)
CREATE INDEX IF NOT EXISTS jobs_id_idx ON aggregator.jobs (id);
