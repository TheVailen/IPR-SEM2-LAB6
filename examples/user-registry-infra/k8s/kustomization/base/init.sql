CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    full_name TEXT NOT NULL,
    social_network_link TEXT,
    phone_number TEXT,
    email TEXT UNIQUE NOT NULL,
    birth_date TIMESTAMP,
    password TEXT NOT NULL,
    group_id BIGINT
);
