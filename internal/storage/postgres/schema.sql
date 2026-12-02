CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT, 
    phone TEXT,
    deleted TEXT,
    undeleted TEXT,
    reundeleted TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
