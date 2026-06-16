package dto

import (
	"errors"
	"strings"
	"testing"

	"github.com/gabriel1003/movie_collection/internal/director/model"
)

func TestToDirectorModel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       DirectorInput
		wantName    string
		wantErr     bool
		wantErrType error
	}{
		{
			name:     "valid director",
			input:    DirectorInput{Name: "Christopher Nolan"},
			wantName: "Christopher Nolan",
		},
		{
			name:     "trim spaces from name",
			input:    DirectorInput{Name: "  Christopher Nolan  "},
			wantName: "Christopher Nolan",
		},
		{
			name:     "name with exactly 3 characters",
			input:    DirectorInput{Name: "Ana"},
			wantName: "Ana",
		},
		{
			name:     "name with exactly 50 characters",
			input:    DirectorInput{Name: strings.Repeat("a", 50)},
			wantName: strings.Repeat("a", 50),
		},
		{
			name:        "empty name",
			input:       DirectorInput{Name: ""},
			wantErr:     true,
			wantErrType: ErrInvalidDirectorInput,
		},
		{
			name:        "blank name",
			input:       DirectorInput{Name: "   "},
			wantErr:     true,
			wantErrType: ErrInvalidDirectorInput,
		},
		{
			name:        "name with less than 3 characters",
			input:       DirectorInput{Name: "Al"},
			wantErr:     true,
			wantErrType: ErrInvalidDirectorInput,
		},
		{
			name:        "name with more than 50 characters",
			input:       DirectorInput{Name: strings.Repeat("a", 51)},
			wantErr:     true,
			wantErrType: ErrInvalidDirectorInput,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			director, err := ToDirectorModel(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !errors.Is(err, tt.wantErrType) {
					t.Fatalf("expected error %v, got %v", tt.wantErrType, err)
				}

				if director != nil {
					t.Fatalf("expected nil director, got %#v", director)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}

			if director == nil {
				t.Fatal("expected director, got nil")
			}

			if director.Name != tt.wantName {
				t.Fatalf("expected name %q, got %q", tt.wantName, director.Name)
			}
		})
	}
}

func TestFromDirectorOutput(t *testing.T) {
	t.Parallel()

	director := &model.DirectorModel{
		ID:   10,
		Name: "Quentin Tarantino",
	}

	output := FromDirectorOutput(director)

	if output == nil {
		t.Fatal("expected output, got nil")
	}

	if output.ID != director.ID {
		t.Fatalf("expected id %d, got %d", director.ID, output.ID)
	}

	if output.Name != director.Name {
		t.Fatalf("expected name %q, got %q", director.Name, output.Name)
	}
}

func TestFromDirectorListOutput(t *testing.T) {
	t.Parallel()

	directors := []model.DirectorModel{
		{ID: 1, Name: "Christopher Nolan"},
		{ID: 2, Name: "Greta Gerwig"},
	}

	output := FromDirectorListOutput(directors)

	if len(output) != len(directors) {
		t.Fatalf("expected len %d, got %d", len(directors), len(output))
	}

	for i := range output {
		if output[i].ID != directors[i].ID {
			t.Fatalf("expected id %d at index %d, got %d", directors[i].ID, i, output[i].ID)
		}

		if output[i].Name != directors[i].Name {
			t.Fatalf("expected name %q at index %d, got %q", directors[i].Name, i, output[i].Name)
		}
	}
}

func TestFromDirectorListOutputEmptySlice(t *testing.T) {
	t.Parallel()

	output := FromDirectorListOutput(nil)

	if output == nil {
		t.Fatal("expected empty slice, got nil")
	}

	if len(output) != 0 {
		t.Fatalf("expected len 0, got %d", len(output))
	}
}
