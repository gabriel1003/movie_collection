package dto

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gabriel1003/movie_collection/internal/movie/model"
)

func TestToMovieModel(t *testing.T) {
	currentYear := time.Now().Year()

	tests := []struct {
		name      string
		input     MovieInput
		wantMovie *model.MovieModel
		wantErr   bool
	}{
		{
			name: "valid input trims text fields",
			input: MovieInput{
				Title:       "  The Matrix  ",
				Description: "  A hacker discovers reality  ",
				ReleaseYear: 1999,
				Genre:       "  Sci-Fi  ",
				DirectorID:  1,
			},
			wantMovie: &model.MovieModel{
				Title:       "The Matrix",
				Description: "A hacker discovers reality",
				ReleaseYear: 1999,
				Genre:       "Sci-Fi",
				DirectorID:  1,
			},
		},
		{
			name: "empty title",
			input: MovieInput{
				Title:       "   ",
				Description: "description",
				ReleaseYear: currentYear,
				Genre:       "Drama",
				DirectorID:  1,
			},
			wantErr: true,
		},
		{
			name: "empty genre",
			input: MovieInput{
				Title:       "Movie",
				Description: "description",
				ReleaseYear: currentYear,
				Genre:       "   ",
				DirectorID:  1,
			},
			wantErr: true,
		},
		{
			name: "invalid release year zero",
			input: MovieInput{
				Title:       "Movie",
				Description: "description",
				ReleaseYear: 0,
				Genre:       "Drama",
				DirectorID:  1,
			},
			wantErr: true,
		},
		{
			name: "release year in the future",
			input: MovieInput{
				Title:       "Movie",
				Description: "description",
				ReleaseYear: currentYear + 1,
				Genre:       "Drama",
				DirectorID:  1,
			},
			wantErr: true,
		},
		{
			name: "invalid director id",
			input: MovieInput{
				Title:       "Movie",
				Description: "description",
				ReleaseYear: currentYear,
				Genre:       "Drama",
				DirectorID:  0,
			},
			wantErr: true,
		},
		{
			name: "description with more than 255 characters",
			input: MovieInput{
				Title:       "Movie",
				Description: strings.Repeat("a", 256),
				ReleaseYear: currentYear,
				Genre:       "Drama",
				DirectorID:  1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToMovieModel(tt.input)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidMovieInput) {
					t.Fatalf("expected ErrInvalidMovieInput, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.Title != tt.wantMovie.Title {
				t.Errorf("expected title %q, got %q", tt.wantMovie.Title, got.Title)
			}
			if got.Description != tt.wantMovie.Description {
				t.Errorf("expected description %q, got %q", tt.wantMovie.Description, got.Description)
			}
			if got.ReleaseYear != tt.wantMovie.ReleaseYear {
				t.Errorf("expected release year %d, got %d", tt.wantMovie.ReleaseYear, got.ReleaseYear)
			}
			if got.Genre != tt.wantMovie.Genre {
				t.Errorf("expected genre %q, got %q", tt.wantMovie.Genre, got.Genre)
			}
			if got.DirectorID != tt.wantMovie.DirectorID {
				t.Errorf("expected director id %d, got %d", tt.wantMovie.DirectorID, got.DirectorID)
			}
		})
	}
}

func TestFromMovieOutput(t *testing.T) {
	movie := &model.MovieModel{
		ID:          10,
		Title:       "The Matrix",
		Description: "A hacker discovers reality",
		ReleaseYear: 1999,
		Genre:       "Sci-Fi",
		DirectorID:  1,
	}

	got := FromMovieOutput(movie)

	if got.ID != movie.ID {
		t.Errorf("expected id %d, got %d", movie.ID, got.ID)
	}
	if got.Title != movie.Title {
		t.Errorf("expected title %q, got %q", movie.Title, got.Title)
	}
	if got.Description != movie.Description {
		t.Errorf("expected description %q, got %q", movie.Description, got.Description)
	}
	if got.ReleaseYear != movie.ReleaseYear {
		t.Errorf("expected release year %d, got %d", movie.ReleaseYear, got.ReleaseYear)
	}
	if got.Genre != movie.Genre {
		t.Errorf("expected genre %q, got %q", movie.Genre, got.Genre)
	}
	if got.DirectorID != movie.DirectorID {
		t.Errorf("expected director id %d, got %d", movie.DirectorID, got.DirectorID)
	}
}

func TestFromMovieListOutput(t *testing.T) {
	movies := []model.MovieModel{
		{ID: 1, Title: "Movie 1", Description: "Description 1", ReleaseYear: 2000, Genre: "Drama", DirectorID: 10},
		{ID: 2, Title: "Movie 2", Description: "Description 2", ReleaseYear: 2001, Genre: "Action", DirectorID: 20},
	}

	got := FromMovieListOutput(movies)

	if len(got) != len(movies) {
		t.Fatalf("expected %d movies, got %d", len(movies), len(got))
	}

	for i := range movies {
		if got[i].ID != movies[i].ID {
			t.Errorf("expected id %d at index %d, got %d", movies[i].ID, i, got[i].ID)
		}
		if got[i].Title != movies[i].Title {
			t.Errorf("expected title %q at index %d, got %q", movies[i].Title, i, got[i].Title)
		}
		if got[i].Description != movies[i].Description {
			t.Errorf("expected description %q at index %d, got %q", movies[i].Description, i, got[i].Description)
		}
		if got[i].ReleaseYear != movies[i].ReleaseYear {
			t.Errorf("expected release year %d at index %d, got %d", movies[i].ReleaseYear, i, got[i].ReleaseYear)
		}
		if got[i].Genre != movies[i].Genre {
			t.Errorf("expected genre %q at index %d, got %q", movies[i].Genre, i, got[i].Genre)
		}
		if got[i].DirectorID != movies[i].DirectorID {
			t.Errorf("expected director id %d at index %d, got %d", movies[i].DirectorID, i, got[i].DirectorID)
		}
	}
}
