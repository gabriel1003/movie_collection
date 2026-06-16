CREATE TABLE IF NOT EXISTS directors (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT directors_name_not_empty CHECK (LENGTH(TRIM(name)) > 0),
    CONSTRAINT directors_name_min_length CHECK (LENGTH(TRIM(name)) >= 3),
    CONSTRAINT directors_name_max_length CHECK (LENGTH(TRIM(name)) <= 50)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_directors_name
ON directors (LOWER(name));