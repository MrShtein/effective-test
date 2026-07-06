-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS subscriptions
(
    id           SERIAL PRIMARY KEY,
    public_id    UUID         NOT NULL,
    service_name VARCHAR(100) NOT NULL,
    price        INTEGER      NOT NULL,
    user_id      UUID         NOT NULL,
    start_date   DATE         NOT NULL,
    end_date     DATE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS subscriptions_public_id_idx ON subscriptions (public_id);
CREATE INDEX IF NOT EXISTS subscriptions_user_id_idx ON subscriptions (user_id);
CREATE INDEX IF NOT EXISTS subscriptions_service_name_idx ON subscriptions (service_name);
CREATE INDEX IF NOT EXISTS subscriptions_period_idx ON subscriptions (start_date, end_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS subscriptions;
-- +goose StatementEnd
