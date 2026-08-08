-- +goose Up
CREATE TABLE subscriptions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    price       INTEGER NOT NULL,
    user_id     UUID NOT NULL,
    start_date  DATE NOT NULL,
    end_date    DATE
);

CREATE INDEX idx_subscriptions_user_id ON subscriptions (user_id);

COMMENT ON TABLE subscriptions IS 'Подписки пользователей на сервисы';
COMMENT ON COLUMN subscriptions.id IS 'Идентификатор записи о подписке';
COMMENT ON COLUMN subscriptions.service_name IS 'Название сервиса, предоставляющего подписку';
COMMENT ON COLUMN subscriptions.price IS 'Стоимость месячной подписки в рублях';
COMMENT ON COLUMN subscriptions.user_id IS 'Идентификатор пользователя';
COMMENT ON COLUMN subscriptions.start_date IS 'Дата начала подписки (месяц и год, день всегда 1-е число)';
COMMENT ON COLUMN subscriptions.end_date IS 'Дата окончания подписки (месяц и год, опционально)';

-- +goose Down
DROP TABLE subscriptions;
