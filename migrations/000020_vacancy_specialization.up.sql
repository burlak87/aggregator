BEGIN;

-- Специализация, индустрия и признак релокации для фильтров каталога.
-- Новые записи классифицирует парсер (service/classify.go); здесь — колонки
-- и backfill существующих строк по тем же ключевым словам (упрощённо).
ALTER TABLE vacancies
    ADD COLUMN IF NOT EXISTS specialization text    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS industry       text    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS relocation     boolean NOT NULL DEFAULT false;

-- Backfill специализации по заголовку. Порядок UPDATE'ов повторяет порядок
-- веток ClassifySpecialization: узкие роли раньше общей «разработки».
UPDATE vacancies SET specialization = 'qa'
WHERE specialization = '' AND (lower(title) LIKE '%qa%' OR lower(title) LIKE '%тестиров%' OR lower(title) LIKE '%tester%' OR lower(title) LIKE '%sdet%' OR lower(title) LIKE '%автотест%');

UPDATE vacancies SET specialization = 'devops'
WHERE specialization = '' AND (lower(title) LIKE '%devops%' OR lower(title) LIKE '%sre%' OR lower(title) LIKE '%site reliability%' OR lower(title) LIKE '%сисадмин%' OR lower(title) LIKE '%системный администратор%' OR lower(title) LIKE '%инфраструктурн%');

UPDATE vacancies SET specialization = 'design'
WHERE specialization = '' AND (lower(title) LIKE '%дизайн%' OR lower(title) LIKE '%designer%' OR lower(title) LIKE '%ux%' OR lower(title) LIKE '%ui/%' OR lower(title) LIKE '%ui-%' OR lower(title) LIKE '%графич%' OR lower(title) LIKE '%иллюстратор%' OR lower(title) LIKE '%арт-директор%' OR lower(title) LIKE '%art director%');

UPDATE vacancies SET specialization = 'modeling'
WHERE specialization = '' AND (lower(title) LIKE '%3d%' OR lower(title) LIKE '%моделлер%' OR lower(title) LIKE '%modeler%' OR lower(title) LIKE '%modeller%' OR lower(title) LIKE '%художник%' OR lower(title) LIKE '%artist%' OR lower(title) LIKE '%cad%' OR lower(title) LIKE '%bim%' OR lower(title) LIKE '%чертёжник%' OR lower(title) LIKE '%чертежник%');

UPDATE vacancies SET specialization = 'analytics'
WHERE specialization = '' AND (lower(title) LIKE '%аналитик%' OR lower(title) LIKE '%analyst%' OR lower(title) LIKE '%analytics%');

UPDATE vacancies SET specialization = 'data'
WHERE specialization = '' AND (lower(title) LIKE '%data scien%' OR lower(title) LIKE '%machine learning%' OR lower(title) LIKE '%ml engineer%' OR lower(title) LIKE '%ml-инженер%' OR lower(title) LIKE '%data engineer%' OR lower(title) LIKE '%инженер данных%' OR lower(title) LIKE '%нейросет%' OR lower(title) LIKE '%deep learning%' OR lower(title) LIKE '%computer vision%');

UPDATE vacancies SET specialization = 'management'
WHERE specialization = '' AND (lower(title) LIKE '%менеджер%' OR lower(title) LIKE '%manager%' OR lower(title) LIKE '%product owner%' OR lower(title) LIKE '%владелец продукта%' OR lower(title) LIKE '%scrum%' OR lower(title) LIKE '%скрам%' OR lower(title) LIKE '%delivery%' OR lower(title) LIKE '%руководител%' OR lower(title) LIKE '%head of%' OR lower(title) LIKE '%директор%');

UPDATE vacancies SET specialization = 'marketing'
WHERE specialization = '' AND (lower(title) LIKE '%маркетолог%' OR lower(title) LIKE '%marketing%' OR lower(title) LIKE '%smm%' OR lower(title) LIKE '%seo%' OR lower(title) LIKE '%таргетолог%' OR lower(title) LIKE '%контент-%');

UPDATE vacancies SET specialization = 'hr'
WHERE specialization = '' AND (lower(title) LIKE '%рекрутер%' OR lower(title) LIKE '%recruiter%' OR lower(title) LIKE '%hr %' OR lower(title) LIKE '%hr-%' OR lower(title) LIKE '%кадров%');

UPDATE vacancies SET specialization = 'support'
WHERE specialization = '' AND (lower(title) LIKE '%поддержк%' OR lower(title) LIKE '%support%' OR lower(title) LIKE '%хелпдеск%' OR lower(title) LIKE '%helpdesk%');

UPDATE vacancies SET specialization = 'development'
WHERE specialization = '' AND (lower(title) LIKE '%разработчик%' OR lower(title) LIKE '%developer%' OR lower(title) LIKE '%программист%' OR lower(title) LIKE '%engineer%' OR lower(title) LIKE '%инженер%' OR lower(title) LIKE '%backend%' OR lower(title) LIKE '%frontend%' OR lower(title) LIKE '%фронтенд%' OR lower(title) LIKE '%бэкенд%' OR lower(title) LIKE '%fullstack%' OR lower(title) LIKE '%android%' OR lower(title) LIKE '%ios%' OR lower(title) LIKE '%архитектор%' OR lower(title) LIKE '%architect%' OR lower(title) LIKE '%верстальщик%' OR lower(title) LIKE '%тимлид%' OR lower(title) LIKE '%teamlead%' OR lower(title) LIKE '%техлид%');

