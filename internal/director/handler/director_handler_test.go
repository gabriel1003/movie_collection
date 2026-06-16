package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	directorModel "github.com/gabriel1003/movie_collection/internal/director/model"
	"github.com/gabriel1003/movie_collection/internal/director/repository"
	"github.com/gabriel1003/movie_collection/internal/director/service"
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
	return nil
}

func (r *fakeDirectorRepository) HasLinkedMovies(_ context.Context, _ int64) (bool, error) {
	if r.hasLinkedMoviesErr != nil {
		return false, r.hasLinkedMoviesErr
	}

	return r.hasLinkedMovies, nil
}

func newTestDirectorHandler(repo *fakeDirectorRepository) *DirectorHandler {
	return NewDirectorHandler(service.NewDirectorService(repo))
}

func TestDirectorHandlerCreate(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/directors", bytes.NewBufferString(`{"name":"Christopher Nolan"}`))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusCreated, rec.Code, rec.Body.String())
		}

		var response struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}

		decodeJSON(t, rec, &response)

		if response.ID == 0 {
			t.Fatal("expected generated id, got zero")
		}

		if response.Name != "Christopher Nolan" {
			t.Fatalf("expected name %q, got %q", "Christopher Nolan", response.Name)
		}
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/directors", bytes.NewBufferString(`{"name":`))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assertErrorResponse(t, rec, http.StatusBadRequest, "invalid request body")
	})

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/directors", bytes.NewBufferString(`{"name":""}`))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
		}
	})

	t.Run("duplicated director", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.directorsByName["Christopher Nolan"] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/directors", bytes.NewBufferString(`{"name":"Christopher Nolan"}`))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assertErrorResponse(t, rec, http.StatusConflict, service.ErrDuplicatedDirector.Error())
	})

	t.Run("unexpected error", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.findByNameErr = errors.New("database unavailable")
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/directors", bytes.NewBufferString(`{"name":"Christopher Nolan"}`))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		assertErrorResponse(t, rec, http.StatusInternalServerError, "internal server error")
	})
}

func TestDirectorHandlerGetByID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Greta Gerwig"}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors/1", nil)
		req.SetPathValue("id", "1")
		rec := httptest.NewRecorder()

		h.GetByID(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
		}

		var response struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		decodeJSON(t, rec, &response)

		if response.ID != 1 || response.Name != "Greta Gerwig" {
			t.Fatalf("unexpected response: %#v", response)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors/abc", nil)
		req.SetPathValue("id", "abc")
		rec := httptest.NewRecorder()

		h.GetByID(rec, req)

		assertErrorResponse(t, rec, http.StatusBadRequest, "invalid director id")
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors/99", nil)
		req.SetPathValue("id", "99")
		rec := httptest.NewRecorder()

		h.GetByID(rec, req)

		assertErrorResponse(t, rec, http.StatusNotFound, repository.ErrDirectorNotFound.Error())
	})
}

func TestDirectorHandlerGetMovieByDirectorID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.moviesByDirector[10] = []movieModel.MovieModel{
			{ID: 1, Title: "Inception", Description: "Dreams", ReleaseYear: 2010, Genre: "Sci-Fi", DirectorID: 10},
		}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors/10/movies", nil)
		req.SetPathValue("id", "10")
		rec := httptest.NewRecorder()

		h.GetMovieByDirectorID(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
		}

		var response []struct {
			ID         int64  `json:"id"`
			Title      string `json:"title"`
			DirectorID int64  `json:"directorId"`
		}
		decodeJSON(t, rec, &response)

		if len(response) != 1 {
			t.Fatalf("expected 1 movie, got %d", len(response))
		}

		if response[0].Title != "Inception" || response[0].DirectorID != 10 {
			t.Fatalf("unexpected response: %#v", response)
		}
	})

	t.Run("invalid director id", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors/0/movies", nil)
		req.SetPathValue("id", "0")
		rec := httptest.NewRecorder()

		h.GetMovieByDirectorID(rec, req)

		assertErrorResponse(t, rec, http.StatusBadRequest, "invalid director id")
	})
}

