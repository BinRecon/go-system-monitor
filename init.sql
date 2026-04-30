CREATE TABLE metrics (
    id SERIAL PRIMARY KEY,
    server_id TEXT,
    cpu FLOAT,
    memory FLOAT,
    created_at TIMESTAMP
);