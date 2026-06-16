package service

import (
	"context"
	"errors"
	"testing"

	"github.com/gabriel1003/movie_collection/internal/director/dto"
	directorModel "github.com/gabriel1003/movie_collection/internal/director/model"
	"github.com/gabriel1003/movie_collection/internal/director/repository"
	movieModel "github.com/gabriel1003/movie_collection/internal/movie/model"
)

type fakeDirectorRepository struct {
	directors        map[int64]directorModel.DirectorModel
	directorsByName  map[string]directorModel.DirectorModel
	moviesByDirector map[int64][]movieModel.MovieModel
	nextID           int64
	hasLinkedMovies  bool

	createErr                error
	findByIDErr              error
	findByNameErr            error
	findMovieByDirectorIDErr error
	findAllErr               error
	updateErr                error
	deleteErr                error
	hasLinkedMoviesErr       error

	createdDirector *directorModel.DirectorModel
	updatedID       int64
	updatedName     string
	deletedID       int64
}

func newFakeDirectorRepository() *fakeDirectorRepository {
	return &fakeDirectorRepository{
		directors:        make(map[int64]directorModel.DirectorModel),
		directorsByName:  make(map[string]directorModel.DirectorModel),
		moviesByDirector: make(map[int64][]movieModel.MovieModel),
		nextID:           1,
	}
}

func (r *fakeDirectorRepository) Create(_ context.Context, director *directorModel.DirectorModel) error {
	if r.createErr != nil {
		return r.createErr
	}

	if director.ID == 0 {
		director.ID = r.nextID
		r.nextID++
	}

	r.directors[director.ID] = *director
	r.directorsByName[director.Name] = *director
	r.createdDirector = director
	return nil
}

func (r *fakeDirectorRepository) FindByID(_ context.Context, id int64) (*directorModel.DirectorModel, error) {
	if r.findByIDErr != nil {
		return nil, r.findByIDErr
	}

	director, ok := r.directors[id]
	if !ok {
		return nil, repository.ErrDirectorNotFound
	}

	return &director, nil
}

func (r *fakeDirectorRepository) FindByName(_ context.Context, name string) (*directorModel.DirectorModel, error) {
	if r.findByNameErr != nil {
		return nil, r.findByNameErr
	}

	director, ok := r.directorsByName[name]
	if !ok {
		return nil, repository.ErrDirectorNotFound
	}

	return &director, nil
}

func (r *fakeDirectorRepository) FindMovieByDirectorID(_ context.Context, movieID int64) ([]movieModel.MovieModel, error) {
	if r.findMovieByDirectorIDErr != nil {
		return nil, r.findMovieByDirectorIDErr
	}

	return r.moviesByDirector[movieID], nil
}

func (r *fakeDirectorRepository) FindAll(_ context.Context) ([]directorModel.DirectorModel, error) {
	if r.findAllErr != nil {
		return nil, r.findAllErr
	}

	directors := make([]directorModel.DirectorModel, 0, len(r.directors))
	for _, director := range r.directors {
		directors = append(directors, director)
	}

	return directors, nil
}

func (r *fakeDirectorRepository) Update(_ context.Context, id int64, name string) error {
	if r.updateErr != nil {
		return r.updateErr
	}

	director, ok := r.directors[id]
	if !ok {
		return repository.ErrDirectorNotFound
	}

	delete(r.directorsByName, director.Name)
	director.Name = name
	r.directors[id] = director
	r.directorsByName[name] = director
	r.updatedID = id
	r.updatedName = name
	return nil
}

func (r *fakeDirectorRepository) Delete(_ context.Context, id int64) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}

	director, ok := r.directors[id]
	if !ok {
		return repository.ErrDirectorNotFound
	}

	delete(r.directors, id)
	delete(r.directorsByName, director.Name)
	r.deletedID = id
	return nil
}

func (r *fakeDirectorRepository) HasLinkedMovies(_ context.Context, _ int64) (bool, error) {
	if r.hasLinkedMoviesErr != nil {
		return false, r.hasLinkedMoviesErr
	}

	return r.hasLinkedMovies, nil
}

func TestDirectorServiceCreateDirector(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		svc := NewDirectorService(repo)

		output, err := svc.CreateDirector(context.Background(), dto.DirectorInput{Name: "Christopher Nolan"})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if output == nil {
			t.Fatal("expected output, got nil")
		}

		if output.ID == 0 {
			t.Fatal("expected generated id, got zero")
		}

		if output.Name != "Christopher Nolan" {
			t.Fatalf("expected name %q, got %q", "Christopher Nolan", output.Name)
		}

		if repo.createdDirector == nil {
			t.Fatal("expected repository Create to be called")
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		svc := NewDirectorService(repo)

		output, err := svc.CreateDirector(context.Background(), dto.DirectorInput{Name: ""})
		if output != nil {
			t.Fatalf("expected nil output, got %#v", output)
		}

		if !errors.Is(err, dto.ErrInvalidDirectorInput) {
			t.Fatalf("expected ErrInvalidDirectorInput, got %v", err)
		}
	})

	t.Run("duplicated director", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.directorsByName["Christopher Nolan"] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		svc := NewDirectorService(repo)

		output, err := svc.CreateDirector(context.Background(), dto.DirectorInput{Name: "Christopher Nolan"})
		if output != nil {
			t.Fatalf("expected nil output, got %#v", output)
		}

		if !errors.Is(err, ErrDuplicatedDirector) {
			t.Fatalf("expected ErrDuplicatedDirector, got %v", err)
		}
	})

	t.Run("find by name unexpected error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("database unavailable")
		repo := newFakeDirectorRepository()
		repo.findByNameErr = wantErr
		svc := NewDirectorService(repo)

		output, err := svc.CreateDirector(context.Background(), dto.DirectorInput{Name: "Christopher Nolan"})
		if output != nil {
			t.Fatalf("expected nil output, got %#v", output)
		}

		if !errors.Is(err, wantErr) {
			t.Fatalf("expected %v, got %v", wantErr, err)
		}
	})
}

