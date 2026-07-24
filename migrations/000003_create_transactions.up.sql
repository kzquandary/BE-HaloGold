CREATE TABLE transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    type VARCHAR(10) NOT NULL,
    amount BIGINT NOT NULL,
    gram NUMERIC(18,4) NOT NULL,
    unit_price BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT transactions_type_check CHECK (type IN ('BUY', 'SELL')),
    CONSTRAINT transactions_amount_check CHECK (amount > 0),
    CONSTRAINT transactions_gram_check CHECK (gram > 0),
    CONSTRAINT transactions_price_check CHECK (unit_price > 0)
);

CREATE INDEX transactions_user_created_at_idx
ON transactions (user_id, created_at DESC, id DESC);

CREATE INDEX transactions_created_at_idx
ON transactions (created_at DESC, id DESC);
