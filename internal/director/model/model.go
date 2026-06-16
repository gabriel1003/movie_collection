package model

type DirectorModel struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

func NewDirector(name string) *DirectorModel {
	director := &DirectorModel{
		Name: name,
	}
	return director
}
