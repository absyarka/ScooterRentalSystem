-- Создание таблицы offers
CREATE TABLE IF NOT EXISTS offers (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    scooter_id VARCHAR(255) NOT NULL,
    zone_id VARCHAR(255) NOT NULL,
    price_per_minute INTEGER NOT NULL,
    price_unlock INTEGER NOT NULL,
    deposit INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Индексы для offers
CREATE INDEX IF NOT EXISTS idx_offers_user_id ON offers(user_id);
CREATE INDEX IF NOT EXISTS idx_offers_scooter_id ON offers(scooter_id);
CREATE INDEX IF NOT EXISTS idx_offers_expires_at ON offers(expires_at);
CREATE INDEX IF NOT EXISTS idx_offers_user_scooter ON offers(user_id, scooter_id);

-- Создание таблицы orders
CREATE TABLE IF NOT EXISTS orders (
    id VARCHAR(36) PRIMARY KEY,
    offer_id VARCHAR(36) NOT NULL REFERENCES offers(id),
    start_time TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    finish_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Индексы для orders
CREATE INDEX IF NOT EXISTS idx_orders_offer_id ON orders(offer_id);

-- Создание таблицы idempotency для обеспечения идемпотентности операций
CREATE TABLE IF NOT EXISTS idempotency (
    id BIGSERIAL PRIMARY KEY,
    key VARCHAR(255) NOT NULL,
    operation VARCHAR(100) NOT NULL,
    result TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_idempotency_key_operation ON idempotency(key, operation);
CREATE INDEX IF NOT EXISTS idx_idempotency_created_at ON idempotency(created_at);
