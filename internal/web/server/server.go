package server

import (
	"net/http"
	"time"

	directorHandler "github.com/gabriel1003/movie_collection/internal/director/handler"
	movieHandler "github.com/gabriel1003/movie_collection/internal/movie/handler"
	"github.com/gabriel1003/movie_collection/internal/web/middleware"
)

type Server struct {
	httpServer      *http.Server
	directorHandler *directorHandler.DirectorHandler
	movie           *movieHandler.MovieHandler
}

type Config struct {
	Address string
}

func NewServer(config Config, directorHandler *directorHandler.DirectorHandler, movieHandler *movieHandler.MovieHandler) *Server {
	mux := http.NewServeMux()

	server := &Server{
		directorHandler: directorHandler,
		movie:           movieHandler,
	}

	server.registerRoutes(mux)

	handlerWithMiddlewares := middleware.Chain(
		mux,
		middleware.Recover,
		middleware.RequestLogger,
		middleware.JSONContentType,
	)

	server.httpServer = &http.Server{
		Addr:         config.Address,
		Handler:      handlerWithMiddlewares,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}
