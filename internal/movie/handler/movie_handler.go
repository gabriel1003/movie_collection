package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gabriel1003/movie_collection/internal/movie/dto"
	movieRepository "github.com/gabriel1003/movie_collection/internal/movie/repository"
	"github.com/gabriel1003/movie_collection/internal/movie/service"
)

type errorResponse struct {
	Error string `json:"error"`
}

type MovieHandler struct {
	movieService *service.MovieService
}

func NewMovieHandler(ms *service.MovieService) *MovieHandler {
	return &MovieHandler{movieService: ms}
}

func (h *MovieHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input dto.MovieInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	output, err := h.movieService.CreateMovie(r.Context(), input)

	if err != nil {
		handleMovieError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, output)
}

func (h *MovieHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid movie id")
		return
	}

	output, err := h.movieService.GetByID(r.Context(), id)

	if err != nil {
		handleMovieError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, output)
}

func (h *MovieHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	filters, err := getFiltersFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	output, err := h.movieService.GetAll(r.Context(), filters)
	if err != nil {
		handleMovieError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, output)
}

func (h *MovieHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid movie id")
		return
	}

	var input dto.MovieInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}

	if err := h.movieService.Update(r.Context(), id, input); err != nil {
		handleMovieError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *MovieHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid movie id")
		return
	}

	if err := h.movieService.Delete(r.Context(), id); err != nil {
		handleMovieError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func getIDFromRequest(r *http.Request) (int64, error) {
	idParam := r.PathValue("id")

	id, err := strconv.ParseInt(idParam, 10, 64)

	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}

	return id, nil
}

func getFiltersFromRequest(r *http.Request) (movieRepository.Filters, error) {
	query := r.URL.Query()

	filters := movieRepository.Filters{
		Title: query.Get("title"),
		Genre: query.Get("genre"),
	}

	releaseYearParam := query.Get("releaseYear")
	if releaseYearParam != "" {
		releaseYear, err := strconv.Atoi(releaseYearParam)
		if err != nil || releaseYear <= 0 {
			return movieRepository.Filters{}, errors.New("invalid releaseYear")
		}

		filters.ReleaseYear = &releaseYear
	}

	return filters, nil
}

func handleMovieError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, dto.ErrInvalidMovieInput):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, movieRepository.ErrMovieNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, movieRepository.ErrMoviesNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, service.ErrDuplicatedMovie):
		writeError(w, http.StatusConflict, err.Error())

	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, errorResponse{
		Error: message,
	})
}
