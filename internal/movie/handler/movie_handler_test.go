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
	"github.com/gabriel1003/movie_collection/internal/movie/dto"
	movieModel "github.com/gabriel1003/movie_collection/internal/movie/model"
	movieRepository "github.com/gabriel1003/movie_collection/internal/movie/repository"
	"github.com/gabriel1003/movie_collection/internal/movie/service"
)

type fakeMovieRepository struct {
	createFn                       func(ctx context.Context, movie *movieModel.MovieModel) error
	findByIDFn                     func(ctx context.Context, id int64) (*movieModel.MovieModel, error)
	findAllFn                      func(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error)
	updateFn                       func(ctx context.Context, id int64, movie movieModel.MovieModel) error
	deleteFn                       func(ctx context.Context, id int64) error
	existsByTitleYearAndDirectorFn func(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error)
}

func (f *fakeMovieRepository) Create(ctx context.Context, movie *movieModel.MovieModel) error {
	if f.createFn != nil {
		return f.createFn(ctx, movie)
	}
	movie.ID = 1
	return nil
}

func (f *fakeMovieRepository) FindByID(ctx context.Context, id int64) (*movieModel.MovieModel, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
	return &movieModel.MovieModel{ID: id, Title: "The Matrix", Description: "A hacker discovers reality", ReleaseYear: 1999, Genre: "Sci-Fi", DirectorID: 1}, nil
}

func (f *fakeMovieRepository) FindAll(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error) {
	if f.findAllFn != nil {
		return f.findAllFn(ctx, filters)
	}
	return []movieModel.MovieModel{{ID: 1, Title: "The Matrix", Description: "A hacker discovers reality", ReleaseYear: 1999, Genre: "Sci-Fi", DirectorID: 1}}, nil
}

func (f *fakeMovieRepository) Update(ctx context.Context, id int64, movie movieModel.MovieModel) error {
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
	if f.existsByTitleYearAndDirectorFn != nil {
		return f.existsByTitleYearAndDirectorFn(ctx, title, releaseYear, directorID, excludeID)
	}
	return false, nil
}

type fakeDirectorRepository struct {
	findByIDFn func(ctx context.Context, id int64) (*directorModel.DirectorModel, error)
}

func (f *fakeDirectorRepository) FindByID(ctx context.Context, id int64) (*directorModel.DirectorModel, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
	return &directorModel.DirectorModel{}, nil
}

func newTestMovieHandler(movieRepo *fakeMovieRepository, directorRepo *fakeDirectorRepository) *MovieHandler {
	if movieRepo == nil {
		movieRepo = &fakeMovieRepository{}
	}
	if directorRepo == nil {
		directorRepo = &fakeDirectorRepository{}
	}
	return NewMovieHandler(service.NewMovieService(movieRepo, directorRepo))
}

func validMovieBody(t *testing.T) *bytes.Buffer {
	t.Helper()

	body, err := json.Marshal(dto.MovieInput{
		Title:       "The Matrix",
		Description: "A hacker discovers reality",
		ReleaseYear: 1999,
		Genre:       "Sci-Fi",
		DirectorID:  1,
	})
	if err != nil {
		t.Fatalf("failed to marshal request body: %v", err)
	}

	return bytes.NewBuffer(body)
}

func assertJSONError(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantMessage string) {
	t.Helper()

	if recorder.Code != wantStatus {
		t.Fatalf("expected status %d, got %d with body %s", wantStatus, recorder.Code, recorder.Body.String())
	}

	var got errorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if got.Error != wantMessage {
		t.Fatalf("expected error %q, got %q", wantMessage, got.Error)
	}
}

func TestMovieHandler_Create_Success(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		createFn: func(ctx context.Context, movie *movieModel.MovieModel) error {
			movie.ID = 10
			return nil
		},
	}, nil)
	req := httptest.NewRequest(http.MethodPost, "/movies", validMovieBody(t))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected content-type application/json, got %q", rec.Header().Get("Content-Type"))
	}

	var got dto.MovieOutput
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.ID != 10 {
		t.Fatalf("expected id 10, got %d", got.ID)
	}
}

func TestMovieHandler_Create_InvalidBody(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/movies", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	assertJSONError(t, rec, http.StatusBadRequest, "invalid request body")
}

func TestMovieHandler_Create_DuplicatedMovie(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		existsByTitleYearAndDirectorFn: func(ctx context.Context, title string, releaseYear int, directorID int64, excludeID *int64) (bool, error) {
			return true, nil
		},
	}, nil)
	req := httptest.NewRequest(http.MethodPost, "/movies", validMovieBody(t))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	assertJSONError(t, rec, http.StatusConflict, service.ErrDuplicatedMovie.Error())
}

