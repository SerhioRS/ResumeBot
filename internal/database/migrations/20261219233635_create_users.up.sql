CREATE TABLE users (
    id                BIGSERIAL PRIMARY KEY,
    telegram_id       BIGINT NOT NULL UNIQUE,
    telegram_username TEXT,
    chat_id           TEXT NOT NULL DEFAULT '',
    first_name        TEXT NOT NULL DEFAULT '',
    ser_name          TEXT NOT NULL DEFAULT '',
    last_name         TEXT NOT NULL DEFAULT '',
    email             TEXT UNIQUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);