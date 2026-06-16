package server

import "net/http"

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", s.healthCheck)
	mux.HandleFunc("POST /directors", s.directorHandler.Create)
	mux.HandleFunc("GET /directors", s.directorHandler.GetAll)
	mux.HandleFunc("GET /directors/{id}", s.directorHandler.GetByID)
	mux.HandleFunc("PUT /directors/{id}", s.directorHandler.Update)
	mux.HandleFunc("DELETE /directors/{id}", s.directorHandler.Delete)
	mux.HandleFunc("GET /directors/{id}/movies", s.directorHandler.GetMovieByDirectorID)

	mux.HandleFunc("POST /movies", s.movie.Create)
	mux.HandleFunc("GET /movies", s.movie.GetAll)
	mux.HandleFunc("GET /movies/{id}", s.movie.GetByID)
	mux.HandleFunc("PUT /movies/{id}", s.movie.Update)
	mux.HandleFunc("DELETE /movies/{id}", s.movie.Delete)
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
