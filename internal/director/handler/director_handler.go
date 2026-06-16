package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gabriel1003/movie_collection/internal/director/dto"
	"github.com/gabriel1003/movie_collection/internal/director/repository"
	"github.com/gabriel1003/movie_collection/internal/director/service"
)

type errorResponse struct {
	Error string `json:"error"`
}
type DirectorHandler struct {
	directorService *service.DirectorService
}

func NewDirectorHandler(directorService *service.DirectorService) *DirectorHandler {
	return &DirectorHandler{directorService: directorService}
}

func (h *DirectorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input dto.DirectorInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	output, err := h.directorService.CreateDirector(r.Context(), input)

	if err != nil {
		handleDirectorError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, output)
}

func (h *DirectorHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid director id")
		return
	}

	output, err := h.directorService.GetByID(r.Context(), id)
	if err != nil {
		handleDirectorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, output)
}

func (h *DirectorHandler) GetMovieByDirectorID(w http.ResponseWriter, r *http.Request) {
	directorID, err := getIDFromRequest(r)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid director id")
		return
	}

	output, err := h.directorService.GetMovieByDirectorID(r.Context(), directorID)

	if err != nil {
		handleDirectorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, output)
}

func (h *DirectorHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	output, err := h.directorService.GetAll(r.Context())
	if err != nil {
		handleDirectorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, output)
}

func (h *DirectorHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid director id")
		return
	}

	var input dto.DirectorInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.directorService.Update(r.Context(), id, input); err != nil {
		handleDirectorError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *DirectorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid director id")
		return
	}

	if err := h.directorService.Delete(r.Context(), id); err != nil {
		handleDirectorError(w, err)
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

func handleDirectorError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrDirectorNotFound):
		writeError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, service.ErrDuplicatedDirector):
		writeError(w, http.StatusConflict, err.Error())

	case errors.Is(err, service.ErrDirectorHasLinkedMovies):
		writeError(w, http.StatusConflict, err.Error())

	case errors.Is(err, dto.ErrInvalidDirectorInput):
		writeError(w, http.StatusBadRequest, err.Error())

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
