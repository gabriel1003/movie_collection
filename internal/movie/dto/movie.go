package dto

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gabriel1003/movie_collection/internal/movie/model"
)

var ErrInvalidMovieInput = errors.New("invalid movie input")

type MovieInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ReleaseYear int    `json:"releaseYear"`
	Genre       string `json:"genre"`
	DirectorID  int64  `json:"directorId"`
}

type MovieOutput struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ReleaseYear int    `json:"releaseYear"`
	Genre       string `json:"genre"`
	DirectorID  int64  `json:"directorId"`
}

func ToMovieModel(input MovieInput) (*model.MovieModel, error) {
	movie, err := validateInput(input)

	if err != nil {
		return nil, err
	}

	return model.NewMovie(
		movie.Title,
		movie.Description,
		movie.ReleaseYear,
		movie.Genre,
		movie.DirectorID,
	), nil
}

func FromMovieOutput(movie *model.MovieModel) *MovieOutput {
	return &MovieOutput{
		ID:          movie.ID,
		Title:       movie.Title,
		Description: movie.Description,
		ReleaseYear: movie.ReleaseYear,
		Genre:       movie.Genre,
		DirectorID:  movie.DirectorID,
	}
}

func FromMovieListOutput(movies []model.MovieModel) []MovieOutput {
	output := make([]MovieOutput, 0, len(movies))
	for _, movie := range movies {
		output = append(output, MovieOutput{
			ID:          movie.ID,
			Title:       movie.Title,
			Description: movie.Description,
			ReleaseYear: movie.ReleaseYear,
			Genre:       movie.Genre,
			DirectorID:  movie.DirectorID,
		})
	}

	return output
}

func validateInput(input MovieInput) (*MovieInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Genre = strings.TrimSpace(input.Genre)

	if input.Title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidMovieInput)
	}

	if input.Genre == "" {
		return nil, fmt.Errorf("%w: genre is required", ErrInvalidMovieInput)
	}

	if input.ReleaseYear <= 0 {
		return nil, fmt.Errorf("%w: releaseYear must be a valid year", ErrInvalidMovieInput)
	}

	if input.ReleaseYear > time.Now().Year() {
		return nil, fmt.Errorf(
			"%w: releaseYear cannot be greater than the current year",
			ErrInvalidMovieInput,
		)
	}

	if input.DirectorID <= 0 {
		return nil, fmt.Errorf("%w: directorId must be valid", ErrInvalidMovieInput)
	}

	if utf8.RuneCountInString(input.Description) > 255 {
		return nil, fmt.Errorf("%w: description must contain at most 255 characters", ErrInvalidMovieInput)
	}

	return &input, nil
}
