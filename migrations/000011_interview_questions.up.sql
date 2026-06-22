BEGIN;

CREATE TABLE interview_questions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    company       text NOT NULL DEFAULT '',
    stack         text NOT NULL,
    question_text text NOT NULL,
    question_type text NOT NULL DEFAULT 'theory' CHECK (question_type IN ('coding', 'theory')),
    difficulty    text NOT NULL DEFAULT 'middle' CHECK (difficulty IN ('junior', 'middle', 'senior')),
    asked_count   integer NOT NULL DEFAULT 0,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_interview_questions_stack ON interview_questions (stack);
CREATE INDEX idx_interview_questions_difficulty ON interview_questions (difficulty);

-- Seed: базовые вопросы по golang.
INSERT INTO interview_questions (company, stack, question_text, question_type, difficulty, asked_count) VALUES
    ('', 'golang', 'Чем отличается срез (slice) от массива в Go? Как устроен рост среза?', 'theory', 'junior', 120),
    ('', 'golang', 'Объясните модель конкурентности Go: горутины, каналы, select.', 'theory', 'middle', 200),
    ('', 'golang', 'Что такое data race и как его обнаружить? Расскажите про -race детектор.', 'theory', 'middle', 90),
    ('', 'golang', 'Как работает сборщик мусора в Go? Что такое stop-the-world?', 'theory', 'senior', 75),
    ('', 'golang', 'Реализуйте конкурентный пул воркеров, обрабатывающий задачи из канала.', 'coding', 'middle', 110),
    ('', 'golang', 'Чем отличается буферизированный канал от небуферизированного? Приведите пример deadlock.', 'theory', 'junior', 85),
    ('', 'golang', 'Как устроены интерфейсы в Go под капотом (iface/eface)?', 'theory', 'senior', 60),
    ('', 'golang', 'Напишите функцию, дедуплицирующую слайс строк, сохраняя порядок.', 'coding', 'junior', 95);

COMMIT;
