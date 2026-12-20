BEGIN;

CREATE TABLE accounts (
    user_id BIGINT PRIMARY KEY CHECK (user_id > 0),
    balance_kopecks BIGINT NOT NULL DEFAULT 0 CHECK (balance_kopecks >= 0)
);

CREATE TABLE inbox (
    order_id BIGINT PRIMARY KEY
);

CREATE TABLE outbox (
    order_id BIGINT PRIMARY KEY REFERENCES inbox (order_id),
    succeeded BOOLEAN NOT NULL,
    published_at TIMESTAMPTZ
);

COMMIT;
