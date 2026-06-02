CREATE TABLE IF NOT EXISTS analysis (
    id          BIGSERIAL PRIMARY KEY,
    symbol      VARCHAR(10)  NOT NULL,
    source      VARCHAR(50)  NOT NULL,
    price       DECIMAL(18,8) NOT NULL,
    analysis    TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  DEFAULT NOW()
);