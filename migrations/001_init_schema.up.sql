-- Расширение для векторного поиска
CREATE EXTENSION IF NOT EXISTS vector;

-- Таблица товаров
CREATE TABLE IF NOT EXISTS products (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(500) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL,
    category VARCHAR(255),
    in_stock BOOLEAN DEFAULT true,
    pharmacy_id VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Индекс для поиска по названию
CREATE INDEX IF NOT EXISTS idx_products_name ON products USING gin(to_tsvector('russian', name));
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);

-- Таблица эмбеддингов товаров
CREATE TABLE IF NOT EXISTS product_embeddings (
    product_id VARCHAR(255) PRIMARY KEY REFERENCES products(id) ON DELETE CASCADE,
    embedding vector(1536), -- размерность для text-embedding-ada-002
    created_at TIMESTAMP DEFAULT NOW()
);

-- Индекс для векторного поиска
CREATE INDEX IF NOT EXISTS idx_product_embeddings_vector ON product_embeddings USING ivfflat (embedding vector_cosine_ops);

-- Таблица аптек
CREATE TABLE IF NOT EXISTS pharmacies (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(500) NOT NULL,
    address TEXT NOT NULL,
    lat DECIMAL(10, 8) NOT NULL,
    lon DECIMAL(11, 8) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Индекс для геопоиска
CREATE INDEX IF NOT EXISTS idx_pharmacies_location ON pharmacies(lat, lon);

-- Таблица корзин
CREATE TABLE IF NOT EXISTS carts (
    user_id VARCHAR(255) PRIMARY KEY,
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    pharmacy_id VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Индекс для корзин
CREATE INDEX IF NOT EXISTS idx_carts_user_id ON carts(user_id);

