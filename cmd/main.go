package main

import (
	"log"

	"github.com/gabriel1003/movie_collection/config"
	"github.com/gabriel1003/movie_collection/database"
	directorHandler "github.com/gabriel1003/movie_collection/internal/director/handler"
	directorRepository "github.com/gabriel1003/movie_collection/internal/director/repository"
	directorService "github.com/gabriel1003/movie_collection/internal/director/service"
	movieHandler "github.com/gabriel1003/movie_collection/internal/movie/handler"
	movieRepository "github.com/gabriel1003/movie_collection/internal/movie/repository"
	movieService "github.com/gabriel1003/movie_collection/internal/movie/service"
	"github.com/gabriel1003/movie_collection/internal/web/server"

	_ "github.com/lib/pq"
)

const httpAddress = ":8080"

func main() {
	dbConfig, err := config.LoadDatabaseConfig()

	if err != nil {
		log.Fatalf("error loading database config: %v", err)
	}

	db, err := database.Connect(dbConfig)

	if err != nil {
		log.Fatalf("error connecting to database: %v", err)
	}

	defer db.Close()

	directorRepo := directorRepository.NewDirectorRepository(db)
	directorSvc := directorService.NewDirectorService(directorRepo)
	directorHdl := directorHandler.NewDirectorHandler(directorSvc)

	movieRepo := movieRepository.NewMovieRepository(db)
	movieSvc := movieService.NewMovieService(movieRepo, directorRepo)
	movieHdl := movieHandler.NewMovieHandler(movieSvc)

	srv := server.NewServer(
		server.Config{
			Address: httpAddress,
		},
		directorHdl,
		movieHdl,
	)

	log.Printf("server running on port %s", httpAddress)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("error starting server: %v", err)
	}
}
