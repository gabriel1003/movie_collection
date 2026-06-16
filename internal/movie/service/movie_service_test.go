package service

import (
	"context"
	"errors"
	"testing"

	directorModel "github.com/gabriel1003/movie_collection/internal/director/model"
	"github.com/gabriel1003/movie_collection/internal/movie/dto"
	movieModel "github.com/gabriel1003/movie_collection/internal/movie/model"
	movieRepository "github.com/gabriel1003/movie_collection/internal/movie/repository"
)

type fakeMovieRepository struct {
	createFn                           func(ctx context.Context, movie *movieModel.MovieModel) error
	findByIDFn                         func(ctx context.Context, id int64) (*movieModel.MovieModel, error)
	findAllFn                          func(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error)
	updateFn                           func(ctx context.Context, id int64, movie movieModel.MovieModel) error
	deleteFn                           func(ctx context.Context, id int64) error
	existsByTitleYearAndDirectorFn     func(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error)
	createCalled                       bool
	existsByTitleYearAndDirectorCalled bool
	updateCalled                       bool
}

func (f *fakeMovieRepository) Create(ctx context.Context, movie *movieModel.MovieModel) error {
	f.createCalled = true
	if f.createFn != nil {
		return f.createFn(ctx, movie)
	}
	return nil
}

func (f *fakeMovieRepository) FindByID(ctx context.Context, id int64) (*movieModel.MovieModel, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
	return nil, movieRepository.ErrMovieNotFound
}

func (f *fakeMovieRepository) FindAll(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error) {
	if f.findAllFn != nil {
		return f.findAllFn(ctx, filters)
	}
	return []movieModel.MovieModel{}, nil
}

func (f *fakeMovieRepository) Update(ctx context.Context, id int64, movie movieModel.MovieModel) error {
	f.updateCalled = true
	if f.updateFn != nil {
		return f.updateFn(ctx, id, movie)
	}
	return nil
}

func (f *fakeMovieRepository) Delete(ctx context.Context, id int64) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
}

func (f *fakeMovieRepository) ExistsByTitleYearAndDirector(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error) {
	f.existsByTitleYearAndDirectorCalled = true
	if f.existsByTitleYearAndDirectorFn != nil {
		return f.existsByTitleYearAndDirectorFn(ctx, title, releaseYear, directorID, excludeID)
	}
	return false, nil
}

type fakeDirectorRepository struct {
	findByIDFn     func(ctx context.Context, id int64) (*directorModel.DirectorModel, error)
	findByIDCalled bool
}

func (f *fakeDirectorRepository) FindByID(ctx context.Context, id int64) (*directorModel.DirectorModel, error) {
	f.findByIDCalled = true
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
	return &directorModel.DirectorModel{}, nil
}

func validMovieInput() dto.MovieInput {
	return dto.MovieInput{
		Title:       "The Matrix",
		Description: "A hacker discovers reality",
		ReleaseYear: 1999,
		Genre:       "Sci-Fi",
		DirectorID:  1,
	}
}

func TestMovieService_CreateMovie_Success(t *testing.T) {
	movieRepo := &fakeMovieRepository{
		createFn: func(ctx context.Context, movie *movieModel.MovieModel) error {
			movie.ID = 10
			return nil
		},
	}
	directorRepo := &fakeDirectorRepository{}
	service := NewMovieService(movieRepo, directorRepo)

	got, err := service.CreateMovie(context.Background(), validMovieInput())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 10 {
		t.Errorf("expected id 10, got %d", got.ID)
	}
	if got.Title != "The Matrix" {
		t.Errorf("expected title %q, got %q", "The Matrix", got.Title)
	}
	if !directorRepo.findByIDCalled {
		t.Error("expected director repository to be called")
	}
	if !movieRepo.existsByTitleYearAndDirectorCalled {
		t.Error("expected duplicated movie validation to be called")
	}
	if !movieRepo.createCalled {
		t.Error("expected movie repository create to be called")
	}
}

func TestMovieService_CreateMovie_InvalidInput(t *testing.T) {
	movieRepo := &fakeMovieRepository{}
	directorRepo := &fakeDirectorRepository{}
	service := NewMovieService(movieRepo, directorRepo)

	_, err := service.CreateMovie(context.Background(), dto.MovieInput{})

	if !errors.Is(err, dto.ErrInvalidMovieInput) {
		t.Fatalf("expected ErrInvalidMovieInput, got %v", err)
	}
	if directorRepo.findByIDCalled {
		t.Error("director repository should not be called when input is invalid")
	}
	if movieRepo.createCalled {
		t.Error("movie repository create should not be called when input is invalid")
	}
}