-- Backfill индустрии по названию/компании/описанию (crypto раньше fintech).
UPDATE vacancies SET industry = 'crypto'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%крипт%' OR lower(title || ' ' || company || ' ' || description) LIKE '%crypto%' OR lower(title || ' ' || company || ' ' || description) LIKE '%blockchain%' OR lower(title || ' ' || company || ' ' || description) LIKE '%блокчейн%' OR lower(title || ' ' || company || ' ' || description) LIKE '%web3%' OR lower(title || ' ' || company || ' ' || description) LIKE '%defi%');

UPDATE vacancies SET industry = 'fintech'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%финтех%' OR lower(title || ' ' || company || ' ' || description) LIKE '%fintech%' OR lower(title || ' ' || company || ' ' || description) LIKE '%банк%' OR lower(title || ' ' || company || ' ' || description) LIKE '%bank%' OR lower(title || ' ' || company || ' ' || description) LIKE '%платёжн%' OR lower(title || ' ' || company || ' ' || description) LIKE '%платежн%' OR lower(title || ' ' || company || ' ' || description) LIKE '%финанс%' OR lower(title || ' ' || company || ' ' || description) LIKE '%страхов%' OR lower(title || ' ' || company || ' ' || description) LIKE '%инвестиц%' OR lower(title || ' ' || company || ' ' || description) LIKE '%брокер%');

UPDATE vacancies SET industry = 'gamedev'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%gamedev%' OR lower(title || ' ' || company || ' ' || description) LIKE '%game%' OR lower(title || ' ' || company || ' ' || description) LIKE '%гейм%' OR lower(title || ' ' || company || ' ' || description) LIKE '%unity%' OR lower(title || ' ' || company || ' ' || description) LIKE '%unreal%' OR lower(title || ' ' || company || ' ' || description) LIKE '%игров%');

UPDATE vacancies SET industry = 'ecommerce'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%e-commerce%' OR lower(title || ' ' || company || ' ' || description) LIKE '%ecommerce%' OR lower(title || ' ' || company || ' ' || description) LIKE '%маркетплейс%' OR lower(title || ' ' || company || ' ' || description) LIKE '%marketplace%' OR lower(title || ' ' || company || ' ' || description) LIKE '%ритейл%' OR lower(title || ' ' || company || ' ' || description) LIKE '%retail%' OR lower(title || ' ' || company || ' ' || description) LIKE '%интернет-магазин%');

UPDATE vacancies SET industry = 'edtech'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%edtech%' OR lower(title || ' ' || company || ' ' || description) LIKE '%образован%' OR lower(title || ' ' || company || ' ' || description) LIKE '%обучени%' OR lower(title || ' ' || company || ' ' || description) LIKE '%онлайн-школ%' OR lower(title || ' ' || company || ' ' || description) LIKE '%университет%');

UPDATE vacancies SET industry = 'healthtech'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%медицин%' OR lower(title || ' ' || company || ' ' || description) LIKE '%здоров%' OR lower(title || ' ' || company || ' ' || description) LIKE '%клиник%' OR lower(title || ' ' || company || ' ' || description) LIKE '%фарм%' OR lower(title || ' ' || company || ' ' || description) LIKE '%healthtech%' OR lower(title || ' ' || company || ' ' || description) LIKE '%medtech%' OR lower(title || ' ' || company || ' ' || description) LIKE '%телемедицин%');

UPDATE vacancies SET industry = 'telecom'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%телеком%' OR lower(title || ' ' || company || ' ' || description) LIKE '%telecom%' OR lower(title || ' ' || company || ' ' || description) LIKE '%оператор связи%');

UPDATE vacancies SET industry = 'logistics'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%логистик%' OR lower(title || ' ' || company || ' ' || description) LIKE '%достав%' OR lower(title || ' ' || company || ' ' || description) LIKE '%перевозк%' OR lower(title || ' ' || company || ' ' || description) LIKE '%logistics%' OR lower(title || ' ' || company || ' ' || description) LIKE '%транспорт%');

UPDATE vacancies SET industry = 'realestate'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%недвижим%' OR lower(title || ' ' || company || ' ' || description) LIKE '%proptech%');

UPDATE vacancies SET industry = 'it_services'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%аутсорс%' OR lower(title || ' ' || company || ' ' || description) LIKE '%аутстафф%' OR lower(title || ' ' || company || ' ' || description) LIKE '%outsourc%' OR lower(title || ' ' || company || ' ' || description) LIKE '%outstaff%' OR lower(title || ' ' || company || ' ' || description) LIKE '%интегратор%' OR lower(title || ' ' || company || ' ' || description) LIKE '%консалтинг%' OR lower(title || ' ' || company || ' ' || description) LIKE '%consulting%' OR lower(title || ' ' || company || ' ' || description) LIKE '%студия разработки%' OR lower(title || ' ' || company || ' ' || description) LIKE '%software house%');

UPDATE vacancies SET industry = 'media'
WHERE industry = '' AND (lower(title || ' ' || company || ' ' || description) LIKE '%медиа%' OR lower(title || ' ' || company || ' ' || description) LIKE '%реклам%' OR lower(title || ' ' || company || ' ' || description) LIKE '%adtech%');

-- Backfill признака релокации по полному тексту.
UPDATE vacancies SET relocation = true
WHERE NOT relocation AND (
    lower(title || ' ' || description || ' ' || requirements) LIKE '%релокац%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%релокейт%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%relocation%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%relocate%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%помощь с переезд%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%помощь при переезд%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%оплата переезда%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%visa sponsorship%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%визовая поддержка%'
    OR lower(title || ' ' || description || ' ' || requirements) LIKE '%рабочая виза%'
);

CREATE INDEX IF NOT EXISTS vacancies_specialization_idx ON vacancies (specialization) WHERE specialization <> '';
CREATE INDEX IF NOT EXISTS vacancies_industry_idx       ON vacancies (industry)       WHERE industry <> '';

COMMIT;
