package service

import (
	"context"
	"errors"

	directorModel "github.com/gabriel1003/movie_collection/internal/director/model"
	"github.com/gabriel1003/movie_collection/internal/movie/dto"
	movieModel "github.com/gabriel1003/movie_collection/internal/movie/model"
	movieRepository "github.com/gabriel1003/movie_collection/internal/movie/repository"
)

var ErrDuplicatedMovie = errors.New("movie already exists")

type DirectorFinder interface {
	FindByID(ctx context.Context, id int64) (*directorModel.DirectorModel, error)
}

type MovieService struct {
	movieRepository    movieRepository.Repository
	directorRepository DirectorFinder
}

func NewMovieService(movieRepo movieRepository.Repository, directorRepo DirectorFinder) *MovieService {
	return &MovieService{movieRepository: movieRepo,
		directorRepository: directorRepo}
}

func (s *MovieService) CreateMovie(ctx context.Context, input dto.MovieInput) (*dto.MovieOutput, error) {
	movie, err := dto.ToMovieModel(input)

	if err != nil {
		return nil, err
	}

	if err := s.ensureDirectorExists(ctx, movie.DirectorID); err != nil {
		return nil, err
	}

	if err := s.ensureMovieIsNotDuplicated(ctx, movie, nil); err != nil {
		return nil, err
	}

	if err := s.movieRepository.Create(ctx, movie); err != nil {
		return nil, err
	}

	return dto.FromMovieOutput(movie), nil
}

func (s *MovieService) GetByID(ctx context.Context, id int64) (*movieModel.MovieModel, error) {
	movie, err := s.movieRepository.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	return movie, nil
}

func (s *MovieService) GetAll(ctx context.Context, filters movieRepository.Filters) ([]dto.MovieOutput, error) {
	movies, err := s.movieRepository.FindAll(ctx, filters)

	if err != nil {
		return nil, err
	}

	if len(movies) == 0 && hasFilters(filters) {
		return nil, movieRepository.ErrMoviesNotFound
	}

	return dto.FromMovieListOutput(movies), nil
}

func (s *MovieService) Update(ctx context.Context, id int64, input dto.MovieInput) error {
	movie, err := dto.ToMovieModel(input)

	if err != nil {
		return err
	}

	if err := s.ensureDirectorExists(ctx, movie.DirectorID); err != nil {
		return err
	}

	if err := s.ensureMovieIsNotDuplicated(ctx, movie, &id); err != nil {
		return err
	}
	return s.movieRepository.Update(ctx, id, *movie)
}

func (s *MovieService) Delete(ctx context.Context, id int64) error {

	return s.movieRepository.Delete(ctx, id)
}

func (s *MovieService) ensureDirectorExists(ctx context.Context, id int64) error {
	_, err := s.directorRepository.FindByID(ctx, id)

	if err != nil {
		return err
	}

	return nil
}

func (s *MovieService) ensureMovieIsNotDuplicated(ctx context.Context, movie *movieModel.MovieModel, excludeID *int64) error {
	exists, err := s.movieRepository.ExistsByTitleYearAndDirector(ctx, movie.Title, movie.ReleaseYear, movie.DirectorID, excludeID)

	if err != nil {
		return err
	}

	if exists {
		return ErrDuplicatedMovie
	}

	return nil
}

func hasFilters(filters movieRepository.Filters) bool {
	return filters.Title != "" ||
		filters.Genre != "" ||
		filters.ReleaseYear != nil
}
