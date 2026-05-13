CREATE TABLE IF NOT EXISTS price_history (
    id          BIGSERIAL PRIMARY KEY,
    symbol      VARCHAR(20)    NOT NULL,
    price       NUMERIC(20, 8) NOT NULL,
    change_24h  NUMERIC(10, 4) NOT NULL DEFAULT 0,
    recorded_at TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_price_history_symbol_time
    ON price_history (symbol, recorded_at DESC);
