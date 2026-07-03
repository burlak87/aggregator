BEGIN;

-- Платежи ЮMoney (Сборы). У сборов нет попер-юзер label, поэтому платёж
-- привязывается к пользователю по email плательщика (email-авто), а тариф —
-- по bill_id. Неопознанные платежи (email не совпал/пуст) остаются в статусе
-- unmatched для ручной привязки админом.
CREATE TABLE payments (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_id text NOT NULL UNIQUE,             -- id операции ЮMoney (идемпотентность)
    user_id      uuid REFERENCES users(id) ON DELETE SET NULL,
    email        text NOT NULL DEFAULT '',         -- email плательщика из уведомления
    bill_id      text NOT NULL DEFAULT '',         -- billNumber сбора (тариф)
    amount       numeric NOT NULL DEFAULT 0,        -- withdraw_amount (оплачено)
    months       integer NOT NULL DEFAULT 0,        -- срок подписки по тарифу
    status       text NOT NULL DEFAULT 'unmatched'
                 CHECK (status IN ('completed', 'unmatched', 'pending')),
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_payments_status ON payments (status);
CREATE INDEX idx_payments_email ON payments (email);

COMMIT;
