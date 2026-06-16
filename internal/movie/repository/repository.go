package repository

import (
	"context"

	"github.com/gabriel1003/movie_collection/internal/movie/model"
)

type Filters struct {
	Title       string
	Genre       string
	ReleaseYear *int
}

type Repository interface {
	Create(ctx context.Context, movie *model.MovieModel) error
	FindByID(ctx context.Context, id int64) (*model.MovieModel, error)
	FindAll(ctx context.Context, filters Filters) ([]model.MovieModel, error)
	Update(ctx context.Context, id int64, movie model.MovieModel) error
	Delete(ctx context.Context, id int64) error
	ExistsByTitleYearAndDirector(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error)
}
