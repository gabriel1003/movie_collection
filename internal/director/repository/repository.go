package repository

import (
	"context"

	directorModel "github.com/gabriel1003/movie_collection/internal/director/model"
	movieModel "github.com/gabriel1003/movie_collection/internal/movie/model"
)

type Repository interface {
	Create(ctx context.Context, director *directorModel.DirectorModel) error
	FindByID(ctx context.Context, id int64) (*directorModel.DirectorModel, error)
	FindByName(ctx context.Context, name string) (*directorModel.DirectorModel, error)
	FindMovieByDirectorID(ctx context.Context, movieID int64) ([]movieModel.MovieModel, error)
	FindAll(ctx context.Context) ([]directorModel.DirectorModel, error)
	Update(ctx context.Context, id int64, name string) error
	Delete(ctx context.Context, id int64) error
	HasLinkedMovies(ctx context.Context, id int64) (bool, error)
}
