CREATE TYPE job_status AS ENUM ('pending', 'running', 'completed', 'failed');

CREATE TABLE IF NOT EXISTS jobs (
    id SERIAL PRIMARY KEY,
    status job_status NOT NULL,
    created_at TIMESTAMP DEFAULT now()
);