func TestMovieHandler_GetByID_Success(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies/10", nil)
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var got movieModel.MovieModel
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.ID != 10 {
		t.Fatalf("expected id 10, got %d", got.ID)
	}
}

func TestMovieHandler_GetByID_InvalidID(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies/abc", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	assertJSONError(t, rec, http.StatusBadRequest, "invalid movie id")
}

func TestMovieHandler_GetByID_NotFound(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		findByIDFn: func(ctx context.Context, id int64) (*movieModel.MovieModel, error) {
			return nil, movieRepository.ErrMovieNotFound
		},
	}, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies/10", nil)
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	assertJSONError(t, rec, http.StatusNotFound, movieRepository.ErrMovieNotFound.Error())
}

func TestMovieHandler_GetAll_Success(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		findAllFn: func(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error) {
			if filters.Title != "matrix" {
				t.Fatalf("expected title filter matrix, got %q", filters.Title)
			}
			if filters.ReleaseYear == nil || *filters.ReleaseYear != 1999 {
				t.Fatalf("expected releaseYear filter 1999, got %v", filters.ReleaseYear)
			}
			return []movieModel.MovieModel{{ID: 10, Title: "The Matrix", Description: "A hacker discovers reality", ReleaseYear: 1999, Genre: "Sci-Fi", DirectorID: 1}}, nil
		},
	}, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies?title=matrix&releaseYear=1999", nil)
	rec := httptest.NewRecorder()

	h.GetAll(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var got []dto.MovieOutput
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(got) != 1 || got[0].ID != 10 {
		t.Fatalf("expected one movie with id 10, got %+v", got)
	}
}

func TestMovieHandler_GetAll_InvalidReleaseYear(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies?releaseYear=invalid", nil)
	rec := httptest.NewRecorder()

	h.GetAll(rec, req)

	assertJSONError(t, rec, http.StatusBadRequest, "invalid releaseYear")
}

func TestMovieHandler_GetAll_WithFiltersAndNoMovies(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		findAllFn: func(ctx context.Context, filters movieRepository.Filters) ([]movieModel.MovieModel, error) {
			return []movieModel.MovieModel{}, nil
		},
	}, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies?title=unknown", nil)
	rec := httptest.NewRecorder()

	h.GetAll(rec, req)

	assertJSONError(t, rec, http.StatusNotFound, movieRepository.ErrMoviesNotFound.Error())
}

func TestMovieHandler_Update_Success(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPut, "/movies/10", validMovieBody(t))
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.Update(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func TestMovieHandler_Update_InvalidID(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPut, "/movies/0", validMovieBody(t))
	req.SetPathValue("id", "0")
	rec := httptest.NewRecorder()

	h.Update(rec, req)

	assertJSONError(t, rec, http.StatusBadRequest, "invalid movie id")
}

func TestMovieHandler_Update_InvalidBody(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPut, "/movies/10", bytes.NewBufferString("{"))
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.Update(rec, req)

	assertJSONError(t, rec, http.StatusBadRequest, "invalid body")
}

func TestMovieHandler_Update_NotFound(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		updateFn: func(ctx context.Context, id int64, movie movieModel.MovieModel) error {
			return movieRepository.ErrMovieNotFound
		},
	}, nil)
	req := httptest.NewRequest(http.MethodPut, "/movies/10", validMovieBody(t))
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.Update(rec, req)

	assertJSONError(t, rec, http.StatusNotFound, movieRepository.ErrMovieNotFound.Error())
}

func TestMovieHandler_Delete_Success(t *testing.T) {
	h := newTestMovieHandler(nil, nil)
	req := httptest.NewRequest(http.MethodDelete, "/movies/10", nil)
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func TestMovieHandler_Delete_NotFound(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		deleteFn: func(ctx context.Context, id int64) error {
			return movieRepository.ErrMovieNotFound
		},
	}, nil)
	req := httptest.NewRequest(http.MethodDelete, "/movies/10", nil)
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	assertJSONError(t, rec, http.StatusNotFound, movieRepository.ErrMovieNotFound.Error())
}

func TestMovieHandler_HandleUnexpectedError(t *testing.T) {
	h := newTestMovieHandler(&fakeMovieRepository{
		findByIDFn: func(ctx context.Context, id int64) (*movieModel.MovieModel, error) {
			return nil, errors.New("database unavailable")
		},
	}, nil)
	req := httptest.NewRequest(http.MethodGet, "/movies/10", nil)
	req.SetPathValue("id", "10")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	assertJSONError(t, rec, http.StatusInternalServerError, "internal server error")
}