func TestMovieService_CreateMovie_DirectorNotFound(t *testing.T) {
	errDirectorNotFound := errors.New("director not found")
	movieRepo := &fakeMovieRepository{}
	directorRepo := &fakeDirectorRepository{
		findByIDFn: func(ctx context.Context, id int64) (*directorModel.DirectorModel, error) {
			return nil, errDirectorNotFound
		},
	}
	service := NewMovieService(movieRepo, directorRepo)

	_, err := service.CreateMovie(context.Background(), validMovieInput())

	if !errors.Is(err, errDirectorNotFound) {
		t.Fatalf("expected director error, got %v", err)
	}
	if movieRepo.existsByTitleYearAndDirectorCalled {
		t.Error("duplicated movie validation should not be called when director does not exist")
	}
	if movieRepo.createCalled {
		t.Error("movie repository create should not be called when director does not exist")
	}
}

func TestMovieService_CreateMovie_DuplicatedMovie(t *testing.T) {
	movieRepo := &fakeMovieRepository{
		existsByTitleYearAndDirectorFn: func(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error) {
			return true, nil
		},
	}
	directorRepo := &fakeDirectorRepository{}
	service := NewMovieService(movieRepo, directorRepo)

	_, err := service.CreateMovie(context.Background(), validMovieInput())

	if !errors.Is(err, ErrDuplicatedMovie) {
		t.Fatalf("expected ErrDuplicatedMovie, got %v", err)
	}
	if movieRepo.createCalled {
		t.Error("movie repository create should not be called for duplicated movie")
	}
}

func TestMovieService_GetByID(t *testing.T) {
	want := &movieModel.MovieModel{ID: 10, Title: "The Matrix"}
	movieRepo := &fakeMovieRepository{
		findByIDFn: func(ctx context.Context, id int64) (*movieModel.MovieModel, error) {
			if id != 10 {
				t.Fatalf("expected id 10, got %d", id)
			}
			return want, nil
		},
	}
	service := NewMovieService(movieRepo, &fakeDirectorRepository{})

	got, err := service.GetByID(context.Background(), 10)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("expected returned movie pointer to be preserved")
	}
}

func TestMovieService_GetAll_WithFiltersAndEmptyResult(t *testing.T) {
	movieRepo := &fakeMovieRepository{
		findAllFn: func(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error) {
			return []movieModel.MovieModel{}, nil
		},
	}
	service := NewMovieService(movieRepo, &fakeDirectorRepository{})

	_, err := service.GetAll(context.Background(), movieRepository.Filters{Title: "unknown"})

	if !errors.Is(err, movieRepository.ErrMoviesNotFound) {
		t.Fatalf("expected ErrMoviesNotFound, got %v", err)
	}
}

func TestMovieService_GetAll_NoFiltersAndEmptyResult(t *testing.T) {
	movieRepo := &fakeMovieRepository{
		findAllFn: func(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error) {
			return []movieModel.MovieModel{}, nil
		},
	}
	service := NewMovieService(movieRepo, &fakeDirectorRepository{})

	got, err := service.GetAll(context.Background(), movieRepository.Filters{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty list, got %d items", len(got))
	}
}

func TestMovieService_Update_Success(t *testing.T) {
	var gotExcludeID *int64
	movieRepo := &fakeMovieRepository{
		existsByTitleYearAndDirectorFn: func(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error) {
			gotExcludeID = excludeID
			return false, nil
		},
		updateFn: func(ctx context.Context, id int64, movie movieModel.MovieModel) error {
			if id != 10 {
				t.Fatalf("expected id 10, got %d", id)
			}
			if movie.Title != "The Matrix" {
				t.Fatalf("expected movie title The Matrix, got %q", movie.Title)
			}
			return nil
		},
	}
	service := NewMovieService(movieRepo, &fakeDirectorRepository{})

	err := service.Update(context.Background(), 10, validMovieInput())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotExcludeID == nil || *gotExcludeID != 10 {
		t.Fatalf("expected exclude id 10, got %v", gotExcludeID)
	}
	if !movieRepo.updateCalled {
		t.Error("expected update to be called")
	}
}

func TestMovieService_Update_DuplicatedMovie(t *testing.T) {
	movieRepo := &fakeMovieRepository{
		existsByTitleYearAndDirectorFn: func(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error) {
			return true, nil
		},
	}
	service := NewMovieService(movieRepo, &fakeDirectorRepository{})

	err := service.Update(context.Background(), 10, validMovieInput())

	if !errors.Is(err, ErrDuplicatedMovie) {
		t.Fatalf("expected ErrDuplicatedMovie, got %v", err)
	}
	if movieRepo.updateCalled {
		t.Error("update should not be called for duplicated movie")
	}
}

func TestMovieService_Delete(t *testing.T) {
	movieRepo := &fakeMovieRepository{
		deleteFn: func(ctx context.Context, id int64) error {
			if id != 10 {
				t.Fatalf("expected id 10, got %d", id)
			}
			return nil
		},
	}
	service := NewMovieService(movieRepo, &fakeDirectorRepository{})

	if err := service.Delete(context.Background(), 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
