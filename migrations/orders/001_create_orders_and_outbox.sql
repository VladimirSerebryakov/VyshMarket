BEGIN;

CREATE TABLE orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL CHECK (user_id > 0),
    amount_kopecks BIGINT NOT NULL CHECK (amount_kopecks > 0),
    description TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED'))
);

CREATE INDEX orders_user_id_id_idx ON orders (user_id, id);

CREATE TABLE outbox (
    order_id BIGINT PRIMARY KEY REFERENCES orders (id),
    published_at TIMESTAMPTZ
);

COMMIT;
