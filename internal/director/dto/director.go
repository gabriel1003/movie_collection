package dto

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gabriel1003/movie_collection/internal/director/model"
)

var ErrInvalidDirectorInput = errors.New("invalid director input")

type DirectorInput struct {
	Name string `json:"name"`
}

type DirectorOutput struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func ToDirectorModel(input DirectorInput) (*model.DirectorModel, error) {
	name, err := validateInput(input.Name)

	if err != nil {
		return nil, err
	}

	return model.NewDirector(name), nil
}

func FromDirectorOutput(director *model.DirectorModel) *DirectorOutput {
	return &DirectorOutput{
		ID:   director.ID,
		Name: director.Name,
	}
}

func FromDirectorListOutput(directors []model.DirectorModel) []DirectorOutput {
	output := make([]DirectorOutput, 0, len(directors))
	for _, director := range directors {
		output = append(output, DirectorOutput{
			ID:   director.ID,
			Name: director.Name,
		})
	}

	return output
}

func validateInput(value string) (string, error) {
	name := strings.TrimSpace(value)

	if name == "" {
		return "", fmt.Errorf("%w: name cannot be empty", ErrInvalidDirectorInput)
	}

	if utf8.RuneCountInString(name) < 3 || utf8.RuneCountInString(name) > 50 {
		return "", fmt.Errorf("%w: name must have at least 3 and at most 50 characters", ErrInvalidDirectorInput)
	}
	return name, nil
}