func TestDirectorServiceGetByID(t *testing.T) {
	t.Parallel()

	repo := newFakeDirectorRepository()
	repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Greta Gerwig"}
	svc := NewDirectorService(repo)

	output, err := svc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if output.ID != 1 || output.Name != "Greta Gerwig" {
		t.Fatalf("unexpected output: %#v", output)
	}
}

func TestDirectorServiceGetByIDNotFound(t *testing.T) {
	t.Parallel()

	repo := newFakeDirectorRepository()
	svc := NewDirectorService(repo)

	output, err := svc.GetByID(context.Background(), 99)
	if output != nil {
		t.Fatalf("expected nil output, got %#v", output)
	}

	if !errors.Is(err, repository.ErrDirectorNotFound) {
		t.Fatalf("expected ErrDirectorNotFound, got %v", err)
	}
}

func TestDirectorServiceGetMovieByDirectorID(t *testing.T) {
	t.Parallel()

	repo := newFakeDirectorRepository()
	repo.moviesByDirector[10] = []movieModel.MovieModel{
		{ID: 1, Title: "Inception", Description: "Dreams", ReleaseYear: 2010, Genre: "Sci-Fi", DirectorID: 10},
		{ID: 2, Title: "Interstellar", Description: "Space", ReleaseYear: 2014, Genre: "Sci-Fi", DirectorID: 10},
	}
	svc := NewDirectorService(repo)

	output, err := svc.GetMovieByDirectorID(context.Background(), 10)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(output) != 2 {
		t.Fatalf("expected 2 movies, got %d", len(output))
	}

	if output[0].Title != "Inception" || output[1].Title != "Interstellar" {
		t.Fatalf("unexpected output: %#v", output)
	}
}

func TestDirectorServiceGetAll(t *testing.T) {
	t.Parallel()

	repo := newFakeDirectorRepository()
	repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
	repo.directors[2] = directorModel.DirectorModel{ID: 2, Name: "Greta Gerwig"}
	svc := NewDirectorService(repo)

	output, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(output) != 2 {
		t.Fatalf("expected 2 directors, got %d", len(output))
	}
}

func TestDirectorServiceUpdate(t *testing.T) {
	t.Parallel()

	t.Run("success with same director name", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.directorsByName["Christopher Nolan"] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		svc := NewDirectorService(repo)

		err := svc.Update(context.Background(), 1, dto.DirectorInput{Name: "Christopher Nolan"})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if repo.updatedID != 1 {
			t.Fatalf("expected updated id 1, got %d", repo.updatedID)
		}
	})

	t.Run("success with new name", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Old Name"}
		repo.directorsByName["Old Name"] = directorModel.DirectorModel{ID: 1, Name: "Old Name"}
		svc := NewDirectorService(repo)

		err := svc.Update(context.Background(), 1, dto.DirectorInput{Name: "New Name"})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if repo.updatedName != "New Name" {
			t.Fatalf("expected updated name %q, got %q", "New Name", repo.updatedName)
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		svc := NewDirectorService(repo)

		err := svc.Update(context.Background(), 1, dto.DirectorInput{Name: ""})
		if !errors.Is(err, dto.ErrInvalidDirectorInput) {
			t.Fatalf("expected ErrInvalidDirectorInput, got %v", err)
		}
	})

	t.Run("duplicated name from another director", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Old Name"}
		repo.directors[2] = directorModel.DirectorModel{ID: 2, Name: "Taken Name"}
		repo.directorsByName["Taken Name"] = directorModel.DirectorModel{ID: 2, Name: "Taken Name"}
		svc := NewDirectorService(repo)

		err := svc.Update(context.Background(), 1, dto.DirectorInput{Name: "Taken Name"})
		if !errors.Is(err, ErrDuplicatedDirector) {
			t.Fatalf("expected ErrDuplicatedDirector, got %v", err)
		}
	})
}

func TestDirectorServiceDelete(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.directorsByName["Christopher Nolan"] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		svc := NewDirectorService(repo)

		err := svc.Delete(context.Background(), 1)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if repo.deletedID != 1 {
			t.Fatalf("expected deleted id 1, got %d", repo.deletedID)
		}
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		svc := NewDirectorService(repo)

		err := svc.Delete(context.Background(), 99)
		if !errors.Is(err, repository.ErrDirectorNotFound) {
			t.Fatalf("expected ErrDirectorNotFound, got %v", err)
		}
	})

	t.Run("has linked movies", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.hasLinkedMovies = true
		svc := NewDirectorService(repo)

		err := svc.Delete(context.Background(), 1)
		if !errors.Is(err, ErrDirectorHasLinkedMovies) {
			t.Fatalf("expected ErrDirectorHasLinkedMovies, got %v", err)
		}
	})
}
