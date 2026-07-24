CREATE TABLE gold_prices (
    id BIGSERIAL PRIMARY KEY,
    buy_price BIGINT NOT NULL,
    buyback_price BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'IDR',
    unit VARCHAR(20) NOT NULL DEFAULT 'gram',
    effective_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT gold_prices_buy_price_check CHECK (buy_price > 0),
    CONSTRAINT gold_prices_buyback_price_check CHECK (buyback_price > 0),
    CONSTRAINT gold_prices_spread_check CHECK (buyback_price <= buy_price)
);

CREATE UNIQUE INDEX gold_prices_one_active_idx
ON gold_prices ((is_active)) WHERE is_active = TRUE;

CREATE INDEX gold_prices_effective_at_idx
ON gold_prices (effective_at DESC, id DESC);
