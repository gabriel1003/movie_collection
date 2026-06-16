package repository

import (
	"context"
	"database/sql"
	"errors"

	directorModel "github.com/gabriel1003/movie_collection/internal/director/model"
	movieModel "github.com/gabriel1003/movie_collection/internal/movie/model"
)

var ErrDirectorNotFound = errors.New("director not found")

type DirectorRepository struct {
	db *sql.DB
}

var _ Repository = (*DirectorRepository)(nil)

func NewDirectorRepository(db *sql.DB) *DirectorRepository {
	return &DirectorRepository{db: db}
}

func (r *DirectorRepository) Create(ctx context.Context, director *directorModel.DirectorModel) error {
	query := `
		INSERT INTO directors (name)
		VALUES ($1)
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query, director.Name).Scan(&director.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *DirectorRepository) FindByID(ctx context.Context, id int64) (*directorModel.DirectorModel, error) {
	var director directorModel.DirectorModel
	query := `
		SELECT id, name
		FROM directors
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&director.ID,
		&director.Name,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDirectorNotFound
	}

	if err != nil {
		return nil, err
	}

	return &director, nil
}

func (r *DirectorRepository) FindByName(ctx context.Context, name string) (*directorModel.DirectorModel, error) {
	query := `
		SELECT id, name
		FROM directors
		WHERE name = $1
	`

	var director directorModel.DirectorModel

	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&director.ID,
		&director.Name,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDirectorNotFound
	}

	if err != nil {
		return nil, err
	}

	return &director, nil
}

func (r *DirectorRepository) FindMovieByDirectorID(ctx context.Context, movieID int64) ([]movieModel.MovieModel, error) {
	query := `
		SELECT id, title, description, release_year, genre, director_id
		FROM movies
		WHERE director_id = $1
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query, movieID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := make([]movieModel.MovieModel, 0)

	for rows.Next() {
		var movie movieModel.MovieModel

		if err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.Description,
			&movie.ReleaseYear,
			&movie.Genre,
			&movie.DirectorID,
		); err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil
}

func (r *DirectorRepository) FindAll(ctx context.Context) ([]directorModel.DirectorModel, error) {
	query := `
		SELECT id, name
		FROM directors
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	directors := make([]directorModel.DirectorModel, 0)

	for rows.Next() {
		var director directorModel.DirectorModel

		err := rows.Scan(
			&director.ID,
			&director.Name,
		)
		if err != nil {
			return nil, err
		}

		directors = append(directors, director)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return directors, nil
}

func (r *DirectorRepository) Update(ctx context.Context, id int64, name string) error {
	query := `
		UPDATE directors
		SET name = $1
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, name, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrDirectorNotFound
	}

	return nil
}

func (r *DirectorRepository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM directors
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
		return ErrDirectorNotFound
	}

	return nil
}

func (r *DirectorRepository) HasLinkedMovies(ctx context.Context, id int64) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM movies
			WHERE director_id = $1
		)
	`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
