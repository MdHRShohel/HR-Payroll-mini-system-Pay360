-- +migrate Up
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'admin',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (id, email, password_hash, role, created_at)
VALUES (
    '550e8400-e29b-41d4-a716-446655440000'::UUID,
    'admin@pay360.com',
    '240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9',
    'admin',
    CURRENT_TIMESTAMP
) ON CONFLICT DO NOTHING;

-- +migrate Down
DROP TABLE IF EXISTS users;
