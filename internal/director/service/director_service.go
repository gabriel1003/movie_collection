package service

import (
	"context"
	"errors"

	directorDTO "github.com/gabriel1003/movie_collection/internal/director/dto"
	"github.com/gabriel1003/movie_collection/internal/director/repository"
	movieDTO "github.com/gabriel1003/movie_collection/internal/movie/dto"
)

var (
	ErrDuplicatedDirector      = errors.New("director already exists")
	ErrDirectorHasLinkedMovies = errors.New("cannot delete director with linked movies")
)

type DirectorService struct {
	directorRepository repository.Repository
}

func NewDirectorService(repo repository.Repository) *DirectorService {
	return &DirectorService{directorRepository: repo}
}

func (s *DirectorService) CreateDirector(ctx context.Context, input directorDTO.DirectorInput) (*directorDTO.DirectorOutput, error) {
	director, err := directorDTO.ToDirectorModel(input)

	if err != nil {
		return nil, err
	}

	existingDirector, err := s.directorRepository.FindByName(ctx, director.Name)

	if err != nil && !errors.Is(err, repository.ErrDirectorNotFound) {
		return nil, err
	}

	if existingDirector != nil {
		return nil, ErrDuplicatedDirector
	}

	if err := s.directorRepository.Create(ctx, director); err != nil {
		return nil, err
	}

	return directorDTO.FromDirectorOutput(director), nil
}

func (s *DirectorService) GetByID(ctx context.Context, id int64) (*directorDTO.DirectorOutput, error) {
	director, err := s.directorRepository.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	return directorDTO.FromDirectorOutput(director), nil
}

func (s *DirectorService) GetMovieByDirectorID(ctx context.Context, movieID int64) ([]movieDTO.MovieOutput, error) {
	movies, err := s.directorRepository.FindMovieByDirectorID(ctx, movieID)

	if err != nil {
		return nil, err
	}

	return movieDTO.FromMovieListOutput(movies), nil
}

func (s *DirectorService) GetAll(ctx context.Context) ([]directorDTO.DirectorOutput, error) {
	directors, err := s.directorRepository.FindAll(ctx)

	if err != nil {
		return nil, err
	}

	return directorDTO.FromDirectorListOutput(directors), nil
}

func (s *DirectorService) Update(ctx context.Context, id int64, input directorDTO.DirectorInput) error {
	director, err := directorDTO.ToDirectorModel(input)
	if err != nil {
		return err
	}

	existingDirector, err := s.directorRepository.FindByName(ctx, director.Name)

	if err != nil && !errors.Is(err, repository.ErrDirectorNotFound) {
		return err
	}

	if existingDirector != nil && existingDirector.ID != id {
		return ErrDuplicatedDirector
	}

	return s.directorRepository.Update(ctx, id, director.Name)
}

func (s *DirectorService) Delete(ctx context.Context, id int64) error {
	_, err := s.directorRepository.FindByID(ctx, id)
	if err != nil {
		return err
	}

	hasLinkedMovies, err := s.directorRepository.HasLinkedMovies(ctx, id)
	if err != nil {
		return err
	}

	if hasLinkedMovies {
		return ErrDirectorHasLinkedMovies
	}

	return s.directorRepository.Delete(ctx, id)
}