func TestDirectorHandlerGetAll(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.directors[2] = directorModel.DirectorModel{ID: 2, Name: "Greta Gerwig"}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors", nil)
		rec := httptest.NewRecorder()

		h.GetAll(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
		}

		var response []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		decodeJSON(t, rec, &response)

		if len(response) != 2 {
			t.Fatalf("expected 2 directors, got %d", len(response))
		}
	})

	t.Run("unexpected error", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.findAllErr = errors.New("database unavailable")
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/directors", nil)
		rec := httptest.NewRecorder()

		h.GetAll(rec, req)

		assertErrorResponse(t, rec, http.StatusInternalServerError, "internal server error")
	})
}

func TestDirectorHandlerUpdate(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Old Name"}
		repo.directorsByName["Old Name"] = directorModel.DirectorModel{ID: 1, Name: "Old Name"}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPut, "/directors/1", bytes.NewBufferString(`{"name":"New Name"}`))
		req.SetPathValue("id", "1")
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusNoContent, rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPut, "/directors/abc", bytes.NewBufferString(`{"name":"New Name"}`))
		req.SetPathValue("id", "abc")
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		assertErrorResponse(t, rec, http.StatusBadRequest, "invalid director id")
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPut, "/directors/1", bytes.NewBufferString(`{"name":`))
		req.SetPathValue("id", "1")
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		assertErrorResponse(t, rec, http.StatusBadRequest, "invalid request body")
	})

	t.Run("duplicated director", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Old Name"}
		repo.directors[2] = directorModel.DirectorModel{ID: 2, Name: "Taken Name"}
		repo.directorsByName["Taken Name"] = directorModel.DirectorModel{ID: 2, Name: "Taken Name"}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPut, "/directors/1", bytes.NewBufferString(`{"name":"Taken Name"}`))
		req.SetPathValue("id", "1")
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		assertErrorResponse(t, rec, http.StatusConflict, service.ErrDuplicatedDirector.Error())
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodPut, "/directors/99", bytes.NewBufferString(`{"name":"New Name"}`))
		req.SetPathValue("id", "99")
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		assertErrorResponse(t, rec, http.StatusNotFound, repository.ErrDirectorNotFound.Error())
	})
}

func TestDirectorHandlerDelete(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.directorsByName["Christopher Nolan"] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodDelete, "/directors/1", nil)
		req.SetPathValue("id", "1")
		rec := httptest.NewRecorder()

		h.Delete(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected status %d, got %d body=%s", http.StatusNoContent, rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodDelete, "/directors/0", nil)
		req.SetPathValue("id", "0")
		rec := httptest.NewRecorder()

		h.Delete(rec, req)

		assertErrorResponse(t, rec, http.StatusBadRequest, "invalid director id")
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodDelete, "/directors/99", nil)
		req.SetPathValue("id", "99")
		rec := httptest.NewRecorder()

		h.Delete(rec, req)

		assertErrorResponse(t, rec, http.StatusNotFound, repository.ErrDirectorNotFound.Error())
	})

	t.Run("has linked movies", func(t *testing.T) {
		t.Parallel()

		repo := newFakeDirectorRepository()
		repo.directors[1] = directorModel.DirectorModel{ID: 1, Name: "Christopher Nolan"}
		repo.hasLinkedMovies = true
		h := newTestDirectorHandler(repo)

		req := httptest.NewRequest(http.MethodDelete, "/directors/1", nil)
		req.SetPathValue("id", "1")
		rec := httptest.NewRecorder()

		h.Delete(rec, req)

		assertErrorResponse(t, rec, http.StatusConflict, service.ErrDirectorHasLinkedMovies.Error())
	})
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, target any) {
	t.Helper()

	if err := json.NewDecoder(rec.Body).Decode(target); err != nil {
		t.Fatalf("failed to decode response body: %v body=%s", err, rec.Body.String())
	}
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantMessage string) {
	t.Helper()

	if rec.Code != wantStatus {
		t.Fatalf("expected status %d, got %d body=%s", wantStatus, rec.Code, rec.Body.String())
	}

	var response errorResponse
	decodeJSON(t, rec, &response)

	if response.Error != wantMessage {
		t.Fatalf("expected error %q, got %q", wantMessage, response.Error)
	}
}
