DROP INDEX IF EXISTS idx_movies_release_year;
DROP INDEX IF EXISTS idx_movies_genre;
DROP INDEX IF EXISTS idx_movies_title;
DROP INDEX IF EXISTS idx_movies_director_id;
DROP INDEX IF EXISTS uq_movies_title_year_director;

DROP TABLE IF EXISTS movies;