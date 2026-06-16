package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gabriel1003/movie_collection/internal/movie/model"
)

var (
	ErrMovieNotFound  = errors.New("movie not found")
	ErrMoviesNotFound = errors.New("movies not found")
)

type MovieRepository struct {
	db *sql.DB
}

var _ Repository = (*MovieRepository)(nil)

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{db: db}
}

func (r *MovieRepository) Create(ctx context.Context, movie *model.MovieModel) error {
	query := `
		INSERT INTO movies (title,
		description,
		release_year,
		genre,
		director_id
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		movie.Title,
		movie.Description,
		movie.ReleaseYear,
		movie.Genre,
		movie.DirectorID,
	).Scan(&movie.ID)

	if err != nil {
		return err
	}

	return nil
}

func (r *MovieRepository) FindByID(ctx context.Context, id int64) (*model.MovieModel, error) {
	query := `
		SELECT id, title, description, release_year, genre, director_id
		FROM movies
		WHERE id = $1
	`

	var movie model.MovieModel

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&movie.ID,
		&movie.Title,
		&movie.Description,
		&movie.ReleaseYear,
		&movie.Genre,
		&movie.DirectorID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMovieNotFound
	}

	if err != nil {
		return nil, err
	}

	return &movie, nil
}

func (r *MovieRepository) FindAll(ctx context.Context, filters Filters) ([]model.MovieModel, error) {
	query := `
		SELECT id, title, description, release_year, genre, director_id
		FROM movies
		WHERE ($1 = '' OR title ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR genre ILIKE '%' || $2 || '%')
		  AND ($3::INTEGER IS NULL OR release_year = $3)
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		filters.Title,
		filters.Genre,
		filters.ReleaseYear,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := make([]model.MovieModel, 0)

	for rows.Next() {
		var movie model.MovieModel

		err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.Description,
			&movie.ReleaseYear,
			&movie.Genre,
			&movie.DirectorID,
		)

		if err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil
}

func (r *MovieRepository) Update(ctx context.Context, id int64, movie model.MovieModel) error {
	query := `
		UPDATE movies
		SET title = $1,
		    description = $2,
		    release_year = $3,
		    genre = $4,
		    director_id = $5
		WHERE id = $6
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		movie.Title,
		movie.Description,
		movie.ReleaseYear,
		movie.Genre,
		movie.DirectorID,
		id,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrMovieNotFound
	}

	return nil
}

func (r *MovieRepository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM movies
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrMovieNotFound
	}

	return nil
}

func (r *MovieRepository) ExistsByTitleYearAndDirector(
	ctx context.Context,
	title string,
	releaseYear int,
	directorID int64,
	excludeID *int64,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM movies
			WHERE LOWER(title) = LOWER($1)
			  AND release_year = $2
			  AND director_id = $3
			  AND ($4::BIGINT IS NULL OR id <> $4)
		)
	`

	var exists bool

	err := r.db.QueryRowContext(
		ctx,
		query,
		title,
		releaseYear,
		directorID,
		excludeID,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}
