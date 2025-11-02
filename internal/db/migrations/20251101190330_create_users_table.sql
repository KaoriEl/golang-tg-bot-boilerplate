-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
   uuid UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
   telegram_id BIGINT NOT NULL UNIQUE,
   username TEXT,
   first_name TEXT,
   last_name TEXT,
   created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
