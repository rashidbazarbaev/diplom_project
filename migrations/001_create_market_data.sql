CREATE TABLE IF NOT EXISTS market_data (
    id          BIGSERIAL       PRIMARY KEY,
    symbol      VARCHAR(10)     NOT NULL,
    source      VARCHAR(50)     NOT NULL,
    price       DECIMAL(18, 8)  NOT NULL,
    volume_24h  DECIMAL(18, 8)  NOT NULL,
    change_24h  DECIMAL(18, 8)  NOT NULL,
    high_24h    DECIMAL(18, 8)  NOT NULL,
    low_24h     DECIMAL(18, 8)  NOT NULL,
    timestamp   TIMESTAMPTZ     NOT NULL,
    created_at  TIMESTAMPTZ     DEFAULT NOW()
);