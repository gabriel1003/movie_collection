package model

type MovieModel struct {
	ID          int64  `json:"id" db:"id"`
	Title       string `json:"title" db:"title"`
	Description string `json:"description" db:"description"`
	ReleaseYear int    `json:"releaseYear" db:"release_year"`
	Genre       string `json:"genre" db:"genre"`
	DirectorID  int64  `json:"directorId" db:"director_id"`
}

func NewMovie(title string, description string, releaseYear int, genre string, directorID int64) *MovieModel {
	return &MovieModel{
		Title:       title,
		Description: description,
		ReleaseYear: releaseYear,
		Genre:       genre,
		DirectorID:  directorID,
	}
}
