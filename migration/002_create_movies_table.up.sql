CREATE TABLE IF NOT EXISTS movies (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    release_year INTEGER NOT NULL,
    genre VARCHAR(100) NOT NULL,
    director_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT movies_title_not_empty CHECK (LENGTH(TRIM(title)) > 0),
    CONSTRAINT movies_genre_not_empty CHECK (LENGTH(TRIM(genre)) > 0),
    CONSTRAINT movies_description_max_length CHECK (LENGTH(description) <= 255),
    CONSTRAINT movies_release_year_valid CHECK (
        release_year > 0
        AND release_year <= EXTRACT(YEAR FROM CURRENT_DATE)
    ),

    CONSTRAINT fk_movies_director
        FOREIGN KEY (director_id)
        REFERENCES directors(id)
        ON DELETE RESTRICT
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_movies_title_year_director
ON movies (LOWER(title), release_year, director_id);

CREATE INDEX IF NOT EXISTS idx_movies_director_id
ON movies (director_id);

CREATE INDEX IF NOT EXISTS idx_movies_title
ON movies (LOWER(title));

CREATE INDEX IF NOT EXISTS idx_movies_genre
ON movies (LOWER(genre));

CREATE INDEX IF NOT EXISTS idx_movies_release_year
ON movies (release_year);