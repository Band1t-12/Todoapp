CREATE SCHEMA todoapp;

CREATE TABLE todoapp.users (
    id SERIAL PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    full_name VARCHAR(50) NOT NULL CHECK (char_length(full_name) BETWEEN 3 AND 50),
    phone_number VARCHAR(13) CHECK (
        phone_number ~ '^\+[0-9]+$'
        AND char_length(phone_number) = 13
    )
);

CREATE TABLE todoapp.tasks (
    id SERIAL PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    title VARCHAR(50) NOT NULL CHECK (char_length(title) BETWEEN 1 AND 50),
    description VARCHAR(500) CHECK (
        description IS NULL OR char_length(description) BETWEEN 1 AND 500
    ),
    completed BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,

    CHECK (
        (completed = FALSE AND completed_at IS NULL)
        OR
        (completed = TRUE AND completed_at >= created_at)
    ),

    author_id INTEGER NOT NULL REFERENCES todoapp.users(id)
